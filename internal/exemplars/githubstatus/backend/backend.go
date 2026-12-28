// Package backend remembers the condition of the services on the status page.
package backend

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"net/http"
	"slices"
	"sync"

	"github.com/modern-engineering/prototype/application"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus"
)

// DefaultListen is the address the backend listens on unless told otherwise.
const DefaultListen = "localhost:8082"

// Descriptor describes the status backend.
var Descriptor = &application.Descriptor{
	Name: "backend",
	Doc: `Remember the condition of each service on the status page.

PUT /status replaces the list of services with the one in the request.
GET /status returns that list with the overall status.`,
	New: func(inputs *flag.FlagSet) application.Application {
		a := new(Application)
		inputs.StringVar(&a.Listen, "listen", DefaultListen, "serve HTTP on this `address`")
		return a
	},
}

// Application is the status backend. The list of services starts out empty on
// every run.
type Application struct {
	Listen string // address to serve HTTP on; DefaultListen if empty
}

// Run implements [application.Application].
func (a *Application) Run(ctx context.Context) error {
	var (
		mu       sync.Mutex
		services = []githubstatus.Service{}
	)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /status", func(w http.ResponseWriter, r *http.Request) {
		var received []githubstatus.Service
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		services = received
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		report := githubstatus.Report{Overall: githubstatus.AllClear, Services: services}
		mu.Unlock()
		if slices.ContainsFunc(report.Services, func(s githubstatus.Service) bool {
			return s.Status != githubstatus.Operational
		}) {
			report.Overall = githubstatus.Disruption
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(report) // the client has gone away
	})
	return githubstatus.Serve(ctx, cmp.Or(a.Listen, DefaultListen), mux)
}
