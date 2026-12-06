// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"sort"

	"github.com/go-netcore/core"
)

type helpHandler struct {
	invokers map[string]ICommandInvoker
}

func (t *helpHandler) Ctor() {}

func (t *helpHandler) CtorScope(invokers map[string]ICommandInvoker) {
	if invokers == nil {
		invokers = make(map[string]ICommandInvoker)
	}
	t.invokers = invokers
}

func (t *helpHandler) Configure() (IOptionsHandler[any], *OptionsCollection) {
	options := core.New[*OptionsCollection]()
	return &helpOptionsHandler{}, options
}

func (t *helpHandler) Invoke(obj any) []any {
	fmt.Println()
	fmt.Println("Command List:")
	commands := make([]string, 0, len(t.invokers))
	for command := range t.invokers {
		commands = append(commands, command)
	}
	sort.Strings(commands)
	for _, command := range commands {
		usage := ""
		if invoker := t.invokers[command]; invoker != nil {
			usage = invoker.Usage()
		}
		fmt.Printf("%15s   - %s", command, usage)
		fmt.Println()
	}
	fmt.Println("input: [command] -h for help")
	return nil
}
func (t *helpHandler) Progress(any, func([]ICommandProgressHandler)) {

}
func (t *helpHandler) Usage() string {
	return "Help"
}

type helpOptionsHandler struct {
}

func (t *helpOptionsHandler) Get() any {
	return nil
}
