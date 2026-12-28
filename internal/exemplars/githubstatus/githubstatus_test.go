package githubstatus_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modern-engineering/prototype/host"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/backend"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/dashboard"
	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/gateway"
)

// TestGuestQuota follows a guest and a signed-in visitor at the same address,
// then starts the programs again on the same ports with a fresh quota.
func TestGuestQuota(t *testing.T) {
	backendAddress, gatewayAddress, dashboardAddress := unusedAddress(t), unusedAddress(t), unusedAddress(t)
	const page = "GitHub Status   Disruption\n  Git Operations   Operational\n  Actions          Degraded\n"

	for _, run := range []string{"first run", "second run"} {
		t.Run(run, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			finished := make(chan error, 1)
			go func() {
				finished <- host.Run(ctx,
					host.Instance{Name: "backend", Application: &backend.Application{Listen: backendAddress}},
					host.Instance{Name: "gateway", Application: &gateway.Application{
						Listen:     gatewayAddress,
						Backend:    "http://" + backendAddress,
						Token:      "ziv",
						GuestQuota: 2,
					}},
					host.Instance{Name: "dashboard", Application: &dashboard.Application{
						Listen:  dashboardAddress,
						Gateway: "http://" + gatewayAddress,
					}},
				)
			}()
			defer func() {
				cancel()
				if err := <-finished; err != nil {
					t.Errorf("host.Run() = %v, want nil", err)
				}
			}()
			for _, address := range []string{backendAddress, gatewayAddress, dashboardAddress} {
				waitForListener(t, address)
			}

			request(t, http.MethodPut, "http://"+backendAddress+"/status", "",
				`[{"name":"Git Operations","status":"Operational"},{"name":"Actions","status":"Degraded"}]`)

			for _, visit := range []struct {
				token  string
				status int
			}{
				{"", http.StatusOK},
				{"", http.StatusOK},
				{"", http.StatusTooManyRequests},
				{"ziv", http.StatusOK},
				{"", http.StatusTooManyRequests},
			} {
				status, body := request(t, http.MethodGet, "http://"+dashboardAddress, visit.token, "")
				if status != visit.status {
					t.Errorf("visit with token %q: status = %d, want %d", visit.token, status, visit.status)
				}
				if status == http.StatusOK && strings.Join(strings.Fields(body), " ") != strings.Join(strings.Fields(page), " ") {
					t.Errorf("page =\n%s\nwant\n%s", body, page)
				}
			}
		})
	}
}

// TestPortInUse checks that one program failing to start stops the other.
func TestPortInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	err = host.Run(t.Context(),
		host.Instance{Name: "gateway", Application: &gateway.Application{Listen: listener.Addr().String()}},
		host.Instance{Name: "dashboard", Application: &dashboard.Application{Listen: "localhost:0"}},
	)
	if err == nil || !strings.HasPrefix(err.Error(), "gateway: listen tcp") {
		t.Errorf("host.Run() = %v, want the gateway's listen error", err)
	}
}

func unusedAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

func waitForListener(t *testing.T, address string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		conn, err := net.Dial("tcp", address)
		if err == nil {
			_ = conn.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
}

func request(t *testing.T, method, url, token, body string) (int, string) {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Close = true
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(content)
}
