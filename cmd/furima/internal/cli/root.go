// Package cli builds the furima command tree with cobra, one file per
// command group. Commands stay thin: they call RPCs and print the results.
// A check like "is this item sold?" belongs in a service, not here.
package cli

// TODO(week 2): the root command and its global flags:
//
//	--addr      Envoy's address (default localhost:8080)
//	--as        run one command as another seed user
//	-o, --output table|json
//	--timeout   per-command deadline
//
// Execute() int runs the root command and returns the exit code from
// internal/output.
