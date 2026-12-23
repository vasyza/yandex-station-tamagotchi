package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const (
	defaultLogcatBin = "/system/bin/logcat"
	defaultMediaBin  = "/system/bin/media"
)

type VoiceEventKind int

const (
	VoiceNone VoiceEventKind = iota
	VoiceAliceListening
	VoiceAliceBusy
	VoiceAliceIdle
	VoiceLedDirective
	VoicePetCommand
	VoiceNativeAudioDirective
	VoiceNativeAudioPlaying
	VoiceNativeAudioStopped
)

type VoiceEvent struct {
	Kind   VoiceEventKind
	Action PetAction
	Food   FoodKind
}

func parseRoutedDirective(line string) (string, bool) {
	idx := strings.Index(line, "routeDirective (")
	if idx < 0 {
		return "", false
	}
	rest := line[idx+len("routeDirective ("):]
	closeParen := strings.IndexByte(rest, ')')
	if closeParen < 0 {
		return "", false
	}
	name := rest[closeParen+1:]
	if cut := strings.IndexAny(name, ". "); cut >= 0 {
		name = name[:cut]
	}
	if name == "" {
		return "", false
	}
	return name, true
}

func parseLogcatLine(line string, petActive bool) VoiceEvent {
	if name, ok := parseRoutedDirective(line); ok {
		switch name {
		case "audio_play", "music_play", "radio_play":
			return VoiceEvent{Kind: VoiceNativeAudioDirective}
		case "draw_led_screen", "draw_animation_directive":
			return VoiceEvent{Kind: VoiceLedDirective}
		}
	}
	// Detect GStreamer [audio ...] music playback start & stop (never TTS [voice ...]).
	if strings.Contains(line, "[audio ") {
		if strings.Contains(line, "to GST_STATE_PLAYING") ||
			(strings.Contains(line, "switchUserState ") && strings.HasSuffix(strings.TrimSpace(line), "to PLAYING")) {
			return VoiceEvent{Kind: VoiceNativeAudioPlaying}
		}
		if strings.Contains(line, "to GST_STATE_PAUSED") ||
			strings.Contains(line, "to GST_STATE_READY") ||
			strings.Contains(line, "to GST_STATE_NULL") ||
			strings.Contains(line, "switchUserState from PLAYING to ") {
			return VoiceEvent{Kind: VoiceNativeAudioStopped}
		}
	}
	if strings.Contains(line, "onAliceStateChanged: LISTENING") {
		return VoiceEvent{Kind: VoiceAliceListening}
	}
	if strings.Contains(line, "onAliceStateChanged: SPEAKING") {
		return VoiceEvent{Kind: VoiceAliceBusy}
	}
	if strings.Contains(line, "onAliceStateChanged: IDLE") {
		return VoiceEvent{Kind: VoiceAliceIdle}
	}
	if idx := strings.Index(line, "onAliceStateChanged: BUSY, recognizedPhrase='"); idx >= 0 {
		rest := line[idx+len("onAliceStateChanged: BUSY, recognizedPhrase='"):]
		if end := strings.IndexByte(rest, '\''); end > 0 {
			if act, food := parsePetPhraseWithFood(rest[:end], petActive); act != ActionNone {
				return VoiceEvent{Kind: VoicePetCommand, Action: act, Food: food}
			}
		}
		return VoiceEvent{Kind: VoiceAliceBusy}
	}
	return VoiceEvent{Kind: VoiceNone}
}

