package main

import "testing"

func TestParsePetPhrase(t *testing.T) {
	cases := []struct {
		phrase string
		active bool
		want   PetAction
		food   FoodKind
	}{
		{"Покажи тамагочи", false, ActionShow, FoodRandom},
		{"включи тамагочи", false, ActionShow, FoodRandom},
		{"тамагочи", false, ActionShow, FoodRandom},
		{"покажи томагочи", false, ActionShow, FoodRandom},
		{"покажи тама гочи", false, ActionShow, FoodRandom},
		{"разбуди тамагочи", true, ActionShow, FoodRandom},
		{"покорми тамагочи", true, ActionFeed, FoodRandom},
		{"дай рыбку тамагочи", true, ActionFeed, FoodFish},
		{"дай тортик тамагочи", true, ActionFeed, FoodCake},
		{"дай конфетку тамагочи", true, ActionFeed, FoodCandy},
		{"дай яблоко тамагочи", true, ActionFeed, FoodApple},
		{"покорми его", true, ActionFeed, FoodRandom},
		{"покорми его", false, ActionNone, FoodRandom},
		{"искупай тамагочи", true, ActionBath, FoodRandom},
		{"помой тамагочи", true, ActionBath, FoodRandom},
		{"искупай его", true, ActionBath, FoodRandom},
		{"поиграй с тамагочи", true, ActionPlay, FoodRandom},
		{"поиграй с ним", true, ActionPlay, FoodRandom},
		{"кинь мячик тамагочи", true, ActionPlay, FoodRandom},
		{"погладь тамагочи", true, ActionPet, FoodRandom},
		{"погладь его", true, ActionPet, FoodRandom},
		{"потанцуй тамагочи", true, ActionDance, FoodRandom},
		{"дай кофе тамагочи", true, ActionCoffee, FoodRandom},
		{"дай ему кофе", true, ActionCoffee, FoodRandom},
		{"сделай сальто тамагочи", true, ActionFlip, FoodRandom},
		{"сделай сальто", true, ActionFlip, FoodRandom},
		{"напугай тамагочи", true, ActionScare, FoodRandom},
		{"напугай его", true, ActionScare, FoodRandom},
		{"пощекочи тамагочи", true, ActionTickle, FoodRandom},
		{"пощекочи его", true, ActionTickle, FoodRandom},
		{"подари подарок тамагочи", true, ActionGift, FoodRandom},
		{"дай ему подарок", true, ActionGift, FoodRandom},
		{"салют тамагочи", true, ActionFireworks, FoodRandom},
		{"запусти салют", true, ActionFireworks, FoodRandom},
		{"позови друга тамагочи", true, ActionFriend, FoodRandom},
		{"позови друга", true, ActionFriend, FoodRandom},
		{"как дела у тамагочи", true, ActionStatus, FoodRandom},
		{"статус тамагочи", true, ActionStatus, FoodRandom},
		{"как у него дела", true, ActionStatus, FoodRandom},
		{"постучи тамагочи", true, ActionKnock, FoodRandom},
		{"уложи тамагочи спать", true, ActionSleep, FoodRandom},
		{"тамагочи спать", true, ActionSleep, FoodRandom},
		{"включи снег тамагочи", true, ActionFestiveOn, FoodRandom},
		{"надень шапку тамагочи", true, ActionFestiveOn, FoodRandom},
		{"выключи снег тамагочи", true, ActionFestiveOff, FoodRandom},
		{"сними шапку тамагочи", true, ActionFestiveOff, FoodRandom},
		{"убери тамагочи", true, ActionHide, FoodRandom},
		{"выключи тамагочи", true, ActionHide, FoodRandom},
		{"покажи часы", true, ActionHide, FoodRandom},
		{"верни часы", true, ActionHide, FoodRandom},
		{"покажи часы", false, ActionNone, FoodRandom},
		{"который час", true, ActionNone, FoodRandom},
		// Must never collide with music / AirPlay voice commands!
		{"стоп", true, ActionNone, FoodRandom},
		{"продолжай", true, ActionNone, FoodRandom},
		{"дальше", true, ActionNone, FoodRandom},
		{"включи музыку", true, ActionNone, FoodRandom},
		{"какая погода", true, ActionNone, FoodRandom},
	}
	for _, tc := range cases {
		got, food := parsePetPhraseWithFood(tc.phrase, tc.active)
		if got != tc.want || food != tc.food {
			t.Errorf("parsePetPhraseWithFood(%q, active=%v) = (%q, %v), want (%q, %v)", tc.phrase, tc.active, got, food, tc.want, tc.food)
		}
	}
}

func TestParseLogcatLine(t *testing.T) {
	ev := parseLogcatLine("[4377:4895] [2026-12-23 16:02:05.502] [sdk] [info] [alice_state_machine.cpp:426] onAliceStateChanged: BUSY, recognizedPhrase='Сделай сальто тамагочи'", true)
	if ev.Kind != VoicePetCommand || ev.Action != ActionFlip {
		t.Fatalf("got %+v, want VoicePetCommand/flip", ev)
	}
	evListen := parseLogcatLine("onAliceStateChanged: LISTENING", true)
	if evListen.Kind != VoiceAliceListening {
		t.Fatalf("got %+v, want VoiceAliceListening", evListen)
	}
	ev2 := parseLogcatLine("onAliceStateChanged: IDLE", true)
	if ev2.Kind != VoiceAliceIdle {
		t.Fatalf("got %+v, want VoiceAliceIdle", ev2)
	}
	ev3 := parseLogcatLine("routeDirective (xx123)draw_led_screen.activation via LedCapability", true)
	if ev3.Kind != VoiceLedDirective {
		t.Fatalf("got %+v, want VoiceLedDirective", ev3)
	}
	ev4 := parseLogcatLine("routeDirective (xx94984fbd)audio_play.interruption via AudioPlayerCapability", true)
	if ev4.Kind != VoiceNativeAudioDirective {
		t.Fatalf("got %+v, want VoiceNativeAudioDirective", ev4)
	}
	ev5 := parseLogcatLine("[audio stream=149665057 mark=328syN] State changed from GST_STATE_PAUSED to GST_STATE_PLAYING", true)
	if ev5.Kind != VoiceNativeAudioPlaying {
		t.Fatalf("got %+v, want VoiceNativeAudioPlaying", ev5)
	}
	evStop := parseLogcatLine("[audio stream=149665057 mark=328syN] State changed from GST_STATE_PLAYING to GST_STATE_PAUSED", true)
	if evStop.Kind != VoiceNativeAudioStopped {
		t.Fatalf("got %+v, want VoiceNativeAudioStopped", evStop)
	}
	ev6 := parseLogcatLine("[voice mark=f1OLwF live] State changed from GST_STATE_PAUSED to GST_STATE_PLAYING", true)
	if ev6.Kind != VoiceNone {
		t.Fatalf("TTS voice triggered %+v, want VoiceNone", ev6)
	}
}
