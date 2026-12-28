package host_test

import (
	"context"
	"fmt"
	"net"

	"github.com/modern-engineering/prototype/host"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/dashboard"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/gateway"
)

// Cancelling the context stops both programs, and Run waits for them.
func ExampleRun() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // an interrupt would normally do this; see os/signal.NotifyContext

	err := host.Run(ctx,
		host.Instance{Name: "gateway", Application: &gateway.Application{Listen: "localhost:0", GuestQuota: 2}},
		host.Instance{Name: "dashboard", Application: &dashboard.Application{Listen: "localhost:0"}},
	)
	fmt.Println(err)
	// Output: <nil>
}

// The gateway cannot open its port, so Run also stops the dashboard.
func ExampleRun_failure() {
	occupied, err := net.Listen("tcp", "127.0.0.1:18081")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = occupied.Close() }()

	err = host.Run(context.Background(),
		host.Instance{Name: "gateway", Application: &gateway.Application{Listen: "127.0.0.1:18081"}},
		host.Instance{Name: "dashboard", Application: &dashboard.Application{Listen: "localhost:0"}},
	)
	fmt.Println(err)
	// Output: gateway: listen tcp 127.0.0.1:18081: bind: address already in use
}
