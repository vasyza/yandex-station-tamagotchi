package voice

import (
	"bufio"
	"context"
	"log"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const (
	DefaultLogcatBin = "/system/bin/logcat"
	DefaultMediaBin  = "/system/bin/media"
)

func PauseNativeMedia(ctx context.Context, mediaBin string) error {
	if mediaBin == "" {
		mediaBin = DefaultMediaBin
	}
	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return exec.CommandContext(callCtx, mediaBin, "dispatch", "pause").Run()
}

func RunLogcatWatcher(ctx context.Context, bin string, logger *log.Logger, isActive func() bool, out chan<- Event) {
	if bin == "" {
		bin = DefaultLogcatBin
	}
	if _, err := os.Stat(bin); err != nil {
		logger.Printf("tamagotchi_logcat_disabled reason=missing_binary")
		return
	}
	for ctx.Err() == nil {
		err := streamLogcat(ctx, bin, logger, isActive, out)
		if ctx.Err() != nil {
			return
		}
		logger.Printf("tamagotchi_logcat_restart err=%v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func streamLogcat(ctx context.Context, bin string, logger *log.Logger, isActive func() bool, out chan<- Event) error {
	cmd := exec.CommandContext(ctx, bin, "-T", "1", "-v", "raw", "-s", "quark-native:I")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	logger.Print("tamagotchi_logcat_connected")
	startedAt := time.Now()
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 16*1024), 256*1024)
	for scanner.Scan() {
		if time.Since(startedAt) < 300*time.Millisecond {
			continue
		}
		if ctx.Err() != nil {
			continue
		}
		ev := ParseLogcatLine(scanner.Text(), isActive())
		if ev.Kind == EventNone {
			continue
		}
		select {
		case out <- ev:
		default:
		}
	}
	scanErr := scanner.Err()
	waitErr := cmd.Wait()
	if scanErr != nil {
		return scanErr
	}
	return waitErr
}
