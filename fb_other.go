//go:build !linux

package main

import "errors"

func openScreen(device string) (Screen, error) {
	return nil, errors.New("Linux fbdev screen is only supported on Linux")
}
