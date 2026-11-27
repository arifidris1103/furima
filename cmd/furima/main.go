// Command furima is the CLI for Furima, and the way to demo the backend.
// It talks only to Envoy and calls only the public ListingService and
// OrderService. The admin commands are the one exception: they connect to
// payment-svc directly.
//
// The command tree is built with cobra in internal/cli (week 2).
package main

import (
	"fmt"
	"os"
)

func main() {
	// TODO(week 2): os.Exit(cli.Execute()) once internal/cli builds the
	// cobra root command.
	fmt.Fprintln(os.Stderr, "furima: the CLI arrives in week 2.")
	fmt.Fprintln(os.Stderr, "Planned: login, whoami, listing create|list|get, buy, order get|list|ship|confirm, demo race|retry, admin payouts.")
	os.Exit(1)
}
