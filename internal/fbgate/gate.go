package fbgate

import (
	"strconv"
	"strings"
	"time"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
)

// Gate controls pre-syscall interception of com.yandex.io.sdk's fb4 writes.
type Gate interface {
	SetEnabled(bool)
	Stats() (attached bool, blocked, allowed uint64)
	Close()
}

// InspectFunc decides whether to cancel an incoming FBIOPAN_DISPLAY ioctl.
type InspectFunc func(cur display.Frame, now time.Time) (block bool, restore display.Frame, hasRestore bool)

// ExternalFunc is called when an external frame is allowed through.
type ExternalFunc func(cur display.Frame, now time.Time)

type noopGate struct{}

func (noopGate) SetEnabled(bool)               {}
func (noopGate) Stats() (bool, uint64, uint64) { return false, 0, 0 }
func (noopGate) Close()                        {}

// ParseFtraceIoctlTID extracts the thread ID from a Linux ftrace sys_enter_ioctl line.
func ParseFtraceIoctlTID(line string) (int, bool) {
	if strings.HasPrefix(line, "#") || !strings.Contains(line, "sys_ioctl(") {
		return 0, false
	}
	bracket := strings.IndexByte(line, '[')
	if bracket <= 0 {
		return 0, false
	}
	left := strings.TrimSpace(line[:bracket])
	dash := strings.LastIndexByte(left, '-')
	if dash < 0 || dash+1 >= len(left) {
		return 0, false
	}
	tid, err := strconv.Atoi(left[dash+1:])
	if err != nil || tid <= 0 {
		return 0, false
	}
	return tid, true
}
