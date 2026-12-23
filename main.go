package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	_ "time/tzdata"
)

const frameInterval = 83 * time.Millisecond // ~12 FPS animation step

type gateSnapshot struct {
	active      bool
	mode        PetMode
	stage       PetStage
	xp          int
	hunger      int
	clean       int
	mood        int
	listening   bool
	music       bool
	festive     bool
	weather     WeatherKind
	hasWritten  bool
	lastWritten Frame
}

type manualCmd struct {
	action          PetAction
	food            FoodKind
	setWeather      bool
	weatherOverride *WeatherKind
}

type controller struct {
	screen               Screen
	pet                  *Pet
	logger               *log.Logger
	statePath            string
	cancelDialog         func()
	pauseNative          func()
	setGateEnabled       func(bool)
	activeFlag           atomic.Bool
	music                musicTracker
	suppressMusicUntil   time.Time
	lastCancelAt         time.Time
	lastDirectivePauseAt time.Time
	lastPlayingPauseAt   time.Time
	lastStateSaveAt      time.Time
	hasWritten           bool
	lastWritten          Frame

	gateMu    sync.Mutex
	gateState gateSnapshot
}

func newController(screen Screen, pet *Pet, logger *log.Logger, statePath string, cancelDialog, pauseNative func(), setGateEnabled func(bool)) *controller {
	return &controller{
		screen:         screen,
		pet:            pet,
		logger:         logger,
		statePath:      statePath,
		cancelDialog:   cancelDialog,
		pauseNative:    pauseNative,
		setGateEnabled: setGateEnabled,
	}
}

func (c *controller) syncGateState(now time.Time) {
	h, cl, m := c.pet.Stats()
	c.gateMu.Lock()
	c.gateState = gateSnapshot{
		active:      c.pet.Active(),
		mode:        c.pet.Mode(),
		stage:       c.pet.Stage(),
		xp:          c.pet.CareXP(),
		hunger:      h,
		clean:       cl,
		mood:        m,
		listening:   c.pet.Listening(),
		music:       c.music.Active(now),
		festive:     c.pet.IsFestive(now),
		weather:     c.pet.EffectiveWeather(now),
		hasWritten:  c.hasWritten,
		lastWritten: c.lastWritten,
	}
	c.gateMu.Unlock()
}

func (c *controller) snapshot() gateSnapshot {
	c.gateMu.Lock()
	st := c.gateState
	c.gateMu.Unlock()
	return st
}

func (c *controller) saveStateIfNeeded(now time.Time, force bool) {
	if c.statePath == "" {
		return
	}
	dirty := c.pet.ConsumeDirty()
	if !force && !dirty && now.Sub(c.lastStateSaveAt) < 5*time.Minute {
		return
	}
	if err := savePetState(c.statePath, c.pet.ExportState(now)); err != nil {
		c.logger.Printf("tamagotchi_state_save_err err=%v", err)
		return
	}
	c.lastStateSaveAt = now
}

// inspectExternalFrame is called from the fb4 ptrace gate RIGHT BEFORE Yandex's
// FBIOPAN_DISPLAY ioctl executes in the kernel. While Tamagotchi is active, it
// blocks all fb4 updates from com.yandex.io.sdk (native 1Hz clock, Alice eyes,
// dialog animations) so the front LED matrix stays exclusively on Tamagotchi.
// The top RGB ring is driven over I2C separately and still lights up purple
// natively whenever Alice is summoned.
func (c *controller) inspectExternalFrame(_ Frame, _ time.Time) (block bool, restore Frame, hasRestore bool) {
	c.gateMu.Lock()
	st := c.gateState
	c.gateMu.Unlock()

	if !st.active {
		return false, Frame{}, false
	}
	return true, st.lastWritten, st.hasWritten
}

func (c *controller) handleAirplayMusic(ev AirplayMusicEvent, now time.Time) {
	c.music.SetAirplay(ev.Playing, now)
	c.pet.SetMusicPlaying(c.music.Active(now))
	c.syncGateState(now)
}

func (c *controller) handleWeather(ev WeatherEvent, now time.Time) {
	c.pet.SetLiveWeather(ev.Kind)
	c.syncGateState(now)
}

