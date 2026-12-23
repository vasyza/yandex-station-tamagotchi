package music

import (
	"testing"
	"time"
)

func TestParseAirplayStateLine(t *testing.T) {
	p, ok := ParseAirplayStateLine("2026/12/23 09:00:12 alice_airplay_state state=running connected=true playing=true audible=true")
	if !ok || !p {
		t.Fatalf("expected playing=true ok=true, got (%v, %v)", p, ok)
	}
	p, ok = ParseAirplayStateLine("2026/12/23 09:00:19 alice_airplay_state state=running connected=false playing=false audible=false")
	if !ok || p {
		t.Fatalf("expected playing=false ok=true, got (%v, %v)", p, ok)
	}
	if _, ok := ParseAirplayStateLine("2026/12/23 09:00:15 RTSP POST /feedback"); ok {
		t.Fatal("unrelated line should return ok=false")
	}
}

func TestTrackerDebounce(t *testing.T) {
	var tr Tracker
	now := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	if tr.Active(now) {
		t.Fatal("new tracker should not be active")
	}
	tr.SetAirplay(true, now)
	if !tr.Active(now) {
		t.Fatal("expected active after airplay start")
	}
	tr.SetAirplay(false, now.Add(time.Second))
	if !tr.Active(now.Add(1500 * time.Millisecond)) {
		t.Fatal("expected debounce to keep music active briefly")
	}
	if tr.Active(now.Add(3 * time.Second)) {
		t.Fatal("expected inactive after debounce window")
	}
}
