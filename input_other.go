//go:build !linux

package main

const defaultInputDev = "/dev/input/event0"

func cancelAliceDialog(dev string) error {
	return nil
}