func normalizePhrase(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "ё", "е")
	repl := strings.NewReplacer(",", " ", ".", " ", "!", " ", "?", " ", "-", " ")
	s = repl.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func mentionsPet(text string) bool {
	return strings.Contains(text, "тамагоч") ||
		strings.Contains(text, "томагоч") ||
		strings.Contains(text, "тамогоч") ||
		strings.Contains(text, "тама гоч") ||
		strings.Contains(text, "тома гоч") ||
		strings.Contains(text, "питомц") ||
		strings.Contains(text, "питомец")
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func parseRequestedFood(text string) FoodKind {
	switch {
	case containsAny(text, "рыб"):
		return FoodFish
	case containsAny(text, "торт", "пирож", "кекс"):
		return FoodCake
	case containsAny(text, "конфет", "слад", "леденц"):
		return FoodCandy
	case containsAny(text, "яблок"):
		return FoodApple
	default:
		return FoodRandom
	}
}

// parsePetPhrase extracts a Tamagotchi command from a recognized Russian phrase.
// Never logs user utterances.
func parsePetPhrase(raw string, petActive bool) PetAction {
	act, _ := parsePetPhraseWithFood(raw, petActive)
	return act
}

func parsePetPhraseWithFood(raw string, petActive bool) (PetAction, FoodKind) {
	text := normalizePhrase(raw)
	if text == "" {
		return ActionNone, FoodRandom
	}
	hasPet := mentionsPet(text)

	// Explicit clock restore hides Tamagotchi when active.
	if petActive && containsAny(text, "час") && containsAny(text, "покаж", "верн", "включ") && !containsAny(text, "котор", "скольк") {
		return ActionHide, FoodRandom
	}

	if hasPet {
		// Seasonal snow / Santa hat toggle ("включи/выключи снег/шапку/новый год тамагочи").
		if containsAny(text, "снег", "шапк", "колпак", "новогод", "новый год", "зим") {
			if containsAny(text, "выключ", "убер", "убра", "сним", "снят", "отключ") {
				return ActionFestiveOff, FoodRandom
			}
			return ActionFestiveOn, FoodRandom
		}
		if containsAny(text, "убер", "убра", "выключ", "скро", "закро", "спряч", "проща", "уйди", "уход", "отключ", "хватит", "стоп") {
			return ActionHide, FoodRandom
		}
		if containsAny(text, "как дела", "статус", "состоян", "уровень", "здоров", "настроен", "чувству") {
			return ActionStatus, FoodRandom
		}
		if containsAny(text, "салют", "фейерверк") {
			return ActionFireworks, FoodRandom
		}
		if containsAny(text, "подар", "сюрприз", "коробк") {
			return ActionGift, FoodRandom
		}
		if containsAny(text, "друг", "дружк", "гост", "подруг") {
			return ActionFriend, FoodRandom
		}
		if containsAny(text, "кофе", "попит", "напиток", "энергетик", "чай", "чаю") {
			return ActionCoffee, FoodRandom
		}
		if containsAny(text, "сальто", "кувырок", "трюк", "переворот") {
			return ActionFlip, FoodRandom
		}
		if containsAny(text, "щекот", "щекоч", "пощекот", "пощекоч") {
			return ActionTickle, FoodRandom
		}
		if containsAny(text, "напуга", "испуга", "пуга", " бу") || strings.HasPrefix(text, "бу ") {
			return ActionScare, FoodRandom
		}
		if containsAny(text, "постуч", "стук", "стекл") {
			return ActionKnock, FoodRandom
		}
		if containsAny(text, "купа", "искупа", "помо", "мыт", "душ", "ванн", "почист") {
			return ActionBath, FoodRandom
		}
		if containsAny(text, "игра", "мяч", "покида") {
			return ActionPlay, FoodRandom
		}
		if containsAny(text, "танц", "потанц") {
			return ActionDance, FoodRandom
		}
		if containsAny(text, "корм", "поест", "еда", "еду", "еды", "яблок", "рыб", "торт", "пирож", "кекс", "конфет", "вкусняш", "кушат", "перекус", "угост") {
			return ActionFeed, parseRequestedFood(text)
		}
		if containsAny(text, "глад", "почеш", "почеса", "любл", "молодец", "похвал", "прыг") {
			return ActionPet, FoodRandom
		}
		if containsAny(text, "спат", "улож", "баю", "спи", "отдохн", "сон", "дрем", "спокойн") {
			return ActionSleep, FoodRandom
		}
		// Any other "тамагочи" phrase ("покажи тамагочи", "включи тамагочи", "разбуди тамагочи", "тамагочи").
		return ActionShow, FoodRandom
	}

	// Short follow-up commands while Tamagotchi is already on screen (only specific pet verbs).
	if petActive {
		if containsAny(text, "как у него дела", "как у нее дела") {
			return ActionStatus, FoodRandom
		}
		if containsAny(text, "запусти салют", "покажи салют", "фейерверк") {
			return ActionFireworks, FoodRandom
		}
		if containsAny(text, "подари ему", "подари ей", "дай ему подарок", "дай ей подарок") {
			return ActionGift, FoodRandom
		}
		if containsAny(text, "позови друга", "позови дружка") {
			return ActionFriend, FoodRandom
		}
		if containsAny(text, "дай ему кофе", "дай ей кофе", "напои его", "напои ее") {
			return ActionCoffee, FoodRandom
		}
		if containsAny(text, "сделай сальто", "сделай трюк", "сделай кувырок") {
			return ActionFlip, FoodRandom
		}
		if containsAny(text, "пощекочи его", "пощекочи ее") {
			return ActionTickle, FoodRandom
		}
		if containsAny(text, "напугай его", "напугай ее") {
			return ActionScare, FoodRandom
		}
		if containsAny(text, "искупай его", "искупай ее", "помой его", "помой ее") {
			return ActionBath, FoodRandom
		}
		if containsAny(text, "поиграй с ним", "поиграй с ней", "кинь мяч", "дай мяч") {
			return ActionPlay, FoodRandom
		}
		if containsAny(text, "покорми его", "покорми ее", "дай ему поесть", "дай ей поесть") {
			return ActionFeed, parseRequestedFood(text)
		}
		if containsAny(text, "погладь его", "погладь ее") {
			return ActionPet, FoodRandom
		}
		if containsAny(text, "уложи его", "уложи ее", "пусть поспит") {
			return ActionSleep, FoodRandom
		}
	}
	return ActionNone, FoodRandom
}

func pauseNativeMedia(ctx context.Context, mediaBin string) error {
	if mediaBin == "" {
		mediaBin = defaultMediaBin
	}
	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return exec.CommandContext(callCtx, mediaBin, "dispatch", "pause").Run()
}

func runLogcatWatcher(ctx context.Context, bin string, logger *log.Logger, isActive func() bool, out chan<- VoiceEvent) {
	if bin == "" {
		bin = defaultLogcatBin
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

func streamLogcat(ctx context.Context, bin string, logger *log.Logger, isActive func() bool, out chan<- VoiceEvent) error {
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
		ev := parseLogcatLine(scanner.Text(), isActive())
		if ev.Kind == VoiceNone {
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
