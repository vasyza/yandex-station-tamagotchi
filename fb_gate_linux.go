//go:build linux && arm64

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	ptraceReqGetRegSet  = 0x4204
	ptraceReqSetRegSet  = 0x4205
	ptraceReqSeize      = 0x4206
	ptraceReqInterrupt  = 0x4207
	ptraceOTraceSysGood = 0x00000001
	ptraceEventStop     = 128

	ntPrStatus      = 1
	ntArmSystemCall = 0x404

	sysIoctlArm64  = 29
	sysFutexArm64  = 98
	sysGetpidArm64 = 172

	yandexSDKProcessName = "com.yandex.io.sdk"
	tracefsRoot          = "/sys/kernel/debug/tracing"
)

// arm64PtRegs matches Linux uapi struct user_pt_regs on arm64 (272 bytes).
type arm64PtRegs struct {
	Regs   [31]uint64
	Sp     uint64
	Pc     uint64
	Pstate uint64
}

type ptraceIovec struct {
	Base uintptr
	Len  uint64
}

type fbGate interface {
	SetEnabled(bool)
	Stats() (attached bool, blocked, allowed uint64)
	Close()
}

type yandexFBTarget struct {
	pid   int
	tid   int
	fb4FD int
}

type linuxFBGate struct {
	fbDevice   string
	screen     *fbScreen
	logger     *log.Logger
	onInspect  func(cur Frame, now time.Time) (block bool, restore Frame, hasRestore bool)
	onExternal func(cur Frame, now time.Time)

	wantEnabled  atomic.Bool
	stopping     atomic.Bool
	attached     atomic.Bool
	blockedCount atomic.Uint64
	allowedCount atomic.Uint64

	wakeCh chan struct{}
	stopCh chan struct{}
	doneCh chan struct{}

	// Coordinates fb4 mmap writes so our animTicker never collides mid-frame
	// with Yandex's fb4 writer thread while it is awake in userspace.
	kernelMu sync.Mutex
	inKernel bool
	kernelCh chan struct{}
}

func startFBGate(
	fbDevice string,
	screen Screen,
	logger *log.Logger,
	onInspect func(cur Frame, now time.Time) (block bool, restore Frame, hasRestore bool),
	onExternal func(cur Frame, now time.Time),
) fbGate {
	fbScr, ok := screen.(*fbScreen)
	if !ok || fbScr == nil {
		return noopFBGate{}
	}
	g := &linuxFBGate{
		fbDevice:   fbDevice,
		screen:     fbScr,
		logger:     logger,
		onInspect:  onInspect,
		onExternal: onExternal,
		wakeCh:     make(chan struct{}, 1),
		stopCh:     make(chan struct{}),
		doneCh:     make(chan struct{}),
		inKernel:   true,
	}
	fbScr.setBeforeWrite(func() {
		g.waitYandexInKernel(5 * time.Millisecond)
	})
	go g.run()
	return g
}

type noopFBGate struct{}

func (noopFBGate) SetEnabled(bool)               {}
func (noopFBGate) Stats() (bool, uint64, uint64) { return false, 0, 0 }
func (noopFBGate) Close()                        {}

func (g *linuxFBGate) SetEnabled(enabled bool) {
	prev := g.wantEnabled.Swap(enabled)
	if prev != enabled {
		g.signalWake()
	}
}

func (g *linuxFBGate) Stats() (attached bool, blocked, allowed uint64) {
	return g.attached.Load(), g.blockedCount.Load(), g.allowedCount.Load()
}

func (g *linuxFBGate) Close() {
	if g.stopping.Swap(true) {
		return
	}
	g.wantEnabled.Store(false)
	close(g.stopCh)
	select {
	case <-g.doneCh:
	case <-time.After(1500 * time.Millisecond):
	}
	g.screen.setBeforeWrite(nil)
}

