package weather

import (
	"encoding/binary"
	"math"
)

const (
	DefaultGeosyncPath = "/data/data/com.yandex.io.sdk/files/data/geosync.state"
	DefaultFallbackLat = 55.8
	DefaultFallbackLon = 37.6
)

type Kind int

const (
	None Kind = iota
	Sun
	Night
	Cloudy
	Rain
	Snow
	Storm
)

func (k Kind) String() string {
	switch k {
	case Sun:
		return "sun"
	case Night:
		return "night"
	case Cloudy:
		return "cloudy"
	case Rain:
		return "rain"
	case Snow:
		return "snow"
	case Storm:
		return "storm"
	default:
		return "none"
	}
}

type Event struct {
	Kind Kind
	Code int
}

// ParseGeosyncCoords extracts (lat, lon) from Yandex's geosync.state protobuf
// and rounds to 0.1 degree (~10 km city-level precision).
func ParseGeosyncCoords(data []byte) (lat, lon float64, ok bool) {
	if len(data) < 20 {
		return 0, 0, false
	}
	for i := 0; i+18 <= len(data); i++ {
		if data[i] != 0x09 || data[i+9] != 0x11 {
			continue
		}
		la := math.Float64frombits(binary.LittleEndian.Uint64(data[i+1 : i+9]))
		lo := math.Float64frombits(binary.LittleEndian.Uint64(data[i+10 : i+18]))
		if math.IsNaN(la) || math.IsInf(la, 0) || math.IsNaN(lo) || math.IsInf(lo, 0) {
			continue
		}
		if la >= -90 && la <= 90 && lo >= -180 && lo <= 180 && (la != 0 || lo != 0) {
			return math.Round(la*10) / 10, math.Round(lo*10) / 10, true
		}
	}
	return 0, 0, false
}

// MapOpenMeteoCode maps WMO weather codes and day/night flag to visual weather.
func MapOpenMeteoCode(code int, isDay int) Kind {
	switch {
	case code == 0 || code == 1 || code == 2:
		if isDay == 0 {
			return Night
		}
		return Sun
	case code == 3 || code == 45 || code == 48:
		return Cloudy
	case (code >= 51 && code <= 67) || (code >= 80 && code <= 82):
		return Rain
	case (code >= 71 && code <= 77) || code == 85 || code == 86:
		return Snow
	case code >= 95:
		return Storm
	default:
		return None
	}
}
