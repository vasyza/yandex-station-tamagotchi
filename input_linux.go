//go:build linux

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"time"
)

const (
	defaultInputDev = "/dev/input/event0"
	evSyn           = 0x00
	evKey           = 0x01
	synReport       = 0x00
	keyVoiceCommand = 582 // KEY_VOICECOMMAND on Yandex Station Max gpio_keypad
)

// encodeInputEvent encodes a Linux 64-bit struct input_event (24 bytes).
func encodeInputEvent(now time.Time, evType, code uint16, value int32) [24]byte {
	var b [24]byte
	binary.LittleEndian.PutUint64(b[0:8], uint64(now.Unix()))
	binary.LittleEndian.PutUint64(b[8:16], uint64(now.Nanosecond()/1000))
	binary.LittleEndian.PutUint16(b[16:18], evType)
	binary.LittleEndian.PutUint16(b[18:20], code)
	binary.LittleEndian.PutUint32(b[20:24], uint32(value))
	return b
}

// cancelAliceDialog taps the physical Alice button (KEY_VOICECOMMAND on gpio_keypad)
// while Alice is BUSY/LISTENING/SPEAKING so quark-native immediately cancels the
// cloud dialog before Megamind speaks or starts unrelated music.
func cancelAliceDialog(dev string) error {
	if dev == "" {
		dev = defaultInputDev
	}
	f, err := os.OpenFile(dev, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("open %s: %w", dev, err)
	}
	defer f.Close()

	now := time.Now()
	press := encodeInputEvent(now, evKey, keyVoiceCommand, 1)
	syn1 := encodeInputEvent(now, evSyn, synReport, 0)
	if _, err := f.Write(press[:]); err != nil {
		return err
	}
	if _, err := f.Write(syn1[:]); err != nil {
		return err
	}
	time.Sleep(40 * time.Millisecond)
	now2 := time.Now()
	release := encodeInputEvent(now2, evKey, keyVoiceCommand, 0)
	syn2 := encodeInputEvent(now2, evSyn, synReport, 0)
	if _, err := f.Write(release[:]); err != nil {
		return err
	}
	if _, err := f.Write(syn2[:]); err != nil {
		return err
	}
	return nil
}
