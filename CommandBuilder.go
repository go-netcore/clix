// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"strings"
	"unicode"
)

type CommandBuilder struct {
	builders []ICommandInvokerBuilder
}

func (t *CommandBuilder) Ctor() {
	t.builders = make([]ICommandInvokerBuilder, 0)
}

func (t *CommandBuilder) Ctor4Builder(builders []ICommandInvokerBuilder) {
	t.builders = append([]ICommandInvokerBuilder(nil), builders...)
}

func (t *CommandBuilder) Build() map[string]ICommandInvoker {
	invokers := make(map[string]ICommandInvoker, len(t.builders))
	for index, builder := range t.builders {
		if builder == nil {
			panic(fmt.Sprintf("command builder at index %d is nil", index))
		}
		cmd, invoker := builder.Build()
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			panic(fmt.Sprintf("command builder at index %d returned an empty command", index))
		}
		if strings.IndexFunc(cmd, unicode.IsSpace) >= 0 {
			panic(fmt.Sprintf("command %q cannot contain whitespace", cmd))
		}
		if invoker == nil {
			panic(fmt.Sprintf("command %q returned a nil invoker", cmd))
		}
		if _, exists := invokers[cmd]; exists {
			panic(fmt.Sprintf("duplicate command %q", cmd))
		}
		invokers[cmd] = invoker
	}
	return invokers
}
