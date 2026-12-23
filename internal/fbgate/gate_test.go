package fbgate

import "testing"

func TestParseFtraceIoctlTID(t *testing.T) {
	cases := []struct {
		line string
		tid  int
		ok   bool
	}{
		{" Native: 4801010-4957  [001] .... 58140.266416: sys_ioctl(fd: a2, cmd: 4606, arg: 7f8a1234)", 4957, true},
		{"   foo-bar-12345 [000] d... 12.345678: sys_ioctl(fd: 3, cmd: 4606, arg: 0)", 12345, true},
		{"# tracer: nop", 0, false},
		{"   other-99 [000] .... 12.0: sys_futex()", 0, false},
	}
	for _, tc := range cases {
		tid, ok := ParseFtraceIoctlTID(tc.line)
		if ok != tc.ok || tid != tc.tid {
			t.Errorf("ParseFtraceIoctlTID(%q) = (%d, %v), want (%d, %v)", tc.line, tid, ok, tc.tid, tc.ok)
		}
	}
}
