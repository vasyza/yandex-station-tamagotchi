//go:build !linux

package display

import "errors"

func Open(device string) (Screen, error) {
	return nil, errors.New("Linux fbdev screen is only supported on Linux")
}
