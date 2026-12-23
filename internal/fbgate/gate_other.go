//go:build !linux || !arm64

package fbgate

import (
	"log"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
)

func Start(_ string, _ display.Screen, _ *log.Logger, _ InspectFunc, _ ExternalFunc) Gate {
	return noopGate{}
}

func RunSelfTest(_ *log.Logger) error { return nil }
func RunSelfTestChild()               {}
