package weather

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestGeosyncAndCodeMapping(t *testing.T) {
	buf := make([]byte, 20)
	buf[0] = 0x0a
	buf[1] = 0x12
	buf[2] = 0x09
	binary.LittleEndian.PutUint64(buf[3:11], math.Float64bits(55.7558))
	buf[11] = 0x11
	binary.LittleEndian.PutUint64(buf[12:20], math.Float64bits(37.6173))

	lat, lon, ok := ParseGeosyncCoords(buf)
	if !ok || lat != 55.8 || lon != 37.6 {
		t.Fatalf("ParseGeosyncCoords = (%v, %v, %v), want (55.8, 37.6, true)", lat, lon, ok)
	}
	if got := MapOpenMeteoCode(0, 1); got != Sun {
		t.Fatalf("code 0 day = %s, want sun", got)
	}
	if got := MapOpenMeteoCode(0, 0); got != Night {
		t.Fatalf("code 0 night = %s, want night", got)
	}
	if got := MapOpenMeteoCode(61, 1); got != Rain {
		t.Fatalf("code 61 = %s, want rain", got)
	}
	if got := MapOpenMeteoCode(73, 1); got != Snow {
		t.Fatalf("code 73 = %s, want snow", got)
	}
	if got := MapOpenMeteoCode(95, 1); got != Storm {
		t.Fatalf("code 95 = %s, want storm", got)
	}
}