func (g *linuxFBGate) signalWake() {
	select {
	case g.wakeCh <- struct{}{}:
	default:
	}
}

func (g *linuxFBGate) setYandexInKernel(v bool) {
	g.kernelMu.Lock()
	g.inKernel = v
	if v && g.kernelCh != nil {
		close(g.kernelCh)
		g.kernelCh = nil
	}
	g.kernelMu.Unlock()
}

func (g *linuxFBGate) waitYandexInKernel(timeout time.Duration) {
	if !g.attached.Load() {
		return
	}
	g.kernelMu.Lock()
	if g.inKernel {
		g.kernelMu.Unlock()
		return
	}
	ch := g.kernelCh
	if ch == nil {
		ch = make(chan struct{})
		g.kernelCh = ch
	}
	g.kernelMu.Unlock()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
	}
}

func (g *linuxFBGate) run() {
	// Linux ptrace ownership is per OS thread, so keep all seize/wait/detach
	// syscalls pinned to this single OS thread for the lifetime of the gate.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(g.doneCh)

	var target yandexFBTarget
	var hasTarget bool

	// Warm-discover Yandex's fb4 writer thread at startup without attaching yet,
	// so activating Tamagotchi attaches in <1ms with zero initial flash.
	if t, err := discoverYandexFBTarget(g.fbDevice, g.stopCh); err == nil {
		target = t
		hasTarget = true
		g.logger.Printf("tamagotchi_gate_discovered pid=%d tid=%d fd=%d", t.pid, t.tid, t.fb4FD)
	} else if !g.stopping.Load() {
		g.logger.Printf("tamagotchi_gate_warmup_skip err=%v", err)
	}

	for !g.stopping.Load() {
		if !g.wantEnabled.Load() {
			select {
			case <-g.stopCh:
				return
			case <-g.wakeCh:
			}
			continue
		}

		if !hasTarget || !targetAlive(target) {
			t, err := discoverYandexFBTarget(g.fbDevice, g.stopCh)
			if err != nil {
				if g.stopping.Load() {
					return
				}
				g.logger.Printf("tamagotchi_gate_discover_err err=%v", err)
				if !g.sleepInterruptible(3 * time.Second) {
					return
				}
				continue
			}
			target = t
			hasTarget = true
			g.logger.Printf("tamagotchi_gate_discovered pid=%d tid=%d fd=%d", t.pid, t.tid, t.fb4FD)
		}

		invalidate, err := g.traceSession(target)
		if err != nil && !g.stopping.Load() {
			g.logger.Printf("tamagotchi_gate_session_err tid=%d err=%v", target.tid, err)
		}
		if invalidate {
			hasTarget = false
			if g.wantEnabled.Load() && !g.sleepInterruptible(1*time.Second) {
				return
			}
		}
	}
}

func (g *linuxFBGate) sleepInterruptible(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-g.stopCh:
		return false
	case <-g.wakeCh:
		return !g.stopping.Load()
	case <-timer.C:
		return !g.stopping.Load()
	}
}

