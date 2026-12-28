// Package host runs applications together in one process.
package host

import (
	"context"
	"errors"
	"fmt"
	"runtime/pprof"
	"runtime/trace"
	"sync"

	"github.com/modern-engineering/prototype/application"
)

// An Instance is one application taking part in a run.
type Instance struct {
	// Name tells the instance apart from others in errors, goroutine profiles
	// and execution traces. If empty, the type of Application is used.
	Name string

	Application application.Application
}

var errExited = errors.New("goroutine exited before Run returned")

// Run runs the instances concurrently and returns after all of them finish.
//
// When ctx is cancelled, Run cancels every instance. When an instance fails,
// Run cancels the others, and [context.Cause] tells them why. An instance that
// finishes without an error leaves the others running.
//
// Run returns nil if no instance failed. Otherwise the error joins every
// failure, starting with the first, and each names its instance. An instance
// that returns the cancellation it received has not failed.
//
// Run sets no limit on how long instances take to stop, and it does not listen
// for operating-system signals. See [os/signal.NotifyContext].
func Run(ctx context.Context, instances ...Instance) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		failures []error
	)
	for _, instance := range instances {
		name := instance.Name
		if name == "" {
			name = fmt.Sprintf("%T", instance.Application)
		}
		wg.Go(func() {
			// This value survives only if Run calls runtime.Goexit, as
			// testing.T.FailNow does.
			err := errExited
			defer func() {
				if err == nil || stopped(ctx, err) {
					return
				}
				err = fmt.Errorf("%s: %w", name, err)
				mu.Lock()
				defer mu.Unlock()
				failures = append(failures, err)
				cancel(err)
			}()

			ctx, task := trace.NewTask(ctx, name)
			defer task.End()
			pprof.Do(ctx, pprof.Labels("application", name), func(ctx context.Context) {
				err = instance.Application.Run(ctx)
			})
		})
	}
	wg.Wait()
	return errors.Join(failures...)
}

// stopped reports whether err only repeats the cancellation of ctx.
func stopped(ctx context.Context, err error) bool {
	return ctx.Err() != nil && (errors.Is(err, ctx.Err()) || errors.Is(err, context.Cause(ctx)))
}
