// Package gateway lets visitors read the status report, and limits how often
// guests may ask for it.
package gateway

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"github.com/modern-engineering/prototype/application"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus"
)

// Inputs the gateway uses unless told otherwise.
const (
	DefaultListen     = "localhost:8081"
	DefaultBackend    = "http://localhost:8082"
	DefaultGuestQuota = 60
)

// Descriptor describes the status gateway.
var Descriptor = &application.Descriptor{
	Name: "gateway",
	Doc: `Serve the status report to signed-in visitors and, within a quota, to guests.

GET /status returns the report from the backend. Visitors sign in by sending
the token as a bearer token. Everyone else is a guest, and shares a quota with
other guests at the same address. The quota starts afresh on every run.`,
	New: func(inputs *flag.FlagSet) application.Application {
		a := new(Application)
		inputs.StringVar(&a.Listen, "listen", DefaultListen, "serve HTTP on this `address`")
		inputs.StringVar(&a.Backend, "backend", DefaultBackend, "read reports from the backend at this `URL`")
		inputs.StringVar(&a.Token, "token", "", "accept this `token` from signed-in visitors; if empty, everyone is a guest")
		inputs.IntVar(&a.GuestQuota, "guest-quota", DefaultGuestQuota, "allow each address this `number` of guest requests an hour")
		return a
	},
}

// Application is the status gateway.
type Application struct {
	Listen     string // address to serve HTTP on; DefaultListen if empty
	Backend    string // URL of the backend; DefaultBackend if empty
	Token      string // token of signed-in visitors; if empty, everyone is a guest
	GuestQuota int    // hourly guest requests per address; DefaultGuestQuota if zero
}

// Run implements [application.Application].
func (a *Application) Run(ctx context.Context) error {
	backend, err := url.Parse(cmp.Or(a.Backend, DefaultBackend))
	if err != nil {
		return fmt.Errorf("backend: %w", err)
	}
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(backend)
		r.Out.Header.Del("Authorization")
	}}
	guests := quota{limit: cmp.Or(a.GuestQuota, DefaultGuestQuota)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		signedIn := a.Token != "" && r.Header.Get("Authorization") == "Bearer "+a.Token
		if !signedIn && !guests.allow(visitor(r)) {
			http.Error(w, "Too many requests. Sign in to keep refreshing.", http.StatusTooManyRequests)
			return
		}
		proxy.ServeHTTP(w, r)
	})
	return githubstatus.Serve(ctx, cmp.Or(a.Listen, DefaultListen), mux)
}

// visitor returns the address a request came from. The gateway is reachable
// only through the dashboard, so it believes the address the dashboard reports.
func visitor(r *http.Request) string {
	if address := r.Header.Get("X-Forwarded-For"); address != "" {
		return address
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// A quota counts requests by address, and forgets them all every hour.
type quota struct {
	limit int

	mu    sync.Mutex
	since time.Time
	used  map[string]int
}

func (q *quota) allow(address string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if time.Since(q.since) >= time.Hour {
		q.since, q.used = time.Now(), make(map[string]int)
	}
	if q.used[address] >= q.limit {
		return false
	}
	q.used[address]++
	return true
}
