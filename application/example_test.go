package application_test

import (
	"flag"
	"fmt"
	"os"

	"github.com/modern-engineering/prototype/internal/exemplars/githubstatus/gateway"
)

// A tool can show what the gateway accepts without starting it.
func ExampleDescriptor_inputs() {
	inputs := flag.NewFlagSet(gateway.Descriptor.Name, flag.ContinueOnError)
	inputs.SetOutput(os.Stdout)
	gateway.Descriptor.New(inputs)
	inputs.PrintDefaults()
	// Output:
	//   -backend URL
	//     	read reports from the backend at this URL (default "http://localhost:8082")
	//   -guest-quota number
	//     	allow each address this number of guest requests an hour (default 60)
	//   -listen address
	//     	serve HTTP on this address (default "localhost:8081")
	//   -token token
	//     	accept this token from signed-in visitors; if empty, everyone is a guest
}

// Text supplied by name sets the same fields that Go code sets directly.
func ExampleDescriptor_configure() {
	inputs := flag.NewFlagSet(gateway.Descriptor.Name, flag.ContinueOnError)
	app := gateway.Descriptor.New(inputs)
	if err := inputs.Parse([]string{"-guest-quota", "2"}); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(app.(*gateway.Application).GuestQuota)
	// Output: 2
}
