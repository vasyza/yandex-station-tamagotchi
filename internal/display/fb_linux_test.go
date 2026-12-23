//go:build linux

package display

import (
	"testing"
	"unsafe"
)

func TestFBStructSizes(t *testing.T) {
	if got := unsafe.Sizeof(fbVarScreenInfo{}); got != 160 {
		t.Fatalf("sizeof(fbVarScreenInfo) = %d, want 160", got)
	}
	if got := unsafe.Sizeof(fbFixScreenInfo{}); got != 80 {
		t.Fatalf("sizeof(fbFixScreenInfo) = %d, want 80", got)
	}
}
