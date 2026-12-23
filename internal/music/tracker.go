package music

import "time"

const stopDebounce = 1500 * time.Millisecond

// Tracker combines native Yandex Music and AirPlay 2 playback states with a
// short stop debounce so track-switch gaps do not interrupt dancing.
type Tracker struct {
	nativePlaying  bool
	airplayPlaying bool
	lastActiveAt   time.Time
}

func (m *Tracker) SetNative(playing bool, now time.Time) {
	if playing {
		m.nativePlaying = true
		m.lastActiveAt = now
		return
	}
	if m.nativePlaying {
		m.lastActiveAt = now
	}
	m.nativePlaying = false
}

func (m *Tracker) SetAirplay(playing bool, now time.Time) {
	if playing {
		m.airplayPlaying = true
		m.lastActiveAt = now
		return
	}
	if m.airplayPlaying {
		m.lastActiveAt = now
	}
	m.airplayPlaying = false
}

func (m *Tracker) Active(now time.Time) bool {
	if m.nativePlaying || m.airplayPlaying {
		return true
	}
	return !m.lastActiveAt.IsZero() && now.Sub(m.lastActiveAt) < stopDebounce
}
