// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
)

type helpHandler struct {
	invokers map[string]ICommandInvoker
}

func (t *helpHandler) Ctor() {}

func (t *helpHandler) CtorScope(invokers map[string]ICommandInvoker) {
	t.invokers = invokers
}

func (t *helpHandler) Configure() (IOptionsHandler[any], *OptionsCollection) {
	return &helpOptionsHandler{}, &OptionsCollection{}

}

func (t *helpHandler) Invoke(obj any) []any {
	fmt.Println()
	fmt.Println("Command List:")
	for c, u := range t.invokers {
		fmt.Printf("%15s   - %s", c, u.Usage())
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
