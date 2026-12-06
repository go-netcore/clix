// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

// ICommandProgressHandler is rendered from a separate goroutine while the
// command is running. Implementations must synchronize mutable state between
// Add/Start/Error and the read-only rendering methods.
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
	// Enable reports whether Print should run. Disabled tasks are still polled
	// for Complete so command completion is not blocked by suppressed output.
	Enable() bool
	Print()
}
