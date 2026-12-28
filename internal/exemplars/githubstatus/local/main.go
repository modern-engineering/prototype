// Local runs the status page in one process, with a small guest quota that is
// quick to use up. Its backend stands in for the one in staging.
//
//	go run ./internal/exemplars/githubstatus/local
//	curl localhost:8080
//	curl -H 'Authorization: Bearer ziv' localhost:8080
package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/modern-engineering/prototype/host"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/backend"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/dashboard"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/gateway"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err := host.Run(ctx,
		host.Instance{Name: "backend", Application: &backend.Application{}},
		host.Instance{Name: "gateway", Application: &gateway.Application{Token: "ziv", GuestQuota: 2}},
		host.Instance{Name: "dashboard", Application: &dashboard.Application{}},
	)
	if err != nil {
		log.Fatal(err)
	}
}
