//go:build linux

package main

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

const (
	fbioGetVScreenInfo = 0x4600
	fbioGetFScreenInfo = 0x4602
	fbioPanDisplay     = 0x4606
)

type fbBitfield struct {
	Offset   uint32
	Length   uint32
	MsbRight uint32
}

// fbVarScreenInfo matches Linux uapi struct fb_var_screeninfo (160 bytes).
type fbVarScreenInfo struct {
	Xres         uint32
	Yres         uint32
	XresVirtual  uint32
	YresVirtual  uint32
	Xoffset      uint32
	Yoffset      uint32
	BitsPerPixel uint32
	Grayscale    uint32
	Red          fbBitfield
	Green        fbBitfield
	Blue         fbBitfield
	Transp       fbBitfield
	Nonstd       uint32
	Activate     uint32
	Height       uint32
	Width        uint32
	AccelFlags   uint32
	Pixclock     uint32
	LeftMargin   uint32
	RightMargin  uint32
	UpperMargin  uint32
	LowerMargin  uint32
	HsyncLen     uint32
	VsyncLen     uint32
	Sync         uint32
	Vmode        uint32
	Rotate       uint32
	Colorspace   uint32
	Reserved     [4]uint32
}

// fbFixScreenInfo matches Linux uapi struct fb_fix_screeninfo on 64-bit Linux (80 bytes).
type fbFixScreenInfo struct {
	ID           [16]byte
	SmemStart    uint64
	SmemLen      uint32
	Type         uint32
	TypeAux      uint32
	Visual       uint32
	Xpanstep     uint16
	Ypanstep     uint16
	Ywrapstep    uint16
	_            uint16
	LineLength   uint32
	MmioStart    uint64
	MmioLen      uint32
	Accel        uint32
	Capabilities uint16
	Reserved     [2]uint16
}

type fbScreen struct {
	mu          sync.Mutex
	beforeWrite func()
	file        *os.File
	vinfo       fbVarScreenInfo
	lineLength  int
	bpp         int
	mapped      []byte
}

func openScreen(device string) (Screen, error) {
	f, err := os.OpenFile(device, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", device, err)
	}
	var vinfo fbVarScreenInfo
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fbioGetVScreenInfo, uintptr(unsafe.Pointer(&vinfo))); errno != 0 {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_VSCREENINFO %s: %w", device, errno)
	}
	var finfo fbFixScreenInfo
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fbioGetFScreenInfo, uintptr(unsafe.Pointer(&finfo))); errno != 0 {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_FSCREENINFO %s: %w", device, errno)
	}
	bpp := int(vinfo.BitsPerPixel / 8)
	if bpp <= 0 {
		bpp = 3
	}
	lineLen := int(finfo.LineLength)
	if lineLen <= 0 {
		lineLen = int(vinfo.Xres) * bpp
	}
	mapLen := int(finfo.SmemLen)
	minLen := lineLen * screenH
	if mapLen < minLen {
		mapLen = minLen
	}
	if int(vinfo.Xres) < screenW || int(vinfo.Yres) < screenH {
		f.Close()
		return nil, fmt.Errorf("unexpected fb geometry %dx%d (need >= %dx%d)", vinfo.Xres, vinfo.Yres, screenW, screenH)
	}
	mapped, err := syscall.Mmap(int(f.Fd()), 0, mapLen, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap %s: %w", device, err)
	}
	return &fbScreen{
		file:       f,
		vinfo:      vinfo,
		lineLength: lineLen,
		bpp:        bpp,
		mapped:     mapped,
	}, nil
}

func (s *fbScreen) setBeforeWrite(fn func()) {
	s.mu.Lock()
	s.beforeWrite = fn
	s.mu.Unlock()
}

func (s *fbScreen) lock()   { s.mu.Lock() }
func (s *fbScreen) unlock() { s.mu.Unlock() }

func (s *fbScreen) writeBufferLocked(frame Frame) {
	if s.mapped == nil {
		return
	}
	for y := 0; y < screenH; y++ {
		rowOff := y * s.lineLength
		for x := 0; x < screenW; x++ {
			v := frame[y][x]
			off := rowOff + x*s.bpp
			for c := 0; c < s.bpp && c < 3; c++ {
				s.mapped[off+c] = v
			}
		}
	}
}

func (s *fbScreen) readFrameLocked() Frame {
	var frame Frame
	if s.mapped == nil {
		return frame
	}
	for y := 0; y < screenH; y++ {
		rowOff := y * s.lineLength
		for x := 0; x < screenW; x++ {
			off := rowOff + x*s.bpp
			frame[y][x] = s.mapped[off]
		}
	}
	return frame
}

func (s *fbScreen) WriteFrame(frame Frame) error {
	s.mu.Lock()
	bw := s.beforeWrite
	s.mu.Unlock()
	if bw != nil {
		bw()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mapped == nil || s.file == nil {
		return fmt.Errorf("fb4 closed")
	}
	s.writeBufferLocked(frame)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, s.file.Fd(), fbioPanDisplay, uintptr(unsafe.Pointer(&s.vinfo))); errno != 0 {
		return fmt.Errorf("FBIOPAN_DISPLAY: %w", errno)
	}
	return nil
}

func (s *fbScreen) ReadFrame() (Frame, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mapped == nil {
		return Frame{}, fmt.Errorf("fb4 closed")
	}
	return s.readFrameLocked(), nil
}

func (s *fbScreen) Matches(frame Frame) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mapped == nil {
		return false
	}
	for y := 0; y < screenH; y++ {
		rowOff := y * s.lineLength
		for x := 0; x < screenW; x++ {
			if s.mapped[rowOff+x*s.bpp] != frame[y][x] {
				return false
			}
		}
	}
	return true
}

func (s *fbScreen) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err1, err2 error
	if s.mapped != nil {
		err1 = syscall.Munmap(s.mapped)
		s.mapped = nil
	}
	if s.file != nil {
		err2 = s.file.Close()
		s.file = nil
	}
	if err1 != nil {
		return err1
	}
	return err2
}
