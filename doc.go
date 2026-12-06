// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package clix implements typed command-line application composition for the
// GO-NETCORE framework.
//
// The package provides command registration, tokenized and string-based
// argument parsing, option validation, deterministic help output, synchronous
// command execution, optional business-error propagation, and bounded progress
// rendering. It is the command-line layer used by GO-NETCORE project tools.
//
// clix does not implement subcommands, aliases, shell completion, configuration
// file loading, process signal handling, or an application runtime. Callers own
// the process lifecycle and decide how command errors map to exit codes.
//
// # Requirements
//
// Go 1.21 or later and github.com/go-netcore/core v1.0.2 or a compatible
// version are required.
//
// # Core objects
//
// CommandBuilder collects ICommandInvokerBuilder values and produces the command
// map. CommandService installs the built-in help command and dispatches incoming
// arguments. CommandInvoker binds an ICommandHandler to an OptionsCollection,
// validates options before executing side effects, and invokes the handler.
// OptionsCollection defines option names, required values, usage text, and
// whether an option accepts an argument.
//
// # Argument handling
//
// InvokeArgs and EntryArgs preserve the boundaries of already tokenized process
// arguments and are preferred for os.Args. Invoke and Entry accept a command
// line string and apply clix's simplified parser. Options may be written as
// -name value, -name=value, or --name value. A value that begins with a hyphen
// after whitespace is treated as a new option; use the -name=-value form for
// such values.
//
// # Errors and help
//
// InvokeWithError and EntryWithError return parsing, configuration, handler, and
// progress errors. Invoke and Entry retain their printing-only compatibility
// behavior. Supplying -h renders help and bypasses required options without
// executing other option handlers or the command itself.
//
// # Lifecycle and concurrency
//
// Build the command map and configure handlers once before serving commands.
// CommandService safely snapshots its command table, but invokers and handlers
// must protect their own mutable state when invoked concurrently. Progress
// handlers are rendered from another goroutine while InvokeWithError runs and
// must synchronize shared state. Progress rendering is bounded by a timeout;
// use CtorProgressTimeout to override the default. The timeout does not force
// stop a Print method that blocks forever.
package clix
