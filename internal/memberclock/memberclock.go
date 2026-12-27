// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package memberclock is the time one member of an archive may take, for
// the gofast command: gofast.Walk finds the clock in its context, stops
// unpacking a member that passes its limit, and goes on with the next; the
// command takes what unpacking took from the time the member has to be
// read in.
package memberclock

import (
	"context"
	"time"
)

// Clock is the clock of the members of one walk, one at a time. It is
// used on the walk's goroutine only, which is also that of the functions
// the walk calls. The methods of a nil Clock do nothing.
type Clock struct {
	Limit time.Duration
	// Err is the error of a member that passes Limit.
	Err error
	// Now gives the time; nil is time.Now. A test has a clock of its own:
	// that of a system can move in steps longer than a member takes.
	Now func() time.Time

	running      bool
	began        time.Time
	waited, used time.Duration
}

type key struct{}

// With returns ctx with c in it.
func With(ctx context.Context, c *Clock) context.Context { return context.WithValue(ctx, key{}, c) }

// From returns the clock in ctx, or nil.
func From(ctx context.Context) *Clock {
	c, _ := ctx.Value(key{}).(*Clock)
	return c
}

// Reset begins a member that is not unpacked, or not yet.
func (c *Clock) Reset() {
	if c != nil {
		c.running, c.waited, c.used = false, 0, 0
	}
}

// Start begins the unpacking of a member, and Stop ends it.
func (c *Clock) Start() {
	if c != nil {
		c.Reset()
		c.running, c.began = true, c.now()
	}
}

func (c *Clock) Stop() {
	if c != nil && c.running {
		c.used, c.running = c.Used(), false
	}
}

func (c *Clock) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Waited leaves d, a time spent waiting for memory others hold, out of
// what the unpacking took.
func (c *Clock) Waited(d time.Duration) {
	if c != nil {
		c.waited += d
	}
}

// Used is what unpacking the member took, so far if it goes on.
func (c *Clock) Used() time.Duration {
	switch {
	case c == nil:
		return 0
	case c.running:
		return c.now().Sub(c.began) - c.waited
	}
	return c.used
}

// Late returns Err if the member being unpacked has passed the limit.
func (c *Clock) Late() error {
	if c != nil && c.running && c.Used() > c.Limit {
		return c.Err
	}
	return nil
}
