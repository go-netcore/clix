// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"fmt"
	"strings"
)

type OptionsCollection struct {
	options  map[string]func(string) error
	usage    map[string]string
	requires []string
	hasArg   map[string]bool
}

func (t *OptionsCollection) Ctor() {
	t.options = make(map[string]func(string) error)
	t.usage = make(map[string]string)
	t.requires = make([]string, 0)
	t.hasArg = make(map[string]bool)
	t.options["h"] = t.help
}

func (t *OptionsCollection) Add(opt string, handler func(string) error, usage string, required, hasArg bool) {
	t.options[opt] = handler
	t.usage[opt] = usage
	if required {
		t.requires = append(t.requires, opt)
	}
	t.hasArg[opt] = hasArg
}

func (t *OptionsCollection) Get(opt string) (func(string) error, bool) {
	f, ok := t.options[opt]
	return f, ok
}

func (t *OptionsCollection) Check(args []string) (string, bool) {
	opts := make(map[string]int)
	for i, v := range t.requires {
		opts[v] = i
	}
	for _, v := range args {
		option := strings.Split(v, " ")
		if _, ok := opts[option[0]]; ok {
			delete(opts, option[0])
		}
	}
	r := make([]string, 0)
	o := len(opts) == 0
	if !o {
		for k, _ := range opts {
			r = append(r, "-"+k)
		}
	}
	return strings.Join(r, ","), o
}

func (t *OptionsCollection) HasArgument(opt, arg string) (bool, string) {
	str := ""
	if t.hasArg[opt] && arg == "" {
		str = fmt.Sprintf("not found argument for option [-%s]", opt)
	}
	if !t.hasArg[opt] && arg != "" {
		str = fmt.Sprintf("option [-%s] cannot have parameters", opt)

	}

	return t.hasArg[opt] == (arg != ""), str
}

func (t *OptionsCollection) help(s string) error {
	fmt.Println()
	fmt.Println("available options of the command:")
	opts := make(map[string]int)
	for i, v := range t.requires {
		opts[v] = i
	}
	for c, u := range t.usage {
		str := ""
		if _, ok := opts[c]; ok {
			str = "required arguments"
		} else {
			str = "optional arguments"
		}
		fmt.Printf("  %-6s - %s : %s", "[-"+c+"]", u, str)
		fmt.Println()
	}
	fmt.Println("Usage: gnc [command] -[option] <argument>")
	return fmt.Errorf("")
}
