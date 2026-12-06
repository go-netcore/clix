package clix

import "errors"

var (
	// ErrCommandNotFound reports a command name that is not registered.
	ErrCommandNotFound = errors.New("command not found, input 'help' for help information")
	// ErrProgressWaitTimeout reports that command execution finished but the
	// progress renderer did not reach its completion state in time.
	ErrProgressWaitTimeout = errors.New("progress rendering did not complete before timeout")
)
