package main

import (
	"strconv"
	"strings"
)

// parseFtraceIoctlTID extracts the thread ID from a Linux ftrace sys_enter_ioctl line,
// e.g. " Native: 4801010-4957  [001] .... 58140.266416: sys_ioctl(fd: a2, cmd: 4606, arg: ...)".
func parseFtraceIoctlTID(line string) (int, bool) {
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