func (g *linuxFBGate) traceSession(target yandexFBTarget) (invalidate bool, err error) {
	if err := ptraceSeize(target.tid, ptraceOTraceSysGood); err != nil {
		return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SEIZE: %w", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGCHLD)
	defer signal.Stop(sigCh)

	g.setYandexInKernel(true)
	g.attached.Store(true)
	defer func() {
		g.attached.Store(false)
		g.setYandexInKernel(true)
	}()

	// Interrupt immediately so we enter PTRACE_SYSCALL mode cleanly even if
	// Yandex's fb4 writer thread is sleeping in futex.
	if err := ptraceInterrupt(target.tid); err != nil {
		_ = ptraceDetach(target.tid, 0)
		return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_INTERRUPT(attach): %w", err)
	}
	g.logger.Printf("tamagotchi_gate_attached tid=%d fd=%d", target.tid, target.fb4FD)
	defer g.logger.Printf("tamagotchi_gate_detached tid=%d", target.tid)

	skipExit := false
	interruptPending := true
	loggedCancelErr := false

	fallback := time.NewTimer(100 * time.Millisecond)
	defer fallback.Stop()

	for {
		wpid, ws, werr := wait4NoHang(target.tid)
		if werr != nil {
			if errors.Is(werr, syscall.EINTR) {
				continue
			}
			return true, fmt.Errorf("wait4: %w", werr)
		}
		if wpid == 0 {
			detachNow := !g.wantEnabled.Load() || g.stopping.Load()
			if detachNow && !skipExit && !interruptPending {
				if err := ptraceInterrupt(target.tid); err != nil {
					if errors.Is(err, syscall.ESRCH) {
						return true, nil
					}
					return false, fmt.Errorf("PTRACE_INTERRUPT(detach): %w", err)
				}
				interruptPending = true
				continue
			}

			if !fallback.Stop() {
				select {
				case <-fallback.C:
				default:
				}
			}
			fallback.Reset(100 * time.Millisecond)

			select {
			case <-sigCh:
			case <-g.wakeCh:
			case <-g.stopCh:
			case <-fallback.C:
			}
			continue
		}

		if ws.Exited() || ws.Signaled() {
			return true, nil
		}
		if !ws.Stopped() {
			continue
		}

		sig := ws.StopSignal()
		event := uint32(ws) >> 16
		detachNow := !g.wantEnabled.Load() || g.stopping.Load()

		if event == ptraceEventStop {
			interruptPending = false
			if detachNow && !skipExit {
				_ = ptraceDetach(target.tid, 0)
				return false, nil
			}
			if err := ptraceSyscall(target.tid, 0); err != nil {
				return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SYSCALL(event_stop): %w", err)
			}
			continue
		}

		if sig == syscall.SIGTRAP|0x80 {
			regs, rerr := ptraceGetRegs(target.tid)
			if rerr != nil {
				_ = ptraceDetach(target.tid, 0)
				return errors.Is(rerr, syscall.ESRCH), fmt.Errorf("PTRACE_GETREGSET: %w", rerr)
			}

			if skipExit {
				skipExit = false
				if (regs.Regs[8] == sysIoctlArm64 || regs.Regs[8] == sysGetpidArm64) && int(regs.Regs[0]) != target.fb4FD {
					regs.Regs[0] = 0
					_ = ptraceSetRegs(target.tid, &regs)
					if detachNow {
						_ = ptraceDetach(target.tid, 0)
						return false, nil
					}
					if err := ptraceSyscall(target.tid, 0); err != nil {
						return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SYSCALL(skip_exit): %w", err)
					}
					continue
				}
			}

			if detachNow {
				_ = ptraceDetach(target.tid, 0)
				return false, nil
			}

			if regs.Regs[8] == sysIoctlArm64 && int(regs.Regs[0]) == target.fb4FD && uint32(regs.Regs[1]) == fbioPanDisplay {
				now := time.Now()
				g.screen.lock()
				cur := g.screen.readFrameLocked()
				block, restore, hasRestore := false, Frame{}, false
				if g.onInspect != nil {
					block, restore, hasRestore = g.onInspect(cur, now)
				}
				if block {
					// Redirect ioctl to harmless SYS_getpid (172) rather than -1,
					// because Android 9's app seccomp filter sends SIGSYS for syscall -1.
					// On syscall-exit we overwrite x0 with 0 (ioctl success).
					if err1 := ptraceSetSyscallNo(target.tid, sysGetpidArm64); err1 == nil {
						if hasRestore {
							g.screen.writeBufferLocked(restore)
						}
						skipExit = true
						g.blockedCount.Add(1)
					} else if !loggedCancelErr {
						loggedCancelErr = true
						g.logger.Printf("tamagotchi_gate_cancel_err syscall_err=%v", err1)
					}
					g.screen.unlock()
					g.setYandexInKernel(true)
				} else {
					g.screen.unlock()
					g.setYandexInKernel(true)
					g.allowedCount.Add(1)
					if g.onExternal != nil {
						g.onExternal(cur, now)
					}
				}
			} else if regs.Regs[8] == sysFutexArm64 {
				if regs.Regs[0] >= 0x10000 {
					// futex syscall-enter: Yandex's fb4 writer is entering kernel sleep.
					g.setYandexInKernel(true)
				} else {
					// futex syscall-exit: wait for any in-flight WriteFrame before
					// allowing Yandex to return to userspace and write fb4 mmap.
					g.screen.lock()
					g.screen.unlock()
					g.setYandexInKernel(false)
				}
			}

			if err := ptraceSyscall(target.tid, 0); err != nil {
				return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SYSCALL(syscall): %w", err)
			}
			continue
		}

		// Any other ptrace event (should not happen with only PTRACE_O_TRACESYSGOOD).
		if sig == syscall.SIGTRAP && event != 0 {
			if detachNow && !skipExit {
				_ = ptraceDetach(target.tid, 0)
				return false, nil
			}
			if err := ptraceSyscall(target.tid, 0); err != nil {
				return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SYSCALL(event): %w", err)
			}
			continue
		}

		// Forward real signals transparently.
		if detachNow && !skipExit {
			_ = ptraceDetach(target.tid, sig)
			return false, nil
		}
		if err := ptraceSyscall(target.tid, sig); err != nil {
			return errors.Is(err, syscall.ESRCH), fmt.Errorf("PTRACE_SYSCALL(sig=%d): %w", sig, err)
		}
	}
}

func targetAlive(t yandexFBTarget) bool {
	if t.pid <= 0 || t.tid <= 0 || t.fb4FD < 0 {
		return false
	}
	if _, err := os.Stat(fmt.Sprintf("/proc/%d/task/%d", t.pid, t.tid)); err != nil {
		return false
	}
	return true
}

func discoverYandexFBTarget(fbDevice string, stopCh <-chan struct{}) (yandexFBTarget, error) {
	pid, err := findProcessPID(yandexSDKProcessName)
	if err != nil {
		return yandexFBTarget{}, err
	}
	fb4FD, err := findOpenFD(pid, fbDevice)
	if err != nil {
		return yandexFBTarget{}, err
	}
	tid, err := findFBWriterTID(pid, fb4FD, stopCh)
	if err != nil {
		return yandexFBTarget{}, err
	}
	return yandexFBTarget{pid: pid, tid: tid, fb4FD: fb4FD}, nil
}

func findProcessPID(name string) (int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, fmt.Errorf("read /proc: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err != nil || len(b) == 0 {
			continue
		}
		if nul := bytes.IndexByte(b, 0); nul >= 0 {
			b = b[:nul]
		}
		if string(b) == name {
			return pid, nil
		}
	}
	return 0, fmt.Errorf("process %s not found", name)
}