func (c *controller) handleVoice(ev VoiceEvent, now time.Time) {
	switch ev.Kind {
	case VoiceAliceListening:
		if c.pet.Active() {
			c.pet.SetListening(true, now)
			c.syncGateState(now)
		}
	case VoiceAliceIdle:
		c.pet.SetListening(false, now)
		c.syncGateState(now)
	case VoiceNativeAudioDirective:
		if now.Before(c.suppressMusicUntil) && now.Sub(c.lastDirectivePauseAt) >= 500*time.Millisecond {
			c.lastDirectivePauseAt = now
			c.logger.Print("tamagotchi_suppress_music trigger=directive")
			if c.pauseNative != nil {
				c.pauseNative()
			}
		}
	case VoiceNativeAudioPlaying:
		if now.Before(c.suppressMusicUntil) {
			if now.Sub(c.lastPlayingPauseAt) >= 500*time.Millisecond {
				c.lastPlayingPauseAt = now
				c.logger.Print("tamagotchi_suppress_music trigger=playing")
				if c.pauseNative != nil {
					c.pauseNative()
				}
			}
			return
		}
		c.music.SetNative(true, now)
		c.pet.SetMusicPlaying(c.music.Active(now))
		c.syncGateState(now)
	case VoiceNativeAudioStopped:
		c.music.SetNative(false, now)
		c.pet.SetMusicPlaying(c.music.Active(now))
		c.syncGateState(now)
	case VoicePetCommand:
		c.logger.Printf("tamagotchi_voice_command action=%s", ev.Action)
		// Immediately cancel Alice's active dialog BEFORE Megamind replies, so
		// she never says "Включаю Лил Кид — Тамагочи" or plays the song.
		if c.cancelDialog != nil && now.Sub(c.lastCancelAt) >= 1500*time.Millisecond {
			c.lastCancelAt = now
			c.cancelDialog()
		}
		// Also keep music suppression armed as a fallback safety net.
		c.suppressMusicUntil = now.Add(8 * time.Second)
		c.applyAction(ev.Action, ev.Food, now)
	}
}

func (c *controller) applyAction(act PetAction, food FoodKind, now time.Time) {
	c.logger.Printf("tamagotchi_action action=%s", act)
	c.pet.HandleFood(act, food, now)
	active := c.pet.Active()
	c.activeFlag.Store(active)
	if act != ActionHide {
		c.hasWritten = false
	}
	c.syncGateState(now)
	c.saveStateIfNeeded(now, false)
	if c.setGateEnabled != nil {
		c.setGateEnabled(active)
	}
}

