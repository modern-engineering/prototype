// Package dashboard shows the status page as plain text.
package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"text/tabwriter"
	"time"

	"github.com/modern-engineering/prototype/application"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus"
)

// Inputs the dashboard uses unless told otherwise.
const (
	DefaultListen  = "localhost:8080"
	DefaultGateway = "http://localhost:8081"
)

// Descriptor describes the dashboard.
var Descriptor = &application.Descriptor{
	Name: "dashboard",
	Doc: `Show the status page as plain text.

GET / asks the gateway for the current report on behalf of the visitor, passing
on the visitor's address and credentials.`,
	New: func(inputs *flag.FlagSet) application.Application {
		a := new(Application)
		inputs.StringVar(&a.Listen, "listen", DefaultListen, "serve HTTP on this `address`")
		inputs.StringVar(&a.Gateway, "gateway", DefaultGateway, "read reports from the gateway at this `URL`")
		return a
	},
}

// Application is the dashboard.
type Application struct {
	Listen  string // address to serve HTTP on; DefaultListen if empty
	Gateway string // URL of the gateway; DefaultGateway if empty
}

// Run implements [application.Application].
func (a *Application) Run(ctx context.Context) error {
	// A transport of its own lets the dashboard close the connections it opened
	// without disturbing other applications in the process.
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, cmp.Or(a.Gateway, DefaultGateway)+"/status", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if credentials := r.Header.Get("Authorization"); credentials != "" {
			request.Header.Set("Authorization", credentials)
		}
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			request.Header.Set("X-Forwarded-For", host)
		}

		response, err := client.Do(request)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer func() { _ = response.Body.Close() }()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if response.StatusCode != http.StatusOK {
			w.WriteHeader(response.StatusCode)
			_, _ = io.Copy(w, response.Body)
			return
		}
		var report githubstatus.Report
		if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		show(w, report)
	})
	return githubstatus.Serve(ctx, cmp.Or(a.Listen, DefaultListen), mux)
}

func show(w io.Writer, report githubstatus.Report) {
	table := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	_, _ = fmt.Fprintf(table, "GitHub Status\t%s\n", report.Overall)
	for _, service := range report.Services {
		_, _ = fmt.Fprintf(table, "  %s\t%s\n", service.Name, service.Status)
	}
	_ = table.Flush() // the visitor has gone away
}
