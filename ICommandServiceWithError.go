package clix

// ICommandServiceWithError is implemented by command services that expose
// command resolution and execution failures to their callers.
type ICommandServiceWithError interface {
	InvokeWithError(string, func([]any)) error
	// InvokeArgs resolves a command from already tokenized process arguments.
	// Unlike Invoke, values containing whitespace are never re-parsed as
	// multiple option tokens.
	InvokeArgs([]string, func([]any)) error
}
