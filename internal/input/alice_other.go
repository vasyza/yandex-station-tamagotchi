//go:build !linux

package input

const DefaultDevice = "/dev/input/event0"

func CancelAliceDialog(dev string) error {
	return nil
}
