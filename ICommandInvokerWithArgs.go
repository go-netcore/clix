package clix

// ICommandInvokerWithArgs is implemented by invokers that can preserve the
// original argument boundaries supplied by the process.
type ICommandInvokerWithArgs interface {
	EntryArgs([]string, func([]any)) error
}
