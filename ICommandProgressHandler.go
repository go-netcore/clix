// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

type ICommandProgressHandler interface {
	Head() string
	Name() string
	Start()
	Add(int)
	Current() int
	Total() int
	Percent() int
	Error() string
	Complete() bool
	Enable() bool
	Print()
}
