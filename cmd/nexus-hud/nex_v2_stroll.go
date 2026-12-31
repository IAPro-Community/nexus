package main

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktop"
)

const (
	nexStrollEvery  = 10 * time.Minute
	nexStrollSpread = 10 * time.Minute
	// How often a waiting stroll looks whether it may go on.
	nexStrollWait = 500 * time.Millisecond
)

// nexStrollRunner takes Nex for a walk now and then. Between walks it only has
// one sleeping timer.
type nexStrollRunner struct {
	controller *desktop.NexV2Controller
	visible    func() bool
	announce   func(direction int)
	pause      func() time.Duration
	random     func() float64
}

func newNexStrollRunner(controller *desktop.NexV2Controller, visible func() bool, announce func(int)) *nexStrollRunner {
	return &nexStrollRunner{
		controller: controller,
		visible:    visible,
		announce:   announce,
		pause:      func() time.Duration { return nexStrollEvery + rand.N(nexStrollSpread) },
		random:     rand.Float64,
	}
}

func (r *nexStrollRunner) Run(ctx context.Context) {
	timer := time.NewTimer(r.pause())
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if r.visible() && r.controller.BeginStroll(r.random) {
			r.walk(ctx)
		}
		timer.Reset(r.pause())
	}
}

func (r *nexStrollRunner) walk(ctx context.Context) {
	direction := 0
	turn := func(next int) {
		if next != direction {
			direction = next
			r.announce(next)
		}
	}
	timer := time.NewTimer(desktop.NexStrollFrame)
	defer timer.Stop()
	defer turn(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		wait := desktop.NexStrollFrame
		if r.visible() {
			step := r.controller.StepStroll(desktop.NexStrollFrame)
			turn(step.Direction)
			if step.Done {
				return
			}
			if step.Direction == 0 {
				wait = nexStrollWait
			}
		} else {
			turn(0)
			wait = nexStrollWait
		}
		timer.Reset(wait)
	}
}
