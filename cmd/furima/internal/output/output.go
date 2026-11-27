// Package output prints results as a table or as JSON (-o json), and turns
// gRPC errors into plain messages and exit codes that scripts and tests can
// check.
package output

// Exit codes.
const (
	ExitOK              = 0
	ExitError           = 1 // anything unexpected
	ExitUnauthenticated = 2 // UNAUTHENTICATED: "Run furima login"
	ExitAlreadySold     = 3 // FAILED_PRECONDITION: "Item already sold"
	ExitUnavailable     = 4 // UNAVAILABLE: "Server unavailable"
)

// TODO(week 2): Error(err error) int prints a friendly message for a gRPC
// status and returns the matching exit code.
