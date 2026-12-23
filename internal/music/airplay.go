package music

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"time"
)

const DefaultAirplayLogPath = "/data/local/tmp/ya-airplay/run/airplay.log"

type AirplayEvent struct {
	Playing bool
}

// ParseAirplayStateLine extracts audible playback state from station-airplay logs.
func ParseAirplayStateLine(line string) (playing bool, ok bool) {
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

// RunAirplayWatcher tails station-airplay's log read-only so Tamagotchi can
// dance whenever AirPlay 2 audio is playing.
func RunAirplayWatcher(ctx context.Context, path string, out chan<- AirplayEvent) {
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
		case out <- AirplayEvent{Playing: playing}:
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
				sc.Scan()
			}
			found := false
			curPlaying := false
			for sc.Scan() {
				if p, ok := ParseAirplayStateLine(sc.Text()); ok {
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
				if p, ok := ParseAirplayStateLine(line); ok {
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
