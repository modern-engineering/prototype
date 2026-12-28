// Package application defines what a Go package publishes so that others can
// run its application.
//
// A backend application is started and stopped by someone else, is configured
// before it starts, and may fail in ways it cannot recover from. In that it
// resembles a function: callers supply the arguments, then make the call. An
// [Application] is that function, and the exported fields of the type that
// implements it are its arguments.
//
// A package publishes its application twice, for two kinds of callers. Go code
// that knows the package sets the fields of its Application type directly:
//
//	&gateway.Application{Listen: "localhost:8081", GuestQuota: 2}
//
// Tools that do not know the package use its [Descriptor] to read the
// documentation, and to set the same fields from text.
package application

import (
	"context"
	"flag"
)

// An Application performs ongoing work until it is told to stop.
//
// Run starts the work and returns once all of it has finished, including any
// goroutines it started and the release of any resources it acquired. It stops
// when ctx is cancelled, and decides for itself what stopping safely means for
// the work it has already taken on.
//
// Run returns nil after stopping as requested, and an error when it cannot
// carry on or could not stop cleanly. It neither exits the process nor listens
// for operating-system signals, because other applications may be running in
// the same process.
//
// An Application that supports more than this opts in by implementing further
// interfaces.
type Application interface {
	Run(ctx context.Context) error
}

// A Descriptor describes an application to tools that select it by name and
// configure it from text. By convention, a package exports it as a variable
// named Descriptor.
type Descriptor struct {
	// Name identifies the application, such as "gateway".
	Name string

	// Doc explains what the application does. Its first line is a summary that
	// makes sense by itself.
	Doc string

	// New returns a new Application and defines its inputs in the flag set.
	// Parsing the flag set, or calling its Set method, then configures that
	// Application. The usage and default of every flag document the input.
	//
	// Every call returns a separate Application, so that several of them can
	// run in one process. New does nothing else: it opens no files and makes
	// no connections, because tools call it only to read the inputs.
	New func(inputs *flag.FlagSet) Application
}
