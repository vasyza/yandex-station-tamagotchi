package main

import (
	"encoding/binary"
	"io"
	"log"
	"math"
	"path/filepath"
	"testing"
	"time"
)

type fakeScreen struct {
	frame  Frame
	writes int
}

func (f *fakeScreen) WriteFrame(fr Frame) error {
	f.frame = fr
	f.writes++
	return nil
}

func (f *fakeScreen) ReadFrame() (Frame, error) {
	return f.frame, nil
}

func (f *fakeScreen) Matches(fr Frame) bool {
	return f.frame == fr
}

func (f *fakeScreen) Close() error { return nil }

func countLit(fr Frame) int {
	n := 0
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			if fr[y][x] > 0 {
				n++
			}
		}
	}
	return n
}

func TestPetAllModesEvolutionAndPersistence(t *testing.T) {
	now := time.Date(2026, 12, 23, 16, 20, 10, 0, time.UTC)
	pet := NewPet(42, now)
	if pet.Active() || pet.Stage() != StageBaby {
		t.Fatalf("new pet: active=%v stage=%v, want false/baby", pet.Active(), pet.Stage())
	}

	pet.Handle(ActionShow, now)
	for i := 0; i < 80; i++ {
		fr := pet.Step(now.Add(time.Duration(i) * frameInterval))
		if countLit(fr) < 18 {
			t.Fatalf("hatch frame %d looks blank (lit=%d)", i, countLit(fr))
		}
	}
	if pet.Mode() != ModeAlive {
		t.Fatalf("expected ModeAlive after hatch, got %v", pet.Mode())
	}

	// Exercise every new trick, gift, fireworks, buddy, knock, status, bath, play, food!
	actions := []struct {
		act   PetAction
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
		pet.Handle(tc.act, tCur)
		for i := 0; i < tc.ticks; i++ {
			tCur = tCur.Add(frameInterval)
			fr := pet.Step(tCur)
			if countLit(fr) < 18 {
				t.Fatalf("action %s frame %d looks blank (lit=%d)", tc.act, i, countLit(fr))
			}
		}
		if pet.Mode() != ModeAlive {
			t.Fatalf("expected ModeAlive after %s, got %v", tc.act, pet.Mode())
		}
	}

	// Verify XP progressed and evolution occurred beyond StageBaby.
	if pet.Stage() < StageAdult {
		t.Fatalf("expected evolution >= StageAdult after all actions, got stage=%s xp=%d", pet.Stage(), pet.CareXP())
	}

	// Verify all weather backgrounds render cleanly without panic/blank frames.
	for _, w := range []WeatherKind{WeatherSun, WeatherNight, WeatherCloudy, WeatherRain, WeatherSnow, WeatherStorm} {
		pet.SetLiveWeather(w)
		for i := 0; i < 15; i++ {
			tCur = tCur.Add(frameInterval)
			fr := pet.Step(tCur)
			if countLit(fr) < 20 {
				t.Fatalf("weather %s frame %d looks blank", w, i)
			}
		}
	}

	// Verify automatic midnight fireworks on Jan 1 00:00!
	ny := time.Date(2027, 1, 1, 0, 0, 5, 0, time.UTC)
	pet.Step(ny)
	if pet.Mode() != ModeFireworks {
		t.Fatalf("expected midnight Jan 1 auto-fireworks, got mode=%v", pet.Mode())
	}

	// Verify state persistence round-trip!
	stateFile := filepath.Join(t.TempDir(), "pet_state.json")
	if err := savePetState(stateFile, pet.ExportState(ny)); err != nil {
		t.Fatalf("savePetState failed: %v", err)
	}
	loaded, ok := loadPetState(stateFile, ny.Add(time.Hour))
	if !ok {
		t.Fatal("loadPetState failed")
	}
	pet2 := NewPet(99, ny.Add(time.Hour))
	pet2.RestoreState(loaded, ny.Add(time.Hour))
	if pet2.CareXP() != pet.CareXP() || pet2.Stage() != pet.Stage() {
		t.Fatalf("restored state mismatch: xp=%d/%d stage=%s/%s", pet2.CareXP(), pet.CareXP(), pet2.Stage(), pet.Stage())
	}
}

func TestWeatherGeosyncAndCodeMapping(t *testing.T) {
	buf := make([]byte, 20)
	buf[0] = 0x0a
	buf[1] = 0x12
	buf[2] = 0x09
	binary.LittleEndian.PutUint64(buf[3:11], math.Float64bits(55.7558))
	buf[11] = 0x11
	binary.LittleEndian.PutUint64(buf[12:20], math.Float64bits(37.6173))

	lat, lon, ok := parseGeosyncCoords(buf)
	if !ok || lat != 55.8 || lon != 37.6 {
		t.Fatalf("parseGeosyncCoords = (%v, %v, %v), want (55.8, 37.6, true)", lat, lon, ok)
	}
	if got := mapOpenMeteoCode(0, 1); got != WeatherSun {
		t.Fatalf("code 0 day = %s, want sun", got)
	}
	if got := mapOpenMeteoCode(0, 0); got != WeatherNight {
		t.Fatalf("code 0 night = %s, want night", got)
	}
	if got := mapOpenMeteoCode(61, 1); got != WeatherRain {
		t.Fatalf("code 61 = %s, want rain", got)
	}
	if got := mapOpenMeteoCode(73, 1); got != WeatherSnow {
		t.Fatalf("code 73 = %s, want snow", got)
	}
	if got := mapOpenMeteoCode(95, 1); got != WeatherStorm {
		t.Fatalf("code 95 = %s, want storm", got)
	}
}

