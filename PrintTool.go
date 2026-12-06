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
	"C"
	"fmt"
	"strconv"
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
	//var mode C.DWORD
	dones := make(map[string]any)
	for {
		for _, p := range tasks {
			p.Print()
			fmt.Println()
			_, ok := dones[p.Name()]
			if p.Complete() && !ok {
				dones[p.Name()] = ""
				complete.Done()
				if len(dones) == len(tasks) {
					return
				}
			}
		}
		time.Sleep(time.Millisecond * 50)
		//handle := C.GetStdHandle(C.STD_OUTPUT_HANDLE)
		//C.GetConsoleMode(handle, &mode)
		//C.SetConsoleMode(handle, mode|0x0004)
		fmt.Printf("\033c")
	}
}

func toString(obj any) string {
	r := ""
	switch t := obj.(type) {
	case int:
		r = strconv.Itoa(t)
	case int8:
		r = strconv.FormatInt(int64(t), 10)
	case int16:
		r = strconv.FormatInt(int64(t), 10)
	case int64:
		r = strconv.FormatInt(t, 10)
	case string:
		r = t
	}
	return r
}
