// Package exitcode defines process exit codes for the ACN CLI.
package exitcode

const (
	OK              = 0
	Generic         = 1
	ConfigInvalid   = 2
	FenceHalt       = 3
	JoinRefused     = 4
	ForkDetected    = 5
	RuntimeIncompat = 6
	LockHeld        = 7
)
