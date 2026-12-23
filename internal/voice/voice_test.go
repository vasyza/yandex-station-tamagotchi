package voice

import (
	"testing"

	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
)

func TestParsePetPhrase(t *testing.T) {
	cases := []struct {
		phrase string
		active bool
		want   pet.Action
		food   pet.FoodKind
	}{
		{"Покажи тамагочи", false, pet.ActionShow, pet.FoodRandom},
		{"включи тамагочи", false, pet.ActionShow, pet.FoodRandom},
		{"тамагочи", false, pet.ActionShow, pet.FoodRandom},
		{"покажи томагочи", false, pet.ActionShow, pet.FoodRandom},
		{"покажи тама гочи", false, pet.ActionShow, pet.FoodRandom},
		{"разбуди тамагочи", true, pet.ActionShow, pet.FoodRandom},
		{"покорми тамагочи", true, pet.ActionFeed, pet.FoodRandom},
		{"дай рыбку тамагочи", true, pet.ActionFeed, pet.FoodFish},
		{"дай тортик тамагочи", true, pet.ActionFeed, pet.FoodCake},
		{"дай конфетку тамагочи", true, pet.ActionFeed, pet.FoodCandy},
		{"дай яблоко тамагочи", true, pet.ActionFeed, pet.FoodApple},
		{"покорми его", true, pet.ActionFeed, pet.FoodRandom},
		{"покорми его", false, pet.ActionNone, pet.FoodRandom},
		{"искупай тамагочи", true, pet.ActionBath, pet.FoodRandom},
		{"помой тамагочи", true, pet.ActionBath, pet.FoodRandom},
		{"искупай его", true, pet.ActionBath, pet.FoodRandom},
		{"поиграй с тамагочи", true, pet.ActionPlay, pet.FoodRandom},
		{"поиграй с ним", true, pet.ActionPlay, pet.FoodRandom},
		{"кинь мячик тамагочи", true, pet.ActionPlay, pet.FoodRandom},
		{"погладь тамагочи", true, pet.ActionPet, pet.FoodRandom},
		{"погладь его", true, pet.ActionPet, pet.FoodRandom},
		{"потанцуй тамагочи", true, pet.ActionDance, pet.FoodRandom},
		{"дай кофе тамагочи", true, pet.ActionCoffee, pet.FoodRandom},
		{"дай ему кофе", true, pet.ActionCoffee, pet.FoodRandom},
		{"сделай сальто тамагочи", true, pet.ActionFlip, pet.FoodRandom},
		{"сделай сальто", true, pet.ActionFlip, pet.FoodRandom},
		{"напугай тамагочи", true, pet.ActionScare, pet.FoodRandom},
		{"напугай его", true, pet.ActionScare, pet.FoodRandom},
		{"пощекочи тамагочи", true, pet.ActionTickle, pet.FoodRandom},
		{"пощекочи его", true, pet.ActionTickle, pet.FoodRandom},
		{"подари подарок тамагочи", true, pet.ActionGift, pet.FoodRandom},
		{"дай ему подарок", true, pet.ActionGift, pet.FoodRandom},
		{"салют тамагочи", true, pet.ActionFireworks, pet.FoodRandom},
		{"запусти салют", true, pet.ActionFireworks, pet.FoodRandom},
		{"позови друга тамагочи", true, pet.ActionFriend, pet.FoodRandom},
		{"позови друга", true, pet.ActionFriend, pet.FoodRandom},
		{"как дела у тамагочи", true, pet.ActionStatus, pet.FoodRandom},
		{"статус тамагочи", true, pet.ActionStatus, pet.FoodRandom},
		{"как у него дела", true, pet.ActionStatus, pet.FoodRandom},
		{"постучи тамагочи", true, pet.ActionKnock, pet.FoodRandom},
		{"уложи тамагочи спать", true, pet.ActionSleep, pet.FoodRandom},
		{"тамагочи спать", true, pet.ActionSleep, pet.FoodRandom},
		{"включи снег тамагочи", true, pet.ActionFestiveOn, pet.FoodRandom},
		{"надень шапку тамагочи", true, pet.ActionFestiveOn, pet.FoodRandom},
		{"выключи снег тамагочи", true, pet.ActionFestiveOff, pet.FoodRandom},
		{"сними шапку тамагочи", true, pet.ActionFestiveOff, pet.FoodRandom},
		{"убери тамагочи", true, pet.ActionHide, pet.FoodRandom},
		{"выключи тамагочи", true, pet.ActionHide, pet.FoodRandom},
		{"покажи часы", true, pet.ActionHide, pet.FoodRandom},
		{"верни часы", true, pet.ActionHide, pet.FoodRandom},
		{"покажи часы", false, pet.ActionNone, pet.FoodRandom},
		{"который час", true, pet.ActionNone, pet.FoodRandom},
		{"стоп", true, pet.ActionNone, pet.FoodRandom},
		{"продолжай", true, pet.ActionNone, pet.FoodRandom},
		{"дальше", true, pet.ActionNone, pet.FoodRandom},
		{"включи музыку", true, pet.ActionNone, pet.FoodRandom},
		{"какая погода", true, pet.ActionNone, pet.FoodRandom},
	}
	for _, tc := range cases {
		got, food := ParsePetPhrase(tc.phrase, tc.active)
		if got != tc.want || food != tc.food {
			t.Errorf("ParsePetPhrase(%q, active=%v) = (%q, %v), want (%q, %v)", tc.phrase, tc.active, got, food, tc.want, tc.food)
		}
	}
}

