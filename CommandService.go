// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"strings"
)

type CommandService struct {
	invokers map[string]ICommandInvoker
}

func (t *CommandService) Ctor() {}

func (t *CommandService) Ctor4Builder(builder ICommandBuilder) {
	t.invokers = builder.Build()
	hi := &CommandInvoker[any]{}
	handler := &helpHandler{}
	handler.CtorScope(t.invokers)
	hi.CtorHandler(handler)
	t.invokers["help"] = hi
}

func (t *CommandService) Invoke(text string, callback func(returns []any)) {
	strs := strings.Split(text, "-")
	cmd := strings.Replace(strs[0], " ", "", -1)
	if cmd == "" {
		cmd = "help"
	}
	if v, ok := t.invokers[cmd]; ok {
		v.Entry(strs[1:], callback)
	} else {
		fmt.Println("command not found, input 'help' for help information")
		//此处可添加帮助信息打印
	}
}
