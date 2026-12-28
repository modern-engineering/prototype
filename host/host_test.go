package host_test

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/modern-engineering/prototype/host"
)

type runFunc func(context.Context) error

func (f runFunc) Run(ctx context.Context) error { return f(ctx) }

func untilCancelled(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

func TestRunStopsWhenCancelled(t *testing.T) {
	for name, run := range map[string]runFunc{
		"returning nil":              untilCancelled,
		"returning the cancellation": func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			started := make(chan struct{})
			go func() { <-started; cancel() }()
			err := host.Run(ctx, host.Instance{Application: runFunc(func(ctx context.Context) error {
				close(started)
				return run(ctx)
			})})
			if err != nil {
				t.Errorf("Run() = %v, want nil", err)
			}
		})
	}
}

func TestRunFailureCancelsOthers(t *testing.T) {
	first, second := errors.New("port in use"), errors.New("lost a job")
	var cause error
	err := host.Run(t.Context(),
		host.Instance{Name: "gateway", Application: runFunc(func(context.Context) error { return first })},
		host.Instance{Name: "worker", Application: runFunc(func(ctx context.Context) error {
			<-ctx.Done()
			cause = context.Cause(ctx)
			return second
		})},
		host.Instance{Name: "dashboard", Application: runFunc(func(ctx context.Context) error {
			<-ctx.Done()
			return context.Cause(ctx)
		})},
	)
	if !errors.Is(cause, first) {
		t.Errorf("cancellation cause = %v, want %v", cause, first)
	}
	if got, want := err.Error(), "gateway: port in use\nworker: lost a job"; got != want {
		t.Errorf("Run() = %q, want %q", got, want)
	}
}

func TestRunCompletionLeavesOthersRunning(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan struct{})
	err := host.Run(ctx,
		host.Instance{Application: runFunc(func(context.Context) error { close(finished); return nil })},
		host.Instance{Application: runFunc(func(ctx context.Context) error {
			<-finished
			if ctx.Err() != nil {
				t.Error("cancelled by the completion of another instance")
			}
			cancel()
			return untilCancelled(ctx)
		})},
	)
	if err != nil {
		t.Errorf("Run() = %v, want nil", err)
	}
}

func TestRunReportsGoexit(t *testing.T) {
	err := host.Run(t.Context(),
		host.Instance{Application: runFunc(func(context.Context) error { runtime.Goexit(); return nil })},
		host.Instance{Application: runFunc(untilCancelled)},
	)
	if got, want := err.Error(), "host_test.runFunc: goroutine exited before Run returned"; got != want {
		t.Errorf("Run() = %q, want %q", got, want)
	}
}
