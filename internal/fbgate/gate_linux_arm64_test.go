//go:build linux && arm64

package fbgate

import (
	"testing"
	"unsafe"
)

func TestArm64PtraceStructSizes(t *testing.T) {
	if got := unsafe.Sizeof(arm64PtRegs{}); got != 272 {
		t.Fatalf("sizeof(arm64PtRegs) = %d, want 272", got)
	}
	if got := unsafe.Sizeof(ptraceIovec{}); got != 16 {
		t.Fatalf("sizeof(ptraceIovec) = %d, want 16", got)
	}
}
