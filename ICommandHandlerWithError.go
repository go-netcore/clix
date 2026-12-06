package clix

// ICommandHandlerWithError is implemented by command handlers that need to
// return a business error to the command service.
//
// ICommandHandler is kept unchanged so existing handlers remain source
// compatible. CommandInvoker uses this optional interface when it is present.
type ICommandHandlerWithError[T any] interface {
	InvokeWithError(T) ([]any, error)
}
