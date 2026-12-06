// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-netcore/core/threading"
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
	ch                  ICommandHandler[T]
	oc                  *OptionsCollection
	oh                  IOptionsHandler[T]
	progressWaitTimeout time.Duration
}

const (
	defaultProgressWaitTimeout = 5 * time.Second
	progressStopGrace          = time.Second
)

func (t *CommandInvoker[T]) Ctor() {}

func (t *CommandInvoker[T]) CtorHandler(handler ICommandHandler[T]) {
	if handler == nil {
		panic("command handler cannot be nil")
	}
	t.oh, t.oc = handler.Configure()
	if t.oc == nil {
		panic("command options collection cannot be nil")
	}
	t.ch = handler
}

func (t *CommandInvoker[T]) CtorProgressTimeout(timeout time.Duration) {
	if timeout <= 0 {
		panic("progress timeout must be positive")
	}
	t.progressWaitTimeout = timeout
}

func (t *CommandInvoker[T]) Entry(args []string, cb func([]any)) {
	if err := t.EntryWithError(args, cb); err != nil && err.Error() != "" {
		fmt.Println(err)
	}
}

// EntryArgs accepts tokenized process arguments. Unlike EntryWithError, it
// combines an option token with the following argument when the option
// requires a value, so values containing whitespace remain intact.
func (t *CommandInvoker[T]) EntryArgs(args []string, cb func([]any)) error {
	if t == nil || t.oc == nil {
		return t.EntryWithError(args, cb)
	}
	tokens := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		token := args[index]
		name, argument, valid := splitOptionToken(token)
		if !valid || name == "" || argument != "" || strings.Contains(token, "=") || !t.oc.argumentRequired(name) {
			tokens = append(tokens, token)
			continue
		}
		if index+1 >= len(args) {
			tokens = append(tokens, token)
			continue
		}
		index++
		tokens = append(tokens, token+"\t"+args[index])
	}
	return t.EntryWithError(tokens, cb)
}

func (t *CommandInvoker[T]) EntryWithError(args []string, cb func([]any)) error {
	if t == nil || t.ch == nil {
		panic("command invoker is not configured")
	}
	if t.oc == nil {
		panic("command options collection is not configured")
	}

	type parsedOption struct {
		name  string
		value string
	}
	options := make([]parsedOption, 0, len(args))
	helpRequested := false
	for _, value := range args {
		name, argument, valid := splitOptionToken(value)
		if !valid {
			return fmt.Errorf("invalid option token [%s]", strings.TrimSpace(value))
		}
		if name == "" {
			continue
		}
		if _, exists := t.oc.Get(name); !exists {
			return fmt.Errorf("this command don't have option [-%s]", name)
		}
		if accepted, message := t.oc.HasArgument(name, argument); !accepted {
			return errors.New(message)
		}
		if name == "h" {
			helpRequested = true
		}
		options = append(options, parsedOption{name: name, value: argument})
	}

	if helpRequested {
		if err := t.oc.help(t.Usage()); err != nil && !errors.Is(err, errHelpRequested) {
			return err
		}
		return nil
	}
	if missing, ok := t.oc.Check(args); !ok {
		return fmt.Errorf("not found required options %s", missing)
	}

	for _, option := range options {
		handler, _ := t.oc.Get(option.name)
		if err := handler(option.value); err != nil {
			if errors.Is(err, errHelpRequested) {
				return nil
			}
			return err
		}
	}

	var argument T
	if t.oh != nil {
		argument = t.oh.Get()
	}
	complete := &sync.WaitGroup{}
	progressStarted := false
	var progressOnce sync.Once
	var progressDone chan struct{}
	stopProgress := make(chan struct{})
	t.ch.Progress(argument, func(progresses []ICommandProgressHandler) {
		if len(progresses) == 0 {
			return
		}
		progressOnce.Do(func() {
			progressStarted = true
			progressDone = make(chan struct{})
			complete.Add(len(progresses))
			threading.RunTask(func(...any) {
				defer close(progressDone)
				printProgress(progresses, complete, stopProgress)
			}, nil)
		})
	})
	var data []any
	var invokeErr error
	if handler, ok := t.ch.(ICommandHandlerWithError[T]); ok {
		data, invokeErr = handler.InvokeWithError(argument)
	} else {
		data = t.ch.Invoke(argument)
	}
	var progressErr error
	if progressStarted {
		timeout := t.progressWaitTimeout
		if timeout <= 0 {
			timeout = defaultProgressWaitTimeout
		}
		progressErr = waitForProgress(progressDone, stopProgress, timeout)
	}
	if cb != nil {
		cb(data)
	}
	if invokeErr != nil {
		if progressErr != nil {
			return errors.Join(invokeErr, progressErr)
		}
		return invokeErr
	}
	return progressErr
}

func (t *CommandInvoker[T]) Usage() string {
	if t == nil || t.ch == nil {
		return ""
	}
	return t.ch.Usage()
}

func waitForProgress(done <-chan struct{}, stop chan struct{}, timeout time.Duration) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return nil
	case <-timer.C:
	}

	select {
	case <-done:
		return nil
	default:
	}

	close(stop)
	grace := time.NewTimer(progressStopGrace)
	defer grace.Stop()
	select {
	case <-done:
		return fmt.Errorf("%w after %s", ErrProgressWaitTimeout, timeout)
	case <-grace.C:
		return fmt.Errorf("%w after %s; renderer did not stop within %s", ErrProgressWaitTimeout, timeout, progressStopGrace)
	}
}
