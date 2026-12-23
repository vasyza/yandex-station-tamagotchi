package main

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"time"
)

const (
	defaultAirplayLogPath = "/data/local/tmp/ya-airplay/run/airplay.log"
	musicStopDebounce     = 1500 * time.Millisecond
)

type AirplayMusicEvent struct {
	Playing bool
}

// parseAirplayStateLine extracts audible playback state from station-airplay logs:
// "2026/12/23 09:00:12 alice_airplay_state state=running connected=true playing=true audible=true"
func parseAirplayStateLine(line string) (playing bool, ok bool) {
	if !strings.Contains(line, "alice_airplay_state ") {
		return false, false
	}
	if strings.Contains(line, "audible=true") {
		return true, true
	}
	if strings.Contains(line, "audible=false") || strings.Contains(line, "playing=false") {
		return false, true
	}
	return false, false
}

// runAirplayLogWatcher tails station-airplay's log read-only so Tamagotchi can
// put on headphones and dance whenever AirPlay 2 music is playing.
func runAirplayLogWatcher(ctx context.Context, path string, out chan<- AirplayMusicEvent) {
	if path == "" {
		return
	}

	var offset int64
	initialized := false
	lastSent := false
	hasSent := false

	emit := func(playing bool) {
		if hasSent && playing == lastSent {
			return
		}
		lastSent = playing
		hasSent = true
		select {
		case out <- AirplayMusicEvent{Playing: playing}:
		case <-ctx.Done():
		}
	}

	readNewLines := func() {
		f, err := os.Open(path)
		if err != nil {
			return
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return
		}
		size := fi.Size()

		if !initialized {
			// On startup, scan only the last 32KB to recover current state cleanly.
			start := size - 32*1024
			if start < 0 {
				start = 0
			}
			if _, err := f.Seek(start, io.SeekStart); err != nil {
				return
			}
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 0, 8*1024), 64*1024)
			if start > 0 {
				sc.Scan() // discard partial first line
			}
			found := false
			curPlaying := false
			for sc.Scan() {
				if p, ok := parseAirplayStateLine(sc.Text()); ok {
					curPlaying = p
					found = true
				}
			}
			offset = size
			initialized = true
			if found {
				emit(curPlaying)
			}
			return
		}

		if size < offset {
			// Log file was truncated or rotated.
			offset = 0
		}
		if size == offset {
			return
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return
		}
		r := bufio.NewReader(f)
		for {
			line, err := r.ReadString('\n')
			if len(line) > 0 && (err == nil || strings.HasSuffix(line, "\n")) {
				offset += int64(len(line))
				if p, ok := parseAirplayStateLine(line); ok {
					emit(p)
				}
			}
			if err != nil {
				break
			}
		}
	}

	readNewLines()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			readNewLines()
		}
	}
}

// musicTracker combines native Yandex Music and AirPlay 2 states with a short
// stop debounce so track-switch gaps do not interrupt Tamagotchi's groove.
type musicTracker struct {
	nativePlaying  bool
	airplayPlaying bool
	lastActiveAt   time.Time
}

func (m *musicTracker) SetNative(playing bool, now time.Time) {
	if playing {
		m.nativePlaying = true
		m.lastActiveAt = now
	} else {
		if m.nativePlaying {
			m.lastActiveAt = now
		}
		m.nativePlaying = false
	}
}

func (m *musicTracker) SetAirplay(playing bool, now time.Time) {
	if playing {
		m.airplayPlaying = true
		m.lastActiveAt = now
	} else {
		if m.airplayPlaying {
			m.lastActiveAt = now
		}
		m.airplayPlaying = false
	}
}

func (m *musicTracker) Active(now time.Time) bool {
	if m.nativePlaying || m.airplayPlaying {
		return true
	}
	if !m.lastActiveAt.IsZero() && now.Sub(m.lastActiveAt) < musicStopDebounce {
		return true
	}
	return false
}
