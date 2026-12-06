// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/go-netcore/core"
)

type CommandService struct {
	mu       sync.RWMutex
	invokers map[string]ICommandInvoker
}

func (t *CommandService) Ctor() {
	t.installHelp(make(map[string]ICommandInvoker))
}

func (t *CommandService) Ctor4Builder(builder ICommandBuilder) {
	if builder == nil {
		panic("command builder cannot be nil")
	}
	invokers := builder.Build()
	if invokers == nil {
		invokers = make(map[string]ICommandInvoker)
	}
	t.installHelp(invokers)
}

func (t *CommandService) installHelp(source map[string]ICommandInvoker) {
	invokers := make(map[string]ICommandInvoker, len(source)+1)
	for command, invoker := range source {
		if command == "help" {
			panic("command name \"help\" is reserved")
		}
		if invoker == nil {
			panic(fmt.Sprintf("command %q has a nil invoker", command))
		}
		invokers[command] = invoker
	}
	handler := core.New[*helpHandler](invokers)
	hi := core.New[*CommandInvoker[any]](handler)
	invokers["help"] = hi
	t.mu.Lock()
	t.invokers = invokers
	t.mu.Unlock()
}

func (t *CommandService) Invoke(text string, callback func(returns []any)) {
	if err := t.InvokeWithError(text, callback); err != nil && err.Error() != "" {
		fmt.Println(err)
	}
}

func (t *CommandService) InvokeWithError(text string, callback func(returns []any)) error {
	cmd, args := splitCommandLine(text)
	return t.invoke(cmd, args, callback)
}

// InvokeArgs resolves a command from tokenized process arguments. The first
// token is the command name and the remaining tokens are passed to the
// invoker without joining or splitting them.
func (t *CommandService) InvokeArgs(args []string, callback func(returns []any)) error {
	if len(args) == 0 {
		return t.invoke("help", nil, callback)
	}
	if strings.TrimSpace(args[0]) == "" || strings.HasPrefix(strings.TrimSpace(args[0]), "-") {
		return t.invoke("help", args, callback)
	}
	return t.invoke(args[0], args[1:], callback)
}

func (t *CommandService) invoke(cmd string, args []string, callback func(returns []any)) error {
	t.mu.RLock()
	invoker, ok := t.invokers[cmd]
	t.mu.RUnlock()
	if !ok {
		return ErrCommandNotFound
	}
	if invokerWithArgs, ok := invoker.(ICommandInvokerWithArgs); ok {
		return invokerWithArgs.EntryArgs(args, callback)
	}
	if invokerWithError, ok := invoker.(ICommandInvokerWithError); ok {
		return invokerWithError.EntryWithError(args, callback)
	}
	invoker.Entry(args, callback)
	return nil
}

func splitCommandLine(text string) (string, []string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "help", nil
	}
	if text[0] == '-' {
		return "help", splitOptionArguments(text)
	}
	index := strings.IndexFunc(text, unicode.IsSpace)
	if index < 0 {
		return text, nil
	}
	return text[:index], splitOptionArguments(text[index:])
}

func splitOptionArguments(text string) []string {
	args := make([]string, 0)
	index := 0
	for index < len(text) {
		for index < len(text) && isSpace(text[index]) {
			index++
		}
		if index >= len(text) {
			break
		}
		start := index
		if text[index] == '-' {
			index++
			for index < len(text) {
				if !isSpace(text[index]) {
					index++
					continue
				}
				next := index
				for next < len(text) && isSpace(text[next]) {
					next++
				}
				if next < len(text) && text[next] == '-' {
					break
				}
				index = next
			}
		} else {
			for index < len(text) && !isSpace(text[index]) {
				index++
			}
		}
		args = append(args, strings.TrimSpace(text[start:index]))
	}
	return args
}

func isSpace(value byte) bool {
	return unicode.IsSpace(rune(value))
}
