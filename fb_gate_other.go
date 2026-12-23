//go:build !linux || !arm64

package main

import (
	"log"
	"time"
)

type fbGate interface {
	SetEnabled(bool)
	Stats() (attached bool, blocked, allowed uint64)
	Close()
}

type noopFBGate struct{}

func (noopFBGate) SetEnabled(bool)                             {}
func (noopFBGate) Stats() (bool, uint64, uint64)               { return false, 0, 0 }
func (noopFBGate) Close()                                      {}

func startFBGate(
	_ string,
	_ Screen,
	_ *log.Logger,
	_ func(cur Frame, now time.Time) (block bool, restore Frame, hasRestore bool),
	_ func(cur Frame, now time.Time),
) fbGate {
	return noopFBGate{}
}

func runPtraceSelfTest(_ *log.Logger) error { return nil }
func runPtraceSelfTestChild()               {}