func findOpenFD(pid int, targetPath string) (int, error) {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return -1, fmt.Errorf("read %s: %w", fdDir, err)
	}
	for _, e := range entries {
		link, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			continue
		}
		if link == targetPath {
			fd, err := strconv.Atoi(e.Name())
			if err == nil && fd >= 0 {
				return fd, nil
			}
		}
	}
	return -1, fmt.Errorf("pid %d has no open fd for %s", pid, targetPath)
}

func findFBWriterTID(pid, fb4FD int, stopCh <-chan struct{}) (int, error) {
	tracingOn := filepath.Join(tracefsRoot, "tracing_on")
	traceFile := filepath.Join(tracefsRoot, "trace")
	enableFile := filepath.Join(tracefsRoot, "events/syscalls/sys_enter_ioctl/enable")
	filterFile := filepath.Join(tracefsRoot, "events/syscalls/sys_enter_ioctl/filter")

	if err := os.WriteFile(tracingOn, []byte("0\n"), 0); err != nil {
		return 0, fmt.Errorf("ftrace disable: %w", err)
	}
	defer func() {
		_ = os.WriteFile(tracingOn, []byte("0\n"), 0)
		_ = os.WriteFile(enableFile, []byte("0\n"), 0)
		_ = os.WriteFile(filterFile, []byte("0\n"), 0)
		_ = os.WriteFile(traceFile, []byte{}, 0)
	}()

	_ = os.WriteFile(traceFile, []byte{}, 0)
	filterExpr := fmt.Sprintf("cmd == 0x%x && fd == %d\n", fbioPanDisplay, fb4FD)
	if err := os.WriteFile(filterFile, []byte(filterExpr), 0); err != nil {
		return 0, fmt.Errorf("ftrace filter: %w", err)
	}
	if err := os.WriteFile(enableFile, []byte("1\n"), 0); err != nil {
		return 0, fmt.Errorf("ftrace enable: %w", err)
	}
	if err := os.WriteFile(tracingOn, []byte("1\n"), 0); err != nil {
		return 0, fmt.Errorf("ftrace start: %w", err)
	}

	myPID := os.Getpid()
	deadline := time.Now().Add(2500 * time.Millisecond)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for time.Now().Before(deadline) {
		select {
		case <-stopCh:
			return 0, errors.New("canceled")
		case <-ticker.C:
		}
		f, err := os.Open(traceFile)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			tid, ok := parseFtraceIoctlTID(scanner.Text())
			if !ok || tid == myPID {
				continue
			}
			if _, statErr := os.Stat(fmt.Sprintf("/proc/%d/task/%d", pid, tid)); statErr == nil {
				f.Close()
				return tid, nil
			}
		}
		f.Close()
	}
	return 0, fmt.Errorf("no FBIOPAN_DISPLAY from pid %d fd %d within 2.5s", pid, fb4FD)
}

