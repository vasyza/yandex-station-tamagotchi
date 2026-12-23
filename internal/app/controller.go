package app

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
	"github.com/vasyza/yandex-station-tamagotchi/internal/music"
	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
	"github.com/vasyza/yandex-station-tamagotchi/internal/voice"
	"github.com/vasyza/yandex-station-tamagotchi/internal/weather"
)

type StatusSnapshot struct {
	Active      bool
	Mode        pet.Mode
	Stage       pet.Stage
	XP          int
	Hunger      int
	Clean       int
	Mood        int
	Listening   bool
	Music       bool
	Festive     bool
	Weather     weather.Kind
	HasWritten  bool
	LastWritten display.Frame
}

type ManualCommand struct {
	Action          pet.Action
	Food            pet.FoodKind
	SetWeather      bool
	WeatherOverride *weather.Kind
}

type Controller struct {
	screen               display.Screen
	pet                  *pet.Pet
	logger               *log.Logger
	statePath            string
	cancelDialog         func()
	pauseNative          func()
	setGateEnabled       func(bool)
	activeFlag           atomic.Bool
	music                music.Tracker
	suppressMusicUntil   time.Time
	lastCancelAt         time.Time
	lastDirectivePauseAt time.Time
	lastPlayingPauseAt   time.Time
	lastStateSaveAt      time.Time
	hasWritten           bool
	lastWritten          display.Frame

	mu    sync.Mutex
	state StatusSnapshot
}

func NewController(
	screen display.Screen,
	p *pet.Pet,
	logger *log.Logger,
	statePath string,
	cancelDialog, pauseNative func(),
	setGateEnabled func(bool),
) *Controller {
	return &Controller{
		screen:         screen,
		pet:            p,
		logger:         logger,
		statePath:      statePath,
		cancelDialog:   cancelDialog,
		pauseNative:    pauseNative,
		setGateEnabled: setGateEnabled,
	}
}

func (c *Controller) Active() bool {
	return c.activeFlag.Load()
}

func (c *Controller) SyncState(now time.Time) {
	h, cl, m := c.pet.Stats()
	c.mu.Lock()
	c.state = StatusSnapshot{
		Active:      c.pet.Active(),
		Mode:        c.pet.Mode(),
		Stage:       c.pet.Stage(),
		XP:          c.pet.CareXP(),
		Hunger:      h,
		Clean:       cl,
		Mood:        m,
		Listening:   c.pet.Listening(),
		Music:       c.music.Active(now),
		Festive:     c.pet.IsFestive(now),
		Weather:     c.pet.EffectiveWeather(now),
		HasWritten:  c.hasWritten,
		LastWritten: c.lastWritten,
	}
	c.mu.Unlock()
}

func (c *Controller) Snapshot() StatusSnapshot {
	c.mu.Lock()
	st := c.state
	c.mu.Unlock()
	return st
}

func (c *Controller) SaveStateIfNeeded(now time.Time, force bool) {
	if c.statePath == "" {
		return
	}
	dirty := c.pet.ConsumeDirty()
	if !force && !dirty && now.Sub(c.lastStateSaveAt) < 5*time.Minute {
		return
	}
	if err := pet.SaveStateFile(c.statePath, c.pet.ExportState(now)); err != nil {
		c.logger.Printf("tamagotchi_state_save_err err=%v", err)
		return
	}
	c.lastStateSaveAt = now
}

// InspectExternalFrame is called from the fb4 ptrace gate right before Yandex's
// FBIOPAN_DISPLAY ioctl executes in the kernel.
func (c *Controller) InspectExternalFrame(_ display.Frame, _ time.Time) (block bool, restore display.Frame, hasRestore bool) {
	st := c.Snapshot()
	if !st.Active {
		return false, display.Frame{}, false
	}
	return true, st.LastWritten, st.HasWritten
}

func (c *Controller) HandleAirplayMusic(ev music.AirplayEvent, now time.Time) {
	c.music.SetAirplay(ev.Playing, now)
	c.pet.SetMusicPlaying(c.music.Active(now))
	c.SyncState(now)
}

func (c *Controller) HandleWeather(ev weather.Event, now time.Time) {
	c.pet.SetLiveWeather(ev.Kind)
	c.SyncState(now)
}

func (c *Controller) HandleManual(cmd ManualCommand, now time.Time) {
	if cmd.SetWeather {
		c.pet.SetWeatherOverride(cmd.WeatherOverride)
		c.SyncState(now)
		return
	}
	c.ApplyAction(cmd.Action, cmd.Food, now)
}

func (c *Controller) HandleVoice(ev voice.Event, now time.Time) {
	switch ev.Kind {
	case voice.EventAliceListening:
		if c.pet.Active() {
			c.pet.SetListening(true, now)
			c.SyncState(now)
		}
	case voice.EventAliceIdle:
		c.pet.SetListening(false, now)
		c.SyncState(now)
	case voice.EventNativeAudioDirective:
		if now.Before(c.suppressMusicUntil) && now.Sub(c.lastDirectivePauseAt) >= 500*time.Millisecond {
			c.lastDirectivePauseAt = now
			c.logger.Print("tamagotchi_suppress_music trigger=directive")
			if c.pauseNative != nil {
				c.pauseNative()
			}
		}
	case voice.EventNativeAudioPlaying:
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
		c.SyncState(now)
	case voice.EventNativeAudioStopped:
		c.music.SetNative(false, now)
		c.pet.SetMusicPlaying(c.music.Active(now))
		c.SyncState(now)
	case voice.EventPetCommand:
		c.logger.Printf("tamagotchi_voice_command action=%s", ev.Action)
		if c.cancelDialog != nil && now.Sub(c.lastCancelAt) >= 1500*time.Millisecond {
			c.lastCancelAt = now
			c.cancelDialog()
		}
		c.suppressMusicUntil = now.Add(8 * time.Second)
		c.ApplyAction(ev.Action, ev.Food, now)
	}
}

func (c *Controller) ApplyAction(act pet.Action, food pet.FoodKind, now time.Time) {
	c.logger.Printf("tamagotchi_action action=%s", act)
	c.pet.HandleFood(act, food, now)
	active := c.pet.Active()
	c.activeFlag.Store(active)
	if act != pet.ActionHide {
		c.hasWritten = false
	}
	c.SyncState(now)
	c.SaveStateIfNeeded(now, false)
	if c.setGateEnabled != nil {
		c.setGateEnabled(active)
	}
}

func (c *Controller) Tick(now time.Time) {
	c.pet.SetMusicPlaying(c.music.Active(now))
	if !c.pet.Active() {
		return
	}

	wasBye := c.pet.Mode() == pet.ModeBye
	frame := c.pet.Step(now)
	active := c.pet.Active()
	c.activeFlag.Store(active)

	if wasBye && !active {
		_ = c.screen.WriteFrame(display.Frame{})
		c.hasWritten = false
		c.SyncState(now)
		c.SaveStateIfNeeded(now, true)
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
	c.SyncState(now)
	c.SaveStateIfNeeded(now, false)
}
