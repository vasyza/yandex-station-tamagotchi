package app

import (
	"io"
	"log"
	"path/filepath"
	"testing"
	"time"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
	"github.com/vasyza/yandex-station-tamagotchi/internal/music"
	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
	"github.com/vasyza/yandex-station-tamagotchi/internal/voice"
)

type fakeScreen struct {
	frame  display.Frame
	writes int
}

func (f *fakeScreen) WriteFrame(fr display.Frame) error {
	f.frame = fr
	f.writes++
	return nil
}

func (f *fakeScreen) ReadFrame() (display.Frame, error) { return f.frame, nil }
func (f *fakeScreen) Matches(fr display.Frame) bool     { return f.frame == fr }
func (f *fakeScreen) Close() error                      { return nil }

func TestControllerExclusiveLEDListeningAndMusic(t *testing.T) {
	now := time.Date(2026, 12, 23, 16, 20, 15, 0, time.UTC)
	scr := &fakeScreen{}
	p := pet.New(7, now)
	canceled, paused := 0, 0
	gateEnabled := false
	stateFile := filepath.Join(t.TempDir(), "state.json")

	ctrl := NewController(scr, p, log.New(io.Discard, "", 0), stateFile,
		func() { canceled++ },
		func() { paused++ },
		func(on bool) { gateEnabled = on },
	)

	ctrl.Tick(now)
	if scr.writes != 0 || gateEnabled {
		t.Fatalf("hidden controller should leave native clock untouched: writes=%d gate=%v", scr.writes, gateEnabled)
	}

	ctrl.HandleVoice(voice.Event{Kind: voice.EventPetCommand, Action: pet.ActionShow}, now.Add(time.Second))
	if canceled != 1 || !gateEnabled || !p.Active() {
		t.Fatalf("expected cancel=1 gate=true active=true, got cancel=%d gate=%v active=%v", canceled, gateEnabled, p.Active())
	}
	tCur := now.Add(10 * time.Second)
	for i := 0; i < 80; i++ {
		tCur = tCur.Add(pet.FrameInterval)
		ctrl.Tick(tCur)
	}

	ctrl.HandleVoice(voice.Event{Kind: voice.EventAliceListening}, tCur)
	if !p.Listening() {
		t.Fatal("expected pet listening on EventAliceListening")
	}
	var aliceEyes display.Frame
	aliceEyes[1][10] = 180
	if block, _, _ := ctrl.InspectExternalFrame(aliceEyes, tCur); !block {
		t.Fatal("expected fb4 gate to keep blocking Alice eyes while Tamagotchi listens")
	}
	ctrl.HandleVoice(voice.Event{Kind: voice.EventAliceIdle}, tCur.Add(time.Second))
	if p.Listening() {
		t.Fatal("expected pet listening cleared on EventAliceIdle")
	}

	ctrl.HandleAirplayMusic(music.AirplayEvent{Playing: true}, tCur.Add(2*time.Second))
	ctrl.Tick(tCur.Add(2*time.Second + pet.FrameInterval))
	if p.Mode() != pet.ModeDancing {
		t.Fatalf("expected ModeDancing on AirPlay music, got %v", p.Mode())
	}
	ctrl.HandleAirplayMusic(music.AirplayEvent{Playing: false}, tCur.Add(3*time.Second))
	ctrl.Tick(tCur.Add(5 * time.Second))
	if p.Mode() != pet.ModeAlive {
		t.Fatalf("expected ModeAlive after AirPlay stops, got %v", p.Mode())
	}

	ctrl.HandleVoice(voice.Event{Kind: voice.EventNativeAudioPlaying}, tCur.Add(6*time.Second))
	ctrl.Tick(tCur.Add(6*time.Second + pet.FrameInterval))
	if p.Mode() != pet.ModeDancing {
		t.Fatalf("expected ModeDancing on native Yandex music, got %v", p.Mode())
	}
	ctrl.HandleVoice(voice.Event{Kind: voice.EventNativeAudioStopped}, tCur.Add(7*time.Second))
	ctrl.Tick(tCur.Add(9 * time.Second))
	if p.Mode() != pet.ModeAlive {
		t.Fatalf("expected ModeAlive after native music stops, got %v", p.Mode())
	}

	cmdAt := tCur.Add(10 * time.Second)
	ctrl.HandleVoice(voice.Event{Kind: voice.EventPetCommand, Action: pet.ActionBath}, cmdAt)
	ctrl.HandleVoice(voice.Event{Kind: voice.EventNativeAudioDirective}, cmdAt.Add(time.Second))
	ctrl.HandleVoice(voice.Event{Kind: voice.EventNativeAudioPlaying}, cmdAt.Add(1100*time.Millisecond))
	if paused != 2 {
		t.Fatalf("expected 2 fallback music pauses, got %d", paused)
	}

	hideAt := cmdAt.Add(3 * time.Second)
	ctrl.ApplyAction(pet.ActionHide, pet.FoodRandom, hideAt)
	for i := 0; i < 20; i++ {
		ctrl.Tick(hideAt.Add(time.Duration(i) * pet.FrameInterval))
	}
	if p.Active() || gateEnabled {
		t.Fatalf("expected pet hidden and gate detached after bye: active=%v gate=%v", p.Active(), gateEnabled)
	}
}