func wait4NoHang(tid int) (int, syscall.WaitStatus, error) {
	var ws syscall.WaitStatus
	wpid, err := syscall.Wait4(tid, &ws, syscall.WALL|syscall.WNOHANG, nil)
	return wpid, ws, err
}

func ptraceSeize(tid int, opts uintptr) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, ptraceReqSeize, uintptr(tid), 0, opts, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func ptraceInterrupt(tid int) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, ptraceReqInterrupt, uintptr(tid), 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func ptraceSyscall(tid int, sig syscall.Signal) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, syscall.PTRACE_SYSCALL, uintptr(tid), 0, uintptr(sig), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func ptraceDetach(tid int, sig syscall.Signal) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, syscall.PTRACE_DETACH, uintptr(tid), 0, uintptr(sig), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func ptraceGetRegs(tid int) (arm64PtRegs, error) {
	var regs arm64PtRegs
	iov := ptraceIovec{
		Base: uintptr(unsafe.Pointer(&regs)),
		Len:  uint64(unsafe.Sizeof(regs)),
	}
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, ptraceReqGetRegSet, uintptr(tid), ntPrStatus, uintptr(unsafe.Pointer(&iov)), 0, 0)
	runtime.KeepAlive(&regs)
	runtime.KeepAlive(&iov)
	if errno != 0 {
		return arm64PtRegs{}, errno
	}
	return regs, nil
}

func ptraceSetRegs(tid int, regs *arm64PtRegs) error {
	iov := ptraceIovec{
		Base: uintptr(unsafe.Pointer(regs)),
		Len:  uint64(unsafe.Sizeof(*regs)),
	}
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, ptraceReqSetRegSet, uintptr(tid), ntPrStatus, uintptr(unsafe.Pointer(&iov)), 0, 0)
	runtime.KeepAlive(regs)
	runtime.KeepAlive(&iov)
	if errno != 0 {
		return errno
	}
	return nil
}