func (c *controller) tick(now time.Time) {
	c.pet.SetMusicPlaying(c.music.Active(now))
	if !c.pet.Active() {
		return
	}

	wasBye := c.pet.Mode() == ModeBye
	frame := c.pet.Step(now)
	active := c.pet.Active()
	c.activeFlag.Store(active)

	if wasBye && !active {
		_ = c.screen.WriteFrame(Frame{})
		c.hasWritten = false
		c.syncGateState(now)
		c.saveStateIfNeeded(now, true)
		if c.setGateEnabled != nil {
			c.setGateEnabled(false)
		}
		return
	}

	if err := c.screen.WriteFrame(frame); err != nil {
		c.logger.Printf("tamagotchi_draw_err err=%v", err)
		return
	}
	c.lastWritten = frame
	c.hasWritten = true
	c.syncGateState(now)
	c.saveStateIfNeeded(now, false)
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime)
	fbDevice := flag.String("fb", "/dev/graphics/fb4", "LED matrix framebuffer device")
	inputDev := flag.String("input", defaultInputDev, "Alice hardware button input device for instant dialog cancel")
	logcatBin := flag.String("logcat", defaultLogcatBin, "Android logcat binary path")
	mediaBin := flag.String("media", defaultMediaBin, "Android media binary path")
	airplayLog := flag.String("airplay-log", defaultAirplayLogPath, "station-airplay log path for AirPlay music dance detection")
	geosyncPath := flag.String("geosync", defaultGeosyncPath, "Yandex geosync.state path for city-level weather")
	statePath := flag.String("state", defaultPetStatePath, "Persistent pet care/evolution JSON path")
	latFlag := flag.Float64("lat", math.NaN(), "Optional latitude override for weather")
	lonFlag := flag.Float64("lon", math.NaN(), "Optional longitude override for weather")
	httpAddr := flag.String("http", "127.0.0.1:7055", "Localhost HTTP control address (empty disables)")
	startVisible := flag.Bool("start-visible", false, "Start with Tamagotchi already hatching on screen")
	testPtrace := flag.Bool("test-ptrace", false, "Run arm64 PTRACE_SEIZE + syscall cancel self-test and exit")
	ptraceChild := flag.Bool("ptrace-child", false, "Internal helper mode for -test-ptrace")
	flag.Parse()

	if *ptraceChild {
		runPtraceSelfTestChild()
		return
	}
	if *testPtrace {
		if err := runPtraceSelfTest(log.Default()); err != nil {
			log.Fatalf("ptrace_selftest_failed err=%v", err)
		}
		log.Print("ptrace_selftest_ok")
		return
	}

	screen, err := openScreen(*fbDevice)
	if err != nil {
		log.Fatalf("tamagotchi_init_failed err=%v", err)
	}
	defer screen.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cancelDialogCh := make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-cancelDialogCh:
				if err := cancelAliceDialog(*inputDev); err != nil {
					log.Printf("tamagotchi_cancel_dialog_failed err=%v", err)
				} else {
					log.Print("tamagotchi_dialog_canceled")
				}
			}
		}
	}()

	nativePauseCh := make(chan struct{}, 2)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-nativePauseCh:
				if err := pauseNativeMedia(ctx, *mediaBin); err != nil {
					if ctx.Err() == nil {
						log.Printf("tamagotchi_native_pause_failed err=%v", err)
					}
				} else {
					log.Print("tamagotchi_native_music_paused")
				}
			}
		}
	}()

	triggerCancelDialog := func() {
		select {
		case cancelDialogCh <- struct{}{}:
		default:
		}
	}
	triggerPauseNative := func() {
		select {
		case nativePauseCh <- struct{}{}:
		default:
		}
	}

	var gate fbGate
	now := time.Now()
	pet := NewPet(now.UnixNano(), now)
	if saved, ok := loadPetState(*statePath, now); ok {
		pet.RestoreState(saved, now)
		log.Printf("tamagotchi_state_loaded stage=%s xp=%d", pet.Stage(), pet.CareXP())
	}
	ctrl := newController(screen, pet, log.Default(), *statePath, triggerCancelDialog, triggerPauseNative, func(enabled bool) {
		if gate != nil {
			gate.SetEnabled(enabled)
		}
	})
	ctrl.syncGateState(now)
	gate = startFBGate(*fbDevice, screen, log.Default(), ctrl.inspectExternalFrame, nil)
	defer gate.Close()

	if *startVisible {
		ctrl.applyAction(ActionShow, FoodRandom, time.Now())
	}

	voiceCh := make(chan VoiceEvent, 32)
	airplayCh := make(chan AirplayMusicEvent, 4)
	weatherCh := make(chan WeatherEvent, 4)
	manualCh := make(chan manualCmd, 8)

	go runLogcatWatcher(ctx, *logcatBin, log.Default(), ctrl.activeFlag.Load, voiceCh)
	go runAirplayLogWatcher(ctx, *airplayLog, airplayCh)
	go runWeatherWatcher(ctx, *geosyncPath, *latFlag, *lonFlag, log.Default(), weatherCh)

	if *httpAddr != "" {
		mux := http.NewServeMux()
		mux.HandleFunc("/cmd", func(w http.ResponseWriter, r *http.Request) {
			raw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("a")))
			cmd := manualCmd{food: FoodRandom}
			setW := func(wk WeatherKind) {
				cmd.setWeather = true
				v := wk
				cmd.weatherOverride = &v
			}
			switch raw {
			case "show", "hatch", "wake":
				cmd.action = ActionShow
			case "feed", "eat":
				cmd.action = ActionFeed
			case "feed_apple":
				cmd.action = ActionFeed
				cmd.food = FoodApple
			case "feed_fish":
				cmd.action = ActionFeed
				cmd.food = FoodFish
			case "feed_cake":
				cmd.action = ActionFeed
				cmd.food = FoodCake
			case "feed_candy":
				cmd.action = ActionFeed
				cmd.food = FoodCandy
			case "pet", "happy":
				cmd.action = ActionPet
			case "play", "ball":
				cmd.action = ActionPlay
			case "bath", "shower":
				cmd.action = ActionBath
			case "dance", "music":
				cmd.action = ActionDance
			case "coffee":
				cmd.action = ActionCoffee
			case "flip", "trick":
				cmd.action = ActionFlip
			case "scare", "boo":
				cmd.action = ActionScare
			case "tickle":
				cmd.action = ActionTickle
			case "gift", "present":
				cmd.action = ActionGift
			case "fireworks", "salute":
				cmd.action = ActionFireworks
			case "friend", "buddy":
				cmd.action = ActionFriend
			case "status_view", "stats":
				cmd.action = ActionStatus
			case "knock":
				cmd.action = ActionKnock
			case "sleep":
				cmd.action = ActionSleep
			case "hide", "bye", "clock":
				cmd.action = ActionHide
			case "festive_on", "snow_on":
				cmd.action = ActionFestiveOn
			case "festive_off", "snow_off":
				cmd.action = ActionFestiveOff
			case "festive_auto":
				cmd.action = ActionFestiveAuto
			case "weather_sun":
				setW(WeatherSun)
			case "weather_night":
				setW(WeatherNight)
			case "weather_cloudy":
				setW(WeatherCloudy)
			case "weather_rain":
				setW(WeatherRain)
			case "weather_snow":
				setW(WeatherSnow)
			case "weather_storm":
				setW(WeatherStorm)
			case "weather_auto":
				cmd.setWeather = true
				cmd.weatherOverride = nil
			default:
				http.Error(w, "unknown action", http.StatusBadRequest)
				return
			}
			select {
			case manualCh <- cmd:
				fmt.Fprintf(w, "ok action=%s\n", raw)
			default:
				http.Error(w, "busy", http.StatusServiceUnavailable)
			}
		})
		mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
			attached, blocked, allowed := gate.Stats()
			st := ctrl.snapshot()
			fmt.Fprintf(w, "active=%t mode=%d stage=%s xp=%d hunger=%d clean=%d mood=%d listening=%t music=%t weather=%s festive=%t gate_attached=%t gate_blocked=%d gate_allowed=%d\n",
				st.active, st.mode, st.stage, st.xp, st.hunger, st.clean, st.mood, st.listening, st.music, st.weather, st.festive, attached, blocked, allowed)
		})
		srv := &http.Server{Addr: *httpAddr, Handler: mux}
		go func() {
			<-ctx.Done()
			shutCtx, shutCancel := context.WithTimeout(context.Background(), time.Second)
			defer shutCancel()
			_ = srv.Shutdown(shutCtx)
		}()
		go func() {
			log.Printf("tamagotchi_http_listening addr=%s", *httpAddr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("tamagotchi_http_err err=%v", err)
			}
		}()
	}

	log.Printf("tamagotchi_ready fb=%s", *fbDevice)
	animTicker := time.NewTicker(frameInterval)
	defer animTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			ctrl.saveStateIfNeeded(time.Now(), true)
			gate.Close()
			if ctrl.pet.Active() {
				_ = screen.WriteFrame(Frame{})
			}
			return
		case ev := <-voiceCh:
			ctrl.handleVoice(ev, time.Now())
		case ev := <-airplayCh:
			ctrl.handleAirplayMusic(ev, time.Now())
		case ev := <-weatherCh:
			ctrl.handleWeather(ev, time.Now())
		case cmd := <-manualCh:
			now := time.Now()
			if cmd.setWeather {
				ctrl.pet.SetWeatherOverride(cmd.weatherOverride)
				ctrl.syncGateState(now)
			} else {
				ctrl.applyAction(cmd.action, cmd.food, now)
			}
		case now := <-animTicker.C:
			ctrl.tick(now)
		}
	}
}
