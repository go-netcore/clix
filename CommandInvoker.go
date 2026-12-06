// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"strings"
	"sync"
)

//***************************************************************************
//* 命令行能力封装
//*
//* Create by Shamba Gone 2022-8-20
//*
//* Description:
//* 命令行基本配置，命令行基本实现
//*
//***************************************************************************

type CommandInvoker[T any] struct {
	ch ICommandHandler[T]
	oc *OptionsCollection
	oh IOptionsHandler[T]
}

func (t *CommandInvoker[T]) Ctor() {}

func (t *CommandInvoker[T]) CtorHandler(handler ICommandHandler[T]) {
	t.oh, t.oc = handler.Configure()
	t.ch = handler
}

func (t *CommandInvoker[T]) Entry(args []string, cb func([]any)) {
	for _, v := range args {
		opts := strings.Split(v, " ")

		if fn, ok := t.oc.Get(strings.TrimSpace(opts[0])); ok {
			arg := strings.TrimSpace(strings.Join(opts[1:], " "))
			if h, msg := t.oc.HasArgument(opts[0], arg); h {
				if err := fn(arg); err != nil {
					fmt.Println(err.Error())
					return
				}
			} else {
				fmt.Println(msg)
				return
			}
		} else {
			fmt.Printf("this command don't have option [-%s]", opts[0])
			fmt.Println()
			return
		}
	}
	if r, ok := t.oc.Check(args); !ok {
		fmt.Println("not found required options " + r)
		return
	}
	var argument T
	if t.oh != nil {
		argument = t.oh.Get()
	}
	complete := &sync.WaitGroup{}
	t.ch.Progress(argument, func(progresses []ICommandProgressHandler) {
		complete.Add(len(progresses))
		go PrintProgress(progresses, complete)
	})
	data := t.ch.Invoke(argument)
	complete.Wait()
	if cb != nil {
		cb(data)
	}
}

func (t *CommandInvoker[T]) Usage() string {
	return t.ch.Usage()
}