func ptraceSetSyscallNo(tid int, nr int32) error {
	v := nr
	iov := ptraceIovec{
		Base: uintptr(unsafe.Pointer(&v)),
		Len:  uint64(unsafe.Sizeof(v)),
	}
	_, _, errno := syscall.Syscall6(syscall.SYS_PTRACE, ptraceReqSetRegSet, uintptr(tid), ntArmSystemCall, uintptr(unsafe.Pointer(&iov)), 0, 0)
	runtime.KeepAlive(&v)
	runtime.KeepAlive(&iov)
	if errno != 0 {
		return errno
	}
	return nil
}

// runPtraceSelfTest verifies PTRACE_SEIZE + NT_ARM_SYSTEM_CALL=-1 + x0=0 on a
// harmless child process before attaching to com.yandex.io.sdk.
func runPtraceSelfTest(logger *log.Logger) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-ptrace-child")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	time.Sleep(150 * time.Millisecond)

	if err := ptraceSeize(pid, ptraceOTraceSysGood); err != nil {
		_ = cmd.Process.Kill()
		return fmt.Errorf("PTRACE_SEIZE child: %w", err)
	}
	if err := ptraceInterrupt(pid); err != nil {
		_ = ptraceDetach(pid, 0)
		_ = cmd.Process.Kill()
		return fmt.Errorf("PTRACE_INTERRUPT child: %w", err)
	}

	skipExit := false
	intercepted := 0
	exitSeen := 0
	for {
		var ws syscall.WaitStatus
		wpid, err := syscall.Wait4(pid, &ws, syscall.WALL, nil)
		if err != nil {
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			break
		}
		if wpid != pid || ws.Exited() || ws.Signaled() {
			break
		}
		if !ws.Stopped() {
			continue
		}
		sig := ws.StopSignal()
		event := uint32(ws) >> 16
		if event == ptraceEventStop {
			_ = ptraceSyscall(pid, 0)
			continue
		}
		if sig == syscall.SIGTRAP|0x80 {
			regs, err := ptraceGetRegs(pid)
			if err != nil {
				break
			}
			if skipExit {
				skipExit = false
				logger.Printf("ptrace_selftest_exit x8=%d x0=%d", regs.Regs[8], int64(regs.Regs[0]))
				if (regs.Regs[8] == sysIoctlArm64 || regs.Regs[8] == sysGetpidArm64) && int(regs.Regs[0]) != 999 {
					exitSeen++
					regs.Regs[0] = 0
					_ = ptraceSetRegs(pid, &regs)
					_ = ptraceSyscall(pid, 0)
					continue
				}
			}
			if regs.Regs[8] == sysIoctlArm64 && int(regs.Regs[0]) == 999 && uint32(regs.Regs[1]) == fbioPanDisplay {
				intercepted++
				err1 := ptraceSetSyscallNo(pid, sysGetpidArm64)
				logger.Printf("ptrace_selftest_cancel err1=%v", err1)
				skipExit = true
			}
			_ = ptraceSyscall(pid, 0)
			continue
		}
		_ = ptraceSyscall(pid, sig)
	}
	_ = cmd.Wait()
	res := strings.TrimSpace(out.String())
	logger.Printf("ptrace_selftest_result intercepted=%d exit_seen=%d child_out=%q", intercepted, exitSeen, res)
	if intercepted != 1 || res != "ioctl_ret=0 errno=0" {
		return fmt.Errorf("ptrace self-test failed: intercepted=%d child_out=%q", intercepted, res)
	}
	return nil
}

func runPtraceSelfTestChild() {
	runtime.LockOSThread()
	time.Sleep(400 * time.Millisecond)
	r1, _, errno := syscall.Syscall(syscall.SYS_IOCTL, 999, fbioPanDisplay, 0)
	fmt.Printf("ioctl_ret=%d errno=%d\n", r1, int(errno))
}
