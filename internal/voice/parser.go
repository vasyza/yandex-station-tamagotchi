package voice

import (
	"strings"

	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
)

type EventKind int

const (
	EventNone EventKind = iota
	EventAliceListening
	EventAliceBusy
	EventAliceIdle
	EventLedDirective
	EventPetCommand
	EventNativeAudioDirective
	EventNativeAudioPlaying
	EventNativeAudioStopped
)

type Event struct {
	Kind   EventKind
	Action pet.Action
	Food   pet.FoodKind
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

func ParseLogcatLine(line string, petActive bool) Event {
	if name, ok := parseRoutedDirective(line); ok {
		switch name {
		case "audio_play", "music_play", "radio_play":
			return Event{Kind: EventNativeAudioDirective}
		case "draw_led_screen", "draw_animation_directive":
			return Event{Kind: EventLedDirective}
		}
	}
	if strings.Contains(line, "[audio ") {
		if strings.Contains(line, "to GST_STATE_PLAYING") ||
			(strings.Contains(line, "switchUserState ") && strings.HasSuffix(strings.TrimSpace(line), "to PLAYING")) {
			return Event{Kind: EventNativeAudioPlaying}
		}
		if strings.Contains(line, "to GST_STATE_PAUSED") ||
			strings.Contains(line, "to GST_STATE_READY") ||
			strings.Contains(line, "to GST_STATE_NULL") ||
			strings.Contains(line, "switchUserState from PLAYING to ") {
			return Event{Kind: EventNativeAudioStopped}
		}
	}
	if strings.Contains(line, "onAliceStateChanged: LISTENING") {
		return Event{Kind: EventAliceListening}
	}
	if strings.Contains(line, "onAliceStateChanged: SPEAKING") {
		return Event{Kind: EventAliceBusy}
	}
	if strings.Contains(line, "onAliceStateChanged: IDLE") {
		return Event{Kind: EventAliceIdle}
	}
	if idx := strings.Index(line, "onAliceStateChanged: BUSY, recognizedPhrase='"); idx >= 0 {
		rest := line[idx+len("onAliceStateChanged: BUSY, recognizedPhrase='"):]
		if end := strings.IndexByte(rest, '\''); end > 0 {
			if act, food := ParsePetPhrase(rest[:end], petActive); act != pet.ActionNone {
				return Event{Kind: EventPetCommand, Action: act, Food: food}
			}
		}
		return Event{Kind: EventAliceBusy}
	}
	return Event{Kind: EventNone}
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

func parseRequestedFood(text string) pet.FoodKind {
	switch {
	case containsAny(text, "рыб"):
		return pet.FoodFish
	case containsAny(text, "торт", "пирож", "кекс"):
		return pet.FoodCake
	case containsAny(text, "конфет", "слад", "леденц"):
		return pet.FoodCandy
	case containsAny(text, "яблок"):
		return pet.FoodApple
	default:
		return pet.FoodRandom
	}
}

// ParsePetPhrase extracts a Tamagotchi command and optional food choice from a
// recognized Russian phrase without logging user utterances.
func ParsePetPhrase(raw string, petActive bool) (pet.Action, pet.FoodKind) {
	text := normalizePhrase(raw)
	if text == "" {
		return pet.ActionNone, pet.FoodRandom
	}
	hasPet := mentionsPet(text)

	if petActive && containsAny(text, "час") && containsAny(text, "покаж", "верн", "включ") && !containsAny(text, "котор", "скольк") {
		return pet.ActionHide, pet.FoodRandom
	}

	if hasPet {
		if containsAny(text, "снег", "шапк", "колпак", "новогод", "новый год", "зим") {
			if containsAny(text, "выключ", "убер", "убра", "сним", "снят", "отключ") {
				return pet.ActionFestiveOff, pet.FoodRandom
			}
			return pet.ActionFestiveOn, pet.FoodRandom
		}
		if containsAny(text, "убер", "убра", "выключ", "скро", "закро", "спряч", "проща", "уйди", "уход", "отключ", "хватит", "стоп") {
			return pet.ActionHide, pet.FoodRandom
		}
		if containsAny(text, "как дела", "статус", "состоян", "уровень", "здоров", "настроен", "чувству") {
			return pet.ActionStatus, pet.FoodRandom
		}
		if containsAny(text, "салют", "фейерверк") {
			return pet.ActionFireworks, pet.FoodRandom
		}
		if containsAny(text, "подар", "сюрприз", "коробк") {
			return pet.ActionGift, pet.FoodRandom
		}
		if containsAny(text, "друг", "дружк", "гост", "подруг") {
			return pet.ActionFriend, pet.FoodRandom
		}
		if containsAny(text, "кофе", "попит", "напиток", "энергетик", "чай", "чаю") {
			return pet.ActionCoffee, pet.FoodRandom
		}
		if containsAny(text, "сальто", "кувырок", "трюк", "переворот") {
			return pet.ActionFlip, pet.FoodRandom
		}
		if containsAny(text, "щекот", "щекоч", "пощекот", "пощекоч") {
			return pet.ActionTickle, pet.FoodRandom
		}
		if containsAny(text, "напуга", "испуга", "пуга", " бу") || strings.HasPrefix(text, "бу ") {
			return pet.ActionScare, pet.FoodRandom
		}
		if containsAny(text, "постуч", "стук", "стекл") {
			return pet.ActionKnock, pet.FoodRandom
		}
		if containsAny(text, "купа", "искупа", "помо", "мыт", "душ", "ванн", "почист") {
			return pet.ActionBath, pet.FoodRandom
		}
		if containsAny(text, "игра", "мяч", "покида") {
			return pet.ActionPlay, pet.FoodRandom
		}
		if containsAny(text, "танц", "потанц") {
			return pet.ActionDance, pet.FoodRandom
		}
		if containsAny(text, "корм", "поест", "еда", "еду", "еды", "яблок", "рыб", "торт", "пирож", "кекс", "конфет", "вкусняш", "кушат", "перекус", "угост") {
			return pet.ActionFeed, parseRequestedFood(text)
		}
		if containsAny(text, "глад", "почеш", "почеса", "любл", "молодец", "похвал", "прыг") {
			return pet.ActionPet, pet.FoodRandom
		}
		if containsAny(text, "спат", "улож", "баю", "спи", "отдохн", "сон", "дрем", "спокойн") {
			return pet.ActionSleep, pet.FoodRandom
		}
		return pet.ActionShow, pet.FoodRandom
	}

	if petActive {
		if containsAny(text, "как у него дела", "как у нее дела") {
			return pet.ActionStatus, pet.FoodRandom
		}
		if containsAny(text, "запусти салют", "покажи салют", "фейерверк") {
			return pet.ActionFireworks, pet.FoodRandom
		}
		if containsAny(text, "подари ему", "подари ей", "дай ему подарок", "дай ей подарок") {
			return pet.ActionGift, pet.FoodRandom
		}
		if containsAny(text, "позови друга", "позови дружка") {
			return pet.ActionFriend, pet.FoodRandom
		}
		if containsAny(text, "дай ему кофе", "дай ей кофе", "напои его", "напои ее") {
			return pet.ActionCoffee, pet.FoodRandom
		}
		if containsAny(text, "сделай сальто", "сделай трюк", "сделай кувырок") {
			return pet.ActionFlip, pet.FoodRandom
		}
		if containsAny(text, "пощекочи его", "пощекочи ее") {
			return pet.ActionTickle, pet.FoodRandom
		}
		if containsAny(text, "напугай его", "напугай ее") {
			return pet.ActionScare, pet.FoodRandom
		}
		if containsAny(text, "искупай его", "искупай ее", "помой его", "помой ее") {
			return pet.ActionBath, pet.FoodRandom
		}
		if containsAny(text, "поиграй с ним", "поиграй с ней", "кинь мяч", "дай мяч") {
			return pet.ActionPlay, pet.FoodRandom
		}
		if containsAny(text, "покорми его", "покорми ее", "дай ему поесть", "дай ей поесть") {
			return pet.ActionFeed, parseRequestedFood(text)
		}
		if containsAny(text, "погладь его", "погладь ее") {
			return pet.ActionPet, pet.FoodRandom
		}
		if containsAny(text, "уложи его", "уложи ее", "пусть поспит") {
			return pet.ActionSleep, pet.FoodRandom
		}
	}
	return pet.ActionNone, pet.FoodRandom
}
