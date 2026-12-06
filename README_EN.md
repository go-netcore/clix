# GO-NETCORE Command-Line Framework clix

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/clix.svg)](https://pkg.go.dev/github.com/go-netcore/clix)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/clix/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/clix.svg?style=flat-square)](https://github.com/go-netcore/clix/tags)

<div align="left">

[中文](README.md) | English

</div>

`clix` is a strongly typed command-line application framework for GO-NETCORE. It provides command registration, argument parsing, option validation, deterministic help output, business-error propagation, and progress rendering with a timeout boundary. It does not handle process signals, load configuration files, or choose process exit codes; the caller owns the host lifecycle and exit policy.

## Documentation

- [API reference](https://pkg.go.dev/github.com/go-netcore/clix)
- [Guide](https://doc.go-netcore.net/en/clix)
- [Source repository](https://github.com/go-netcore/clix)

## Requirements

- Go 1.21 or later.
- `github.com/go-netcore/core v1.0.2` or a compatible version.
- Handler configuration should complete before the service starts processing commands; the command table should not change after it is built.
- Callers must synchronize mutable state shared by handlers invoked concurrently.

## Installation

```bash
go get github.com/go-netcore/clix@v0.9.4
```

> `v0.9.4` is the current production baseline. Production projects should pin the module version explicitly.

## Quick Start

```go
package main

import (
	"fmt"
	"os"

	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
)

type stringOptions struct {
	value string
}

func (t *stringOptions) Get() string {
	return t.value
}

type greetHandler struct {
	options *clix.OptionsCollection
	values  *stringOptions
}

func (t *greetHandler) Configure() (clix.IOptionsHandler[string], *clix.OptionsCollection) {
	t.options.Add("n", func(value string) error {
		t.values.value = value
		return nil
	}, "person to greet", true, true)
	return t.values, t.options
}

func (t *greetHandler) Invoke(name string) []any {
	fmt.Printf("hello, %s\n", name)
	return []any{name}
}

func (t *greetHandler) Progress(string, func([]clix.ICommandProgressHandler)) {}

func (t *greetHandler) Usage() string {
	return "greet -n <name>"
}

type greetBuilder struct {
	invoker clix.ICommandInvoker
}

func (t *greetBuilder) Build() (string, clix.ICommandInvoker) {
	return "greet", t.invoker
}

func main() {
	handler := &greetHandler{
		options: core.New[*clix.OptionsCollection](),
		values:  &stringOptions{},
	}
	invoker := core.New[*clix.CommandInvoker[string]](handler)
	builder := core.New[*clix.CommandBuilder]([]clix.ICommandInvokerBuilder{
		&greetBuilder{invoker: invoker},
	})
	service := core.New[*clix.CommandService](builder)

	if err := service.InvokeArgs(os.Args[1:], nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Run:

```bash
go run . greet -n Ada
go run . greet -n "Ada Lovelace"
go run . greet -h
go run . help
```

## Capabilities

- `CommandBuilder` collects `ICommandInvokerBuilder` values and rejects empty or duplicate commands, nil invokers, and command names containing whitespace.
- `CommandService` installs the built-in `help` command and supports the string entry points `Invoke` / `InvokeWithError` and the argv entry point `InvokeArgs`.
- `CommandInvoker[T]` binds an `ICommandHandler[T]` to an `OptionsCollection` and validates unknown options, argument shape, and required options before executing side effects.
- `OptionsCollection.Add` declares an option's name, handler, help text, required flag, and whether it accepts an argument. Help and missing-option output follow registration order.
- `ICommandHandlerWithError[T]` returns business errors through `InvokeWithError` / `EntryWithError`.
- Progress handlers are rendered from a separate goroutine while the command runs. Rendering waits up to five seconds by default and can be adjusted with `CtorProgressTimeout`.

## Arguments and Errors

Prefer `InvokeArgs(os.Args[1:], callback)` for real process arguments. It preserves argv boundaries, so a value containing spaces after `-n` is not split again. String entry points support `-name value`, `-name=value`, and `--name value`.

```go
err := service.InvokeArgs([]string{"greet", "-n", "Ada Lovelace"}, nil)
if err != nil {
	// Map the error to an exit code according to application policy.
}
```

The legacy `Invoke` and `Entry` methods remain for compatibility and print diagnostics to standard output. Production programs should prefer the error-returning APIs.

## Lifecycle and Concurrency

- Configure handlers and build the command table before serving commands. `CommandService` snapshots the build result; later changes to the original map do not affect the service.
- Concurrent safety of `CommandInvoker` and handler instances is the implementation's responsibility.
- `ICommandProgressHandler` must synchronize `Add`, `Start`, and `Error` with rendering reads. The renderer isolates panics but cannot eliminate data races in caller code.
- A progress-wait timeout does not force a permanently blocked `Print` method to stop. Implementations should return promptly and report `Complete` accurately.

## Current Limitations

- No subcommands, command aliases, short/long option differences, shell completion, or configuration-file arguments.
- The string entry point uses a simplified shell-style parser and does not implement command substitution, escaping, or complex quoting. Use `InvokeArgs` for production entry points.
- A space-separated value that starts with `-` cannot be distinguished from the next option. Use the `-name=-value` form.
- No context-based command cancellation; long-running handlers must implement their own timeout and cancellation.
- Help and usage text use a fixed English template and do not support localization or terminal-width adaptation.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
