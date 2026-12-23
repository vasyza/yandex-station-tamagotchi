package app

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/vasyza/yandex-station-tamagotchi/internal/fbgate"
	"github.com/vasyza/yandex-station-tamagotchi/internal/pet"
	"github.com/vasyza/yandex-station-tamagotchi/internal/weather"
)

func NewHTTPHandler(ctrl *Controller, gate fbgate.Gate, manualCh chan<- ManualCommand) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/cmd", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("a")))
		cmd, ok := parseManualCommand(raw)
		if !ok {
			http.Error(w, "unknown action", http.StatusBadRequest)
			return
		}
		select {
		case manualCh <- cmd:
			fmt.Fprintf(w, "ok action=%s\n", raw)
		default:
			http.Error(w, "busy", http.StatusServiceUnavailable)
		}
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		attached, blocked, allowed := gate.Stats()
		st := ctrl.Snapshot()
		fmt.Fprintf(w, "active=%t mode=%d stage=%s xp=%d hunger=%d clean=%d mood=%d listening=%t music=%t weather=%s festive=%t gate_attached=%t gate_blocked=%d gate_allowed=%d\n",
			st.Active, st.Mode, st.Stage, st.XP, st.Hunger, st.Clean, st.Mood, st.Listening, st.Music, st.Weather, st.Festive, attached, blocked, allowed)
	})
	return mux
}

func parseManualCommand(raw string) (ManualCommand, bool) {
	cmd := ManualCommand{Food: pet.FoodRandom}
	setW := func(wk weather.Kind) (ManualCommand, bool) {
		v := wk
		cmd.SetWeather = true
		cmd.WeatherOverride = &v
		return cmd, true
	}
	switch raw {
	case "show", "hatch", "wake":
		cmd.Action = pet.ActionShow
	case "feed", "eat":
		cmd.Action = pet.ActionFeed
	case "feed_apple":
		cmd.Action = pet.ActionFeed
		cmd.Food = pet.FoodApple
	case "feed_fish":
		cmd.Action = pet.ActionFeed
		cmd.Food = pet.FoodFish
	case "feed_cake":
		cmd.Action = pet.ActionFeed
		cmd.Food = pet.FoodCake
	case "feed_candy":
		cmd.Action = pet.ActionFeed
		cmd.Food = pet.FoodCandy
	case "pet", "happy":
		cmd.Action = pet.ActionPet
	case "play", "ball":
		cmd.Action = pet.ActionPlay
	case "bath", "shower":
		cmd.Action = pet.ActionBath
	case "dance", "music":
		cmd.Action = pet.ActionDance
	case "coffee":
		cmd.Action = pet.ActionCoffee
	case "flip", "trick":
		cmd.Action = pet.ActionFlip
	case "scare", "boo":
		cmd.Action = pet.ActionScare
	case "tickle":
		cmd.Action = pet.ActionTickle
	case "gift", "present":
		cmd.Action = pet.ActionGift
	case "fireworks", "salute":
		cmd.Action = pet.ActionFireworks
	case "friend", "buddy":
		cmd.Action = pet.ActionFriend
	case "status_view", "stats":
		cmd.Action = pet.ActionStatus
	case "knock":
		cmd.Action = pet.ActionKnock
	case "sleep":
		cmd.Action = pet.ActionSleep
	case "hide", "bye", "clock":
		cmd.Action = pet.ActionHide
	case "festive_on", "snow_on":
		cmd.Action = pet.ActionFestiveOn
	case "festive_off", "snow_off":
		cmd.Action = pet.ActionFestiveOff
	case "festive_auto":
		cmd.Action = pet.ActionFestiveAuto
	case "weather_sun":
		return setW(weather.Sun)
	case "weather_night":
		return setW(weather.Night)
	case "weather_cloudy":
		return setW(weather.Cloudy)
	case "weather_rain":
		return setW(weather.Rain)
	case "weather_snow":
		return setW(weather.Snow)
	case "weather_storm":
		return setW(weather.Storm)
	case "weather_auto":
		cmd.SetWeather = true
		cmd.WeatherOverride = nil
	default:
		return ManualCommand{}, false
	}
	return cmd, true
}
