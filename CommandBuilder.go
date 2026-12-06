// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

type CommandBuilder struct {
	builders []ICommandInvokerBuilder
}

func (t *CommandBuilder) Ctor() {
	t.builders = make([]ICommandInvokerBuilder, 0)
}

func (t *CommandBuilder) Ctor4Builder(builders []ICommandInvokerBuilder) {
	t.builders = builders
}

func (t *CommandBuilder) Build() map[string]ICommandInvoker {
	invokers := make(map[string]ICommandInvoker)
	for _, b := range t.builders {
		builder := b
		cmd, invoker := builder.Build()
		invokers[cmd] = invoker
	}
	return invokers
}