func TestControllerExclusiveLEDListeningAndMusic(t *testing.T) {
	now := time.Date(2026, 12, 23, 16, 20, 15, 0, time.UTC)
	scr := &fakeScreen{}
	pet := NewPet(7, now)
	canceled, paused := 0, 0
	gateEnabled := false
	stateFile := filepath.Join(t.TempDir(), "state.json")
	ctrl := newController(scr, pet, log.New(io.Discard, "", 0), stateFile,
		func() { canceled++ },
		func() { paused++ },
		func(on bool) { gateEnabled = on },
	)

	ctrl.tick(now)
	if scr.writes != 0 || gateEnabled {
		t.Fatalf("hidden controller should leave native clock untouched: writes=%d gate=%v", scr.writes, gateEnabled)
	}

	ctrl.handleVoice(VoiceEvent{Kind: VoicePetCommand, Action: ActionShow}, now.Add(time.Second))
	if canceled != 1 || !gateEnabled || !pet.Active() {
		t.Fatalf("expected cancel=1 gate=true active=true, got cancel=%d gate=%v active=%v", canceled, gateEnabled, pet.Active())
	}
	tCur := now.Add(10 * time.Second)
	for i := 0; i < 80; i++ {
		tCur = tCur.Add(frameInterval)
		ctrl.tick(tCur)
	}

	ctrl.handleVoice(VoiceEvent{Kind: VoiceAliceListening}, tCur)
	if !pet.Listening() {
		t.Fatal("expected pet listening on VoiceAliceListening")
	}
	var aliceEyes Frame
	aliceEyes[1][10] = 180
	if block, _, _ := ctrl.inspectExternalFrame(aliceEyes, tCur); !block {
		t.Fatal("expected fb4 gate to keep blocking Alice eyes while Tamagotchi listens")
	}
	ctrl.handleVoice(VoiceEvent{Kind: VoiceAliceIdle}, tCur.Add(time.Second))
	if pet.Listening() {
		t.Fatal("expected pet listening cleared on VoiceAliceIdle")
	}

	ctrl.handleAirplayMusic(AirplayMusicEvent{Playing: true}, tCur.Add(2*time.Second))
	ctrl.tick(tCur.Add(2*time.Second + frameInterval))
	if pet.Mode() != ModeDancing {
		t.Fatalf("expected ModeDancing on AirPlay music, got %v", pet.Mode())
	}
	ctrl.handleAirplayMusic(AirplayMusicEvent{Playing: false}, tCur.Add(3*time.Second))
	ctrl.tick(tCur.Add(5 * time.Second))
	if pet.Mode() != ModeAlive {
		t.Fatalf("expected ModeAlive after AirPlay stops, got %v", pet.Mode())
	}

	ctrl.handleVoice(VoiceEvent{Kind: VoiceNativeAudioPlaying}, tCur.Add(6*time.Second))
	ctrl.tick(tCur.Add(6*time.Second + frameInterval))
	if pet.Mode() != ModeDancing {
		t.Fatalf("expected ModeDancing on native Yandex music, got %v", pet.Mode())
	}
	ctrl.handleVoice(VoiceEvent{Kind: VoiceNativeAudioStopped}, tCur.Add(7*time.Second))
	ctrl.tick(tCur.Add(9 * time.Second))
	if pet.Mode() != ModeAlive {
		t.Fatalf("expected ModeAlive after native music stops, got %v", pet.Mode())
	}

	cmdAt := tCur.Add(10 * time.Second)
	ctrl.handleVoice(VoiceEvent{Kind: VoicePetCommand, Action: ActionBath}, cmdAt)
	ctrl.handleVoice(VoiceEvent{Kind: VoiceNativeAudioDirective}, cmdAt.Add(time.Second))
	ctrl.handleVoice(VoiceEvent{Kind: VoiceNativeAudioPlaying}, cmdAt.Add(1100*time.Millisecond))
	if paused != 2 {
		t.Fatalf("expected 2 fallback music pauses, got %d", paused)
	}

	hideAt := cmdAt.Add(3 * time.Second)
	ctrl.applyAction(ActionHide, FoodRandom, hideAt)
	for i := 0; i < 20; i++ {
		ctrl.tick(hideAt.Add(time.Duration(i) * frameInterval))
	}
	if pet.Active() || gateEnabled {
		t.Fatalf("expected pet hidden and gate detached after bye: active=%v gate=%v", pet.Active(), gateEnabled)
	}
}

func TestParseAirplayStateLine(t *testing.T) {
	p, ok := parseAirplayStateLine("2026/12/23 09:00:12 alice_airplay_state state=running connected=true playing=true audible=true")
	if !ok || !p {
		t.Fatalf("expected playing=true ok=true, got (%v, %v)", p, ok)
	}
	p, ok = parseAirplayStateLine("2026/12/23 09:00:19 alice_airplay_state state=running connected=false playing=false audible=false")
	if !ok || p {
		t.Fatalf("expected playing=false ok=true, got (%v, %v)", p, ok)
	}
	if _, ok := parseAirplayStateLine("2026/12/23 09:00:15 RTSP POST /feedback"); ok {
		t.Fatal("unrelated line should return ok=false")
	}
}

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
		tid, ok := parseFtraceIoctlTID(tc.line)
		if ok != tc.ok || tid != tc.tid {
			t.Errorf("parseFtraceIoctlTID(%q) = (%d, %v), want (%d, %v)", tc.line, tid, ok, tc.tid, tc.ok)
		}
	}
}
