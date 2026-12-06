package clix

// ICommandInvokerWithError is implemented by invokers that return a diagnostic
// instead of only printing it.
type ICommandInvokerWithError interface {
	EntryWithError([]string, func([]any)) error
}