func TestParseLogcatLine(t *testing.T) {
	ev := ParseLogcatLine("[4377:4895] [2026-12-23 16:02:05.502] [sdk] [info] [alice_state_machine.cpp:426] onAliceStateChanged: BUSY, recognizedPhrase='Сделай сальто тамагочи'", true)
	if ev.Kind != EventPetCommand || ev.Action != pet.ActionFlip {
		t.Fatalf("got %+v, want EventPetCommand/flip", ev)
	}
	evListen := ParseLogcatLine("onAliceStateChanged: LISTENING", true)
	if evListen.Kind != EventAliceListening {
		t.Fatalf("got %+v, want EventAliceListening", evListen)
	}
	ev2 := ParseLogcatLine("onAliceStateChanged: IDLE", true)
	if ev2.Kind != EventAliceIdle {
		t.Fatalf("got %+v, want EventAliceIdle", ev2)
	}
	ev3 := ParseLogcatLine("routeDirective (xx123)draw_led_screen.activation via LedCapability", true)
	if ev3.Kind != EventLedDirective {
		t.Fatalf("got %+v, want EventLedDirective", ev3)
	}
	ev4 := ParseLogcatLine("routeDirective (xx94984fbd)audio_play.interruption via AudioPlayerCapability", true)
	if ev4.Kind != EventNativeAudioDirective {
		t.Fatalf("got %+v, want EventNativeAudioDirective", ev4)
	}
	ev5 := ParseLogcatLine("[audio stream=149665057 mark=328syN] State changed from GST_STATE_PAUSED to GST_STATE_PLAYING", true)
	if ev5.Kind != EventNativeAudioPlaying {
		t.Fatalf("got %+v, want EventNativeAudioPlaying", ev5)
	}
	evStop := ParseLogcatLine("[audio stream=149665057 mark=328syN] State changed from GST_STATE_PLAYING to GST_STATE_PAUSED", true)
	if evStop.Kind != EventNativeAudioStopped {
		t.Fatalf("got %+v, want EventNativeAudioStopped", evStop)
	}
	ev6 := ParseLogcatLine("[voice mark=f1OLwF live] State changed from GST_STATE_PAUSED to GST_STATE_PLAYING", true)
	if ev6.Kind != EventNone {
		t.Fatalf("TTS voice triggered %+v, want EventNone", ev6)
	}
}
