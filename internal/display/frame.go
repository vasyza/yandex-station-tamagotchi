package display

const (
	Width           = 25
	Height          = 16
	DefaultFBDevice = "/dev/graphics/fb4"
	FBIOPanDisplay  = 0x4606
)

// Frame is a 25x16 8-bit grayscale buffer for the Yandex Station Max LED matrix.
type Frame [Height][Width]uint8

// Screen writes and reads frames on the LED matrix.
type Screen interface {
	WriteFrame(Frame) error
	ReadFrame() (Frame, error)
	Matches(Frame) bool
	Close() error
}

// LockedBuffer exposes synchronized raw buffer access for pre-syscall framebuffer gating.
type LockedBuffer interface {
	SetBeforeWrite(fn func())
	Lock()
	Unlock()
	ReadFrameLocked() Frame
	WriteBufferLocked(Frame)
}

// DrawSprite blits an ASCII-art sprite onto f.
//
// Palette:
//   - ' ' -> transparent
//   - '_' -> explicit black cutout (0)
//   - '.' -> dim (55)
//   - '+' -> mid (140)
//   - '#' -> bright white (255)
func DrawSprite(f *Frame, x0, y0 int, rows []string, flipX bool, scale float64) {
	if scale <= 0 {
		return
	}
	for dy, row := range rows {
		y := y0 + dy
		if y < 0 || y >= Height {
			continue
		}
		w := len(row)
		for dx := 0; dx < w; dx++ {
			srcX := dx
			if flipX {
				srcX = w - 1 - dx
			}
			ch := row[srcX]
			if ch == ' ' {
				continue
			}
			x := x0 + dx
			if x < 0 || x >= Width {
				continue
			}
			switch ch {
			case '_':
				f[y][x] = 0
			case '.':
				f[y][x] = ScaleBrightness(55, scale)
			case '+':
				f[y][x] = ScaleBrightness(140, scale)
			case '#':
				f[y][x] = ScaleBrightness(255, scale)
			}
		}
	}
}

func ScaleBrightness(v uint8, scale float64) uint8 {
	out := int(float64(v)*scale + 0.5)
	if out < 0 {
		return 0
	}
	if out > 255 {
		return 255
	}
	return uint8(out)
}

func SetPixel(f *Frame, x, y int, v uint8) {
	if x < 0 || x >= Width || y < 0 || y >= Height {
		return
	}
	if v > f[y][x] {
		f[y][x] = v
	}
}
