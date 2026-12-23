package main

import (
	"context"
	"flag"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/vasyza/yandex-station-tamagotchi/internal/app"
	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
	"github.com/vasyza/yandex-station-tamagotchi/internal/fbgate"
	"github.com/vasyza/yandex-station-tamagotchi/internal/input"
	"github.com/vasyza/yandex-station-tamagotchi/internal/music"
	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
	"github.com/vasyza/yandex-station-tamagotchi/internal/voice"
	"github.com/vasyza/yandex-station-tamagotchi/internal/weather"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime)

	fbDevice := flag.String("fb", display.DefaultFBDevice, "LED matrix framebuffer device")
	inputDev := flag.String("input", input.DefaultDevice, "Alice hardware button input device for instant dialog cancel")
	logcatBin := flag.String("logcat", voice.DefaultLogcatBin, "Android logcat binary path")
	mediaBin := flag.String("media", voice.DefaultMediaBin, "Android media binary path")
	airplayLog := flag.String("airplay-log", music.DefaultAirplayLogPath, "station-airplay log path for AirPlay music dance detection")
	geosyncPath := flag.String("geosync", weather.DefaultGeosyncPath, "Yandex geosync.state path for city-level weather")
	statePath := flag.String("state", pet.DefaultStatePath, "Persistent pet care/evolution JSON path")
	latFlag := flag.Float64("lat", math.NaN(), "Optional latitude override for weather")
	lonFlag := flag.Float64("lon", math.NaN(), "Optional longitude override for weather")
	httpAddr := flag.String("http", "127.0.0.1:7055", "Localhost HTTP control address (empty disables)")
	startVisible := flag.Bool("start-visible", false, "Start with Tamagotchi already hatching on screen")
	testPtrace := flag.Bool("test-ptrace", false, "Run arm64 PTRACE_SEIZE + syscall cancel self-test and exit")
	ptraceChild := flag.Bool("ptrace-child", false, "Internal helper mode for -test-ptrace")
	flag.Parse()

	if *ptraceChild {
		fbgate.RunSelfTestChild()
		return
	}
	if *testPtrace {
		if err := fbgate.RunSelfTest(log.Default()); err != nil {
			log.Fatalf("ptrace_selftest_failed err=%v", err)
		}
		log.Print("ptrace_selftest_ok")
		return
	}

	screen, err := display.Open(*fbDevice)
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
				if err := input.CancelAliceDialog(*inputDev); err != nil {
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
				if err := voice.PauseNativeMedia(ctx, *mediaBin); err != nil {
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

	var gate fbgate.Gate
	now := time.Now()
	p := pet.New(now.UnixNano(), now)
	if saved, ok := pet.LoadState(*statePath, now); ok {
		p.RestoreState(saved, now)
		log.Printf("tamagotchi_state_loaded stage=%s xp=%d", p.Stage(), p.CareXP())
	}

	ctrl := app.NewController(screen, p, log.Default(), *statePath, triggerCancelDialog, triggerPauseNative, func(enabled bool) {
		if gate != nil {
			gate.SetEnabled(enabled)
		}
	})
	ctrl.SyncState(now)

	gate = fbgate.Start(*fbDevice, screen, log.Default(), ctrl.InspectExternalFrame, nil)
	defer gate.Close()

	if *startVisible {
		ctrl.ApplyAction(pet.ActionShow, pet.FoodRandom, time.Now())
	}

	voiceCh := make(chan voice.Event, 32)
	airplayCh := make(chan music.AirplayEvent, 4)
	weatherCh := make(chan weather.Event, 4)
	manualCh := make(chan app.ManualCommand, 8)

	go voice.RunLogcatWatcher(ctx, *logcatBin, log.Default(), ctrl.Active, voiceCh)
	go music.RunAirplayWatcher(ctx, *airplayLog, airplayCh)
	go weather.RunWatcher(ctx, *geosyncPath, *latFlag, *lonFlag, log.Default(), weatherCh)

	if *httpAddr != "" {
		srv := &http.Server{
			Addr:    *httpAddr,
			Handler: app.NewHTTPHandler(ctrl, gate, manualCh),
		}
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
	animTicker := time.NewTicker(pet.FrameInterval)
	defer animTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			ctrl.SaveStateIfNeeded(time.Now(), true)
			gate.Close()
			if ctrl.Active() {
				_ = screen.WriteFrame(display.Frame{})
			}
			return
		case ev := <-voiceCh:
			ctrl.HandleVoice(ev, time.Now())
		case ev := <-airplayCh:
			ctrl.HandleAirplayMusic(ev, time.Now())
		case ev := <-weatherCh:
			ctrl.HandleWeather(ev, time.Now())
		case cmd := <-manualCh:
			ctrl.HandleManual(cmd, time.Now())
		case tickNow := <-animTicker.C:
			ctrl.Tick(tickNow)
		}
	}
}
