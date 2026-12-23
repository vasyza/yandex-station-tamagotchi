package pet

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
	"github.com/vasyza/yandex-station-tamagotchi/internal/weather"
)

func countLit(fr display.Frame) int {
	n := 0
	for y := 0; y < display.Height; y++ {
		for x := 0; x < display.Width; x++ {
			if fr[y][x] > 0 {
				n++
			}
		}
	}
	return n
}

func TestPetAllModesEvolutionAndPersistence(t *testing.T) {
	now := time.Date(2026, 12, 23, 16, 20, 10, 0, time.UTC)
	p := New(42, now)
	if p.Active() || p.Stage() != StageBaby {
		t.Fatalf("new pet: active=%v stage=%v, want false/baby", p.Active(), p.Stage())
	}

	p.Handle(ActionShow, now)
	for i := 0; i < 80; i++ {
		fr := p.Step(now.Add(time.Duration(i) * FrameInterval))
		if countLit(fr) < 18 {
			t.Fatalf("hatch frame %d looks blank (lit=%d)", i, countLit(fr))
		}
	}
	if p.Mode() != ModeAlive {
		t.Fatalf("expected ModeAlive after hatch, got %v", p.Mode())
	}

	actions := []struct {
		act   Action
		ticks int
	}{
		{ActionFeed, 180},
		{ActionBath, 130},
		{ActionPlay, 180},
		{ActionCoffee, 135},
		{ActionFlip, 95},
		{ActionScare, 95},
		{ActionTickle, 140},
		{ActionGift, 120},
		{ActionFireworks, 180},
		{ActionFriend, 135},
		{ActionPet, 95},
		{ActionStatus, 60},
		{ActionKnock, 60},
	}
	tCur := now.Add(10 * time.Second)
	for _, tc := range actions {
		p.Handle(tc.act, tCur)
		for i := 0; i < tc.ticks; i++ {
			tCur = tCur.Add(FrameInterval)
			fr := p.Step(tCur)
			if countLit(fr) < 18 {
				t.Fatalf("action %s frame %d looks blank (lit=%d)", tc.act, i, countLit(fr))
			}
		}
		if p.Mode() != ModeAlive {
			t.Fatalf("expected ModeAlive after %s, got %v", tc.act, p.Mode())
		}
	}

	if p.Stage() < StageAdult {
		t.Fatalf("expected evolution >= StageAdult after all actions, got stage=%s xp=%d", p.Stage(), p.CareXP())
	}

	for _, w := range []weather.Kind{weather.Sun, weather.Night, weather.Cloudy, weather.Rain, weather.Snow, weather.Storm} {
		p.SetLiveWeather(w)
		for i := 0; i < 15; i++ {
			tCur = tCur.Add(FrameInterval)
			fr := p.Step(tCur)
			if countLit(fr) < 20 {
				t.Fatalf("weather %s frame %d looks blank", w, i)
			}
		}
	}

	ny := time.Date(2027, 1, 1, 0, 0, 5, 0, time.UTC)
	p.Step(ny)
	if p.Mode() != ModeFireworks {
		t.Fatalf("expected midnight Jan 1 auto-fireworks, got mode=%v", p.Mode())
	}

	stateFile := filepath.Join(t.TempDir(), "pet_state.json")
	if err := SaveStateFile(stateFile, p.ExportState(ny)); err != nil {
		t.Fatalf("SaveStateFile failed: %v", err)
	}
	loaded, ok := LoadState(stateFile, ny.Add(time.Hour))
	if !ok {
		t.Fatal("LoadState failed")
	}
	p2 := New(99, ny.Add(time.Hour))
	p2.RestoreState(loaded, ny.Add(time.Hour))
	if p2.CareXP() != p.CareXP() || p2.Stage() != p.Stage() {
		t.Fatalf("restored state mismatch: xp=%d/%d stage=%s/%s", p2.CareXP(), p.CareXP(), p2.Stage(), p.Stage())
	}
}
