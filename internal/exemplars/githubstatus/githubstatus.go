// Package githubstatus holds what the programs behind an imaginary GitHub
// Status page share. Examples throughout this module run those programs.
//
// Visitors read the page from the dashboard. The dashboard asks the gateway for
// the current report, and the gateway limits how often guests may ask before it
// reads the report from the backend.
package githubstatus

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// A Report is what the page shows.
type Report struct {
	Overall  string    `json:"overall"`
	Services []Service `json:"services"`
}

// A Service is one line of the page.
type Service struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Conditions of a [Service].
const (
	Operational = "Operational"
	Degraded    = "Degraded"
)

// Values of [Report.Overall].
const (
	AllClear   = "All clear"
	Disruption = "Disruption"
)

// shutdownTimeout limits how long admitted requests may take to finish.
const shutdownTimeout = 5 * time.Second

// Serve serves HTTP on the address until ctx is cancelled. It then stops
// accepting requests, and returns after the admitted ones finish.
func Serve(ctx context.Context, address string, handler http.Handler) error {
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	// Requests keep the values of ctx but not its cancellation, so that
	// shutdown lets them finish.
	base := context.WithoutCancel(ctx)
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return base },
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	timeout, cancel := context.WithTimeout(base, shutdownTimeout)
	defer cancel()
	err = server.Shutdown(timeout)
	if err != nil {
		err = errors.Join(err, server.Close())
	}
	<-failed
	return err
}
