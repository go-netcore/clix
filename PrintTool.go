// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

//***************************************************************************
//* 控制台打印工具
//*
//* Create by Shamba Gone 2022-8-20
//*
//* Description:
//* 格式化控制台信息输出
//*
//***************************************************************************

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Heads struct {
	Titles  []string
	Lengths []int
}

func (t *Heads) Ctor() {}

func (t *Heads) CtorDefault(Titles []string, Lengths []int) {
	t.Titles = Titles
	t.Lengths = Lengths
}
func PrintProgress(tasks []ICommandProgressHandler, complete *sync.WaitGroup) {
	printProgress(tasks, complete, nil)
}

func printProgress(tasks []ICommandProgressHandler, complete *sync.WaitGroup, stop <-chan struct{}) {
	if complete == nil || len(tasks) == 0 {
		return
	}

	finished := make([]bool, len(tasks))
	remaining := len(tasks)
	finish := func(index int) {
		if finished[index] {
			return
		}
		finished[index] = true
		remaining--
		complete.Done()
	}
	defer func() {
		for index := range tasks {
			finish(index)
		}
	}()

	for remaining > 0 {
		if progressStopped(stop) {
			return
		}
		for index, task := range tasks {
			if finished[index] {
				continue
			}
			if task == nil || renderProgress(task) {
				finish(index)
			}
		}
		if remaining == 0 {
			return
		}
		if !waitForNextProgress(stop) {
			return
		}
		fmt.Print("\033c")
	}
}

func progressStopped(stop <-chan struct{}) bool {
	if stop == nil {
		return false
	}
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func waitForNextProgress(stop <-chan struct{}) bool {
	if stop == nil {
		time.Sleep(time.Millisecond * 50)
		return true
	}
	timer := time.NewTimer(time.Millisecond * 50)
	defer timer.Stop()
	select {
	case <-stop:
		return false
	case <-timer.C:
		return true
	}
}

func renderProgress(task ICommandProgressHandler) (done bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Fprintf(os.Stderr, "render progress %q failed: %v\n", safeProgressName(task), recovered)
			done = true
		}
	}()
	if !task.Enable() {
		return task.Complete()
	}
	task.Print()
	fmt.Println()
	return task.Complete()
}

func safeProgressName(task ICommandProgressHandler) (name string) {
	defer func() {
		if recover() != nil {
			name = "<unknown>"
		}
	}()
	return task.Name()
}
