package pet

import (
	"math"
	"math/rand"
	"time"

	"github.com/vasyza/yandex-station-tamagotchi/internal/display"
	"github.com/vasyza/yandex-station-tamagotchi/internal/weather"
)

type Mode int

const (
	ModeHidden Mode = iota
	ModeHatching
	ModeAlive
	ModeFeeding
	ModeHappy
	ModeSleep
	ModeBye
	ModeBathing
	ModePlaying
	ModeDancing
	ModeCoffee
	ModeFlip
	ModeScare
	ModeTickle
	ModeGift
	ModeFireworks
	ModeFriend
	ModeStatus
	ModeEvolve
)

type Action string

const (
	ActionNone        Action = ""
	ActionShow        Action = "show"
	ActionFeed        Action = "feed"
	ActionPet         Action = "pet"
	ActionPlay        Action = "play"
	ActionBath        Action = "bath"
	ActionDance       Action = "dance"
	ActionSleep       Action = "sleep"
	ActionHide        Action = "hide"
	ActionFestiveOn   Action = "festive_on"
	ActionFestiveOff  Action = "festive_off"
	ActionFestiveAuto Action = "festive_auto"
	ActionCoffee      Action = "coffee"
	ActionFlip        Action = "flip"
	ActionScare       Action = "scare"
	ActionTickle      Action = "tickle"
	ActionGift        Action = "gift"
	ActionFireworks   Action = "fireworks"
	ActionFriend      Action = "friend"
	ActionStatus      Action = "status"
	ActionKnock       Action = "knock"
)

type FoodKind int

const (
	FoodRandom FoodKind = iota
	FoodApple
	FoodFish
	FoodCake
	FoodCandy
)

type FestiveMode int

const (
	FestiveAuto FestiveMode = iota
	FestiveOn
	FestiveOff
)

type idleEventKind int

const (
	idleEventNone idleEventKind = iota
	idleEventButterfly
	idleEventYawn
	idleEventSneeze
	idleEventBubbles
	idleEventKnock
)

type particleKind int

const (
	partHeart particleKind = iota
	partMiniHeart
	partSparkle
	partZBig
	partZSmall
	partDot
	partNoteA
	partNoteB
	partBubbleSmall
	partBubbleBig
	partFirework
)

type particle struct {
	kind   particleKind
	x, y   float64
	vx, vy float64
	age    int
	maxAge int
}

type snowFlake struct {
	x, y  float64
	vy    float64
	phase float64
	lum   uint8
}

type rainDrop struct {
	x, y float64
	vy   float64
	lum  uint8
}

type Pet struct {
	mode       Mode
	rng        *rand.Rand
	tick       int
	modeTick   int
	x          float64 // pet left x in [1..13]
	yOffset    float64 // vertical jump offset (negative = up)
	facingLeft bool
	walkTarget float64
	walking    bool
	nextRoam   int
	blinkUntil int
	nextBlink  int
	hopTick    int
	lastFedAt  time.Time

	// Persistent care stats & evolution.
	bornAt            time.Time
	lastStatDecayAt   time.Time
	lastInteractionAt time.Time
	careXP            int
	stage             Stage
	hunger            float64
	cleanliness       float64
	mood              float64
	feedCount         int
	bathCount         int
	playCount         int
	petCount          int
	lastNewYearYear   int
	dirtyState        bool
	pendingEvolve     bool

	// Attentive listening overlay when Alice is summoned.
	listening      bool
	listeningUntil time.Time
	listenTick     int

	// Music dancing state (Yandex Music + AirPlay 2, or manual dance command).
	musicPlaying     bool
	manualDanceTicks int

	// Feeding sequence state (Apple, Fish, Cake, Candy).
	foodKind  FoodKind
	lastFood  FoodKind
	foodX     float64
	foodY     float64
	foodStage int // 0=falling, 1=walking to food, 2=eating, 3=celebrating
	foodBites int

	// Ball play physics state.
	ballX       float64
	ballY       float64
	ballVX      float64
	ballVY      float64
	playBounces int

	// Coffee zoomies / Gift / Fireworks / Buddy state.
	coffeeDir  float64
	giftX      float64
	giftY      float64
	giftPrize  int // 0=heart, 1=star, 2=cake
	friendX    float64
	fwRocketX  float64
	fwRocketY  float64
	fwTargetY  float64
	fwRocketOn bool

	// Autonomous random idle mini-scenarios (incl. close-up glass knock).
	idleEvent     idleEventKind
	lastIdleEvent idleEventKind
	idleEventTick int
	nextIdleEvent int
	butterflyX    float64
	butterflyY    float64
	butterflyDir  float64

	// Seasonal winter / New Year snowfall & Santa hat + live weather!
	festiveMode     FestiveMode
	liveWeather     weather.Kind
	weatherOverride *weather.Kind
	snow            [6]snowFlake
	rain            [10]rainDrop
	lightningTicks  int
	nextLightning   int

	particles []particle
}

func New(seed int64, now time.Time) *Pet {
	rng := rand.New(rand.NewSource(seed))
	p := &Pet{
		mode:              ModeHidden,
		rng:               rng,
		x:                 7,
		nextRoam:          20,
		nextBlink:         25,
		nextIdleEvent:     200,
		nextLightning:     70,
		lastFedAt:         now,
		bornAt:            now,
		lastStatDecayAt:   now,
		lastInteractionAt: now,
		hunger:            85,
		cleanliness:       90,
		mood:              85,
		stage:             StageBaby,
		festiveMode:       FestiveAuto,
	}
	p.initSnow()
	p.initRain()
	return p
}

func (p *Pet) initSnow() {
	for i := range p.snow {
		p.snow[i] = snowFlake{
			x:     float64((i*4 + p.rng.Intn(4)) % display.Width),
			y:     float64(p.rng.Intn(display.Height - 1)),
			vy:    0.09 + p.rng.Float64()*0.07,
			phase: p.rng.Float64() * 6.28,
			lum:   uint8(48 + p.rng.Intn(42)),
		}
	}
}

func (p *Pet) initRain() {
	for i := range p.rain {
		p.rain[i] = rainDrop{
			x:   float64((i*3 + p.rng.Intn(3)) % display.Width),
			y:   float64(p.rng.Intn(display.Height - 1)),
			vy:  0.85 + p.rng.Float64()*0.35,
			lum: uint8(55 + p.rng.Intn(55)),
		}
	}
}

func (p *Pet) RestoreState(st SaveState, now time.Time) {
	p.bornAt = st.BornAt
	p.lastStatDecayAt = st.LastUpdatedAt
	p.careXP = st.CareXP
	p.stage = stageForXP(st.CareXP)
	p.hunger = clampStat(st.Hunger)
	p.cleanliness = clampStat(st.Cleanliness)
	p.mood = clampStat(st.Mood)
	p.feedCount = st.FeedCount
	p.bathCount = st.BathCount
	p.playCount = st.PlayCount
	p.petCount = st.PetCount
	p.festiveMode = st.FestiveMode
	p.lastNewYearYear = st.LastNewYearYear
	p.decayStats(now)
}

func (p *Pet) ExportState(now time.Time) SaveState {
	p.decayStats(now)
	return SaveState{
		BornAt:          p.bornAt,
		LastUpdatedAt:   now,
		CareXP:          p.careXP,
		Hunger:          math.Round(p.hunger*10) / 10,
		Cleanliness:     math.Round(p.cleanliness*10) / 10,
		Mood:            math.Round(p.mood*10) / 10,
		FeedCount:       p.feedCount,
		BathCount:       p.bathCount,
		PlayCount:       p.playCount,
		PetCount:        p.petCount,
		FestiveMode:     p.festiveMode,
		LastNewYearYear: p.lastNewYearYear,
	}
}

func (p *Pet) ConsumeDirty() bool {
	if !p.dirtyState {
		return false
	}
	p.dirtyState = false
	return true
}

func (p *Pet) decayStats(now time.Time) {
	if p.lastStatDecayAt.IsZero() {
		p.lastStatDecayAt = now
		return
	}
	dt := now.Sub(p.lastStatDecayAt)
	if dt < 30*time.Second {
		return
	}
	hours := dt.Hours()
	if hours > 48 {
		hours = 48
	}
	// Gentle decay so pet stays fun and never feels punishing.
	p.hunger = clampStat(p.hunger - hours*4.0)
	p.cleanliness = clampStat(p.cleanliness - hours*2.5)
	p.mood = clampStat(p.mood - hours*3.0)
	p.lastStatDecayAt = now
}

func (p *Pet) gainCare(xp int, dHunger, dClean, dMood float64, now time.Time) bool {
	p.decayStats(now)
	p.lastInteractionAt = now
	p.careXP += xp
	p.hunger = clampStat(p.hunger + dHunger)
	p.cleanliness = clampStat(p.cleanliness + dClean)
	p.mood = clampStat(p.mood + dMood)
	p.dirtyState = true

	newStage := stageForXP(p.careXP)
	if newStage > p.stage {
		p.stage = newStage
		p.pendingEvolve = true
		return true
	}
	return false
}

func (p *Pet) Stage() Stage { return p.stage }
func (p *Pet) CareXP() int  { return p.careXP }
func (p *Pet) Stats() (hunger, clean, mood int) {
	return int(math.Round(p.hunger)), int(math.Round(p.cleanliness)), int(math.Round(p.mood))
}

func isFestiveDate(now time.Time) bool {
	m, d := now.Month(), now.Day()
	return (m == time.December && d >= 20) || (m == time.January && d <= 15)
}

func (p *Pet) IsFestive(now time.Time) bool {
	switch p.festiveMode {
	case FestiveOn:
		return true
	case FestiveOff:
		return false
	default:
		return isFestiveDate(now)
	}
}

func (p *Pet) SetLiveWeather(w weather.Kind) {
	p.liveWeather = w
}

func (p *Pet) SetWeatherOverride(w *weather.Kind) {
	p.weatherOverride = w
}

func (p *Pet) EffectiveWeather(now time.Time) weather.Kind {
	if p.weatherOverride != nil {
		return *p.weatherOverride
	}
	if p.liveWeather != weather.None {
		return p.liveWeather
	}
	if p.IsFestive(now) {
		return weather.Snow
	}
	return weather.None
}

func (p *Pet) Active() bool    { return p.mode != ModeHidden }
func (p *Pet) Mode() Mode      { return p.mode }
func (p *Pet) Listening() bool { return p.listening }

func (p *Pet) SetListening(on bool, now time.Time) {
	if on {
		p.listening = true
		p.listeningUntil = now.Add(8 * time.Second)
		p.listenTick = 0
		p.idleEvent = idleEventNone
		p.walking = false
	} else {
		p.listening = false
	}
}

func (p *Pet) SetMusicPlaying(on bool) {
	p.musicPlaying = on
}

func (p *Pet) Handle(action Action, now time.Time) {
	p.HandleFood(action, FoodRandom, now)
}

func (p *Pet) HandleFood(action Action, food FoodKind, now time.Time) {
	p.listening = false
	p.idleEvent = idleEventNone
	p.decayStats(now)

	switch action {
	case ActionShow:
		p.lastInteractionAt = now
		if p.mode == ModeHidden {
			p.mode = ModeHatching
			p.modeTick = 0
			p.x = 7
			p.yOffset = 0
			p.facingLeft = false
			p.walking = false
			p.particles = nil
			p.lastFedAt = now
			p.nextIdleEvent = p.tick + 180 + p.rng.Intn(140)
		} else {
			p.mode = ModeHappy
			p.modeTick = 0
			p.spawnHeart(p.x+3, 4)
		}

	case ActionFeed:
		p.lastFedAt = now
		p.feedCount++
		evolved := p.gainCare(2, 42, -3, 14, now)
		if p.mode == ModeHidden {
			p.x = 2
		}
		p.mode = ModeFeeding
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.foodKind = p.pickFood(food)
		p.lastFood = p.foodKind
		p.foodStage = 0
		p.foodBites = 0
		p.foodY = -3
		if p.x < 7 {
			p.foodX = 18
		} else {
			p.foodX = 2
		}
		if evolved {
			p.spawnSparkle(p.x+2, 2)
			p.spawnSparkle(p.x+8, 2)
		}

	case ActionPet:
		p.petCount++
		evolved := p.gainCare(1, 0, 0, 22, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		if evolved {
			p.startEvolve()
			return
		}
		p.mode = ModeHappy
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.spawnHeart(p.x+3, 3)
		p.spawnSparkle(p.x+1, 2)
		p.spawnSparkle(p.x+9, 2)

	case ActionPlay:
		p.playCount++
		p.gainCare(2, -5, -4, 28, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModePlaying
		p.modeTick = 0
		p.yOffset = 0
		p.hopTick = 0
		p.walking = false
		p.particles = nil
		p.playBounces = 0
		if p.x < 7 {
			p.ballX = 17
			p.ballVX = -0.35
		} else {
			p.ballX = 5
			p.ballVX = 0.35
		}
		p.ballY = -1
		p.ballVY = 0.15

	case ActionBath:
		p.bathCount++
		p.gainCare(2, 0, 100, 18, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeBathing
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil
		if p.x < 4 {
			p.x = 4
		}
		if p.x > 10 {
			p.x = 10
		}

	case ActionDance:
		p.gainCare(1, -2, 0, 18, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeDancing
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.manualDanceTicks = 64

	case ActionCoffee:
		p.gainCare(1, 15, 0, 24, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		if p.x < 4 {
			p.x = 4
		}
		if p.x > 10 {
			p.x = 10
		}
		p.mode = ModeCoffee
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil
		p.coffeeDir = 1

	case ActionFlip:
		p.gainCare(1, -2, 0, 22, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeFlip
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil

	case ActionScare:
		p.lastInteractionAt = now
		if p.mode == ModeHidden {
			p.x = 7
		}
		if p.x < 3 {
			p.x = 3
		}
		if p.x > 11 {
			p.x = 11
		}
		p.mode = ModeScare
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil

	case ActionTickle:
		p.petCount++
		evolved := p.gainCare(1, 0, 0, 26, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		if evolved {
			p.startEvolve()
			return
		}
		p.mode = ModeTickle
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil

	case ActionGift:
		p.gainCare(2, 20, 0, 30, now)
		if p.mode == ModeHidden {
			p.x = 2
		}
		p.mode = ModeGift
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil
		p.giftPrize = p.rng.Intn(3)
		if p.x < 7 {
			p.giftX = 16
		} else {
			p.giftX = 2
		}
		p.giftY = -5

	case ActionFireworks:
		p.gainCare(1, 0, 0, 26, now)
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeFireworks
		p.modeTick = 0
		p.x = 7
		p.yOffset = 0
		p.walking = false
		p.particles = nil
		p.fwRocketOn = false

	case ActionFriend:
		p.gainCare(2, 0, 0, 30, now)
		if p.mode == ModeHidden {
			p.x = 2
		}
		p.mode = ModeFriend
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil
		p.friendX = display.Width + 1

	case ActionStatus:
		p.lastInteractionAt = now
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeStatus
		p.modeTick = 0
		p.walking = false

	case ActionKnock:
		p.lastInteractionAt = now
		if p.mode == ModeHidden {
			p.mode = ModeAlive
			p.x = 7
		} else if p.mode != ModeAlive {
			p.mode = ModeAlive
		}
		p.idleEvent = idleEventKnock
		p.idleEventTick = 0
		p.walking = false

	case ActionSleep:
		p.lastInteractionAt = now
		if p.mode == ModeHidden {
			p.x = 7
		}
		p.mode = ModeSleep
		p.modeTick = 0
		p.yOffset = 0
		p.walking = false
		p.particles = nil

	case ActionHide:
		if p.mode != ModeHidden {
			p.mode = ModeBye
			p.modeTick = 0
			p.yOffset = 0
			p.walking = false
			p.particles = nil
			if p.x > 11 {
				p.x = 11
			}
			if p.x < 1 {
				p.x = 1
			}
		}

	case ActionFestiveOn:
		p.festiveMode = FestiveOn
		p.dirtyState = true
		if p.mode == ModeHidden {
			p.mode = ModeHatching
			p.modeTick = 0
			p.x = 7
			p.lastFedAt = now
		} else {
			p.spawnSparkle(p.x+2, 2)
			p.spawnSparkle(p.x+8, 2)
		}

	case ActionFestiveOff:
		p.festiveMode = FestiveOff
		p.dirtyState = true

	case ActionFestiveAuto:
		p.festiveMode = FestiveAuto
		p.dirtyState = true
	}
}

func (p *Pet) startEvolve() {
	p.mode = ModeEvolve
	p.modeTick = 0
	p.yOffset = 0
	p.walking = false
	p.particles = nil
}

func (p *Pet) pickFood(req FoodKind) FoodKind {
	if req != FoodRandom {
		return req
	}
	choices := []FoodKind{FoodApple, FoodFish, FoodCake, FoodCandy}
	pick := choices[p.rng.Intn(len(choices))]
	if pick == p.lastFood {
		pick = choices[int(pick)%len(choices)]
	}
	return pick
}

func (p *Pet) spawnHeart(x, y float64) {
	p.particles = append(p.particles, particle{
		kind: partHeart, x: x, y: y, vx: 0, vy: -0.22, maxAge: 22,
	})
}

func (p *Pet) spawnMiniHeart(x, y float64) {
	p.particles = append(p.particles, particle{
		kind: partMiniHeart, x: x, y: y, vx: (p.rng.Float64() - 0.5) * 0.15, vy: -0.24, maxAge: 18,
	})
}

func (p *Pet) spawnSparkle(x, y float64) {
	p.particles = append(p.particles, particle{
		kind: partSparkle, x: x, y: y, vx: 0, vy: -0.1, maxAge: 14,
	})
}

func (p *Pet) spawnCrumb(x, y float64) {
	p.particles = append(p.particles, particle{
		kind:   partDot,
		x:      x,
		y:      y,
		vx:     (p.rng.Float64() - 0.5) * 0.9,
		vy:     -0.6 - p.rng.Float64()*0.4,
		maxAge: 10,
	})
}

func (p *Pet) spawnSplash(x, y, vx float64) {
	p.particles = append(p.particles, particle{
		kind:   partDot,
		x:      x,
		y:      y,
		vx:     vx,
		vy:     -0.55 - p.rng.Float64()*0.35,
		maxAge: 12,
	})
}

func (p *Pet) spawnBubble(x, y float64, big bool) {
	kind := partBubbleSmall
	if big {
		kind = partBubbleBig
	}
	p.particles = append(p.particles, particle{
		kind:   kind,
		x:      x,
		y:      y,
		vx:     (p.rng.Float64() - 0.5) * 0.18,
		vy:     -0.26 - p.rng.Float64()*0.1,
		maxAge: 24 + p.rng.Intn(10),
	})
}

func (p *Pet) spawnMusicNote(x, y float64, beamed bool) {
	kind := partNoteA
	if beamed {
		kind = partNoteB
	}
	p.particles = append(p.particles, particle{
		kind:   kind,
		x:      x,
		y:      y,
		vx:     (p.rng.Float64() - 0.5) * 0.16,
		vy:     -0.25,
		maxAge: 24,
	})
}

func (p *Pet) spawnFireworkBurst(cx, cy float64) {
	const rays = 10
	for i := 0; i < rays; i++ {
		ang := float64(i) * (2 * math.Pi / rays)
		spd := 0.45 + p.rng.Float64()*0.35
		p.particles = append(p.particles, particle{
			kind:   partFirework,
			x:      cx,
			y:      cy,
			vx:     math.Cos(ang) * spd,
			vy:     math.Sin(ang) * spd * 0.85,
			maxAge: 15 + p.rng.Intn(7),
		})
	}
	p.spawnSparkle(cx-1, cy-1)
}

// Step advances the simulation by one frame (~12 FPS) and returns the rendered 25x16 display.Frame.
func (p *Pet) Step(now time.Time) display.Frame {
	p.tick++
	p.modeTick++
	p.decayStats(now)
	p.updateParticles()

	// Automatic midnight fireworks on January 1 at 00:00!
	if p.Active() && now.Month() == time.January && now.Day() == 1 && now.Hour() == 0 && now.Minute() == 0 && p.lastNewYearYear != now.Year() {
		p.lastNewYearYear = now.Year()
		p.dirtyState = true
		p.mode = ModeFireworks
		p.modeTick = 0
		p.x = 7
		p.fwRocketOn = false
	}

	festive := p.IsFestive(now)
	weather := p.EffectiveWeather(now)
	if p.mode != ModeHidden {
		p.updateWeather(weather, festive)
	}

	if p.listening && !p.listeningUntil.IsZero() && now.After(p.listeningUntil) {
		p.listening = false
	}

	if p.listening && (p.mode == ModeAlive || p.mode == ModeDancing || p.mode == ModeSleep) {
		return p.stepListening(weather, festive)
	}

	switch p.mode {
	case ModeHidden:
		return display.Frame{}
	case ModeHatching:
		return p.stepHatching(weather, festive)
	case ModeAlive:
		return p.stepAlive(now, weather, festive)
	case ModeFeeding:
		return p.stepFeeding(weather, festive)
	case ModeHappy:
		return p.stepHappy(weather, festive)
	case ModeSleep:
		return p.stepSleep(weather, festive)
	case ModeBye:
		return p.stepBye(weather, festive)
	case ModeBathing:
		return p.stepBathing(now, weather, festive)
	case ModePlaying:
		return p.stepPlaying(weather, festive)
	case ModeDancing:
		return p.stepDancing(now, weather, festive)
	case ModeCoffee:
		return p.stepCoffee(weather, festive)
	case ModeFlip:
		return p.stepFlip(weather, festive)
	case ModeScare:
		return p.stepScare(weather, festive)
	case ModeTickle:
		return p.stepTickle(weather, festive)
	case ModeGift:
		return p.stepGift(weather, festive)
	case ModeFireworks:
		return p.stepFireworks(festive)
	case ModeFriend:
		return p.stepFriend(weather, festive)
	case ModeStatus:
		return p.stepStatus(now)
	case ModeEvolve:
		return p.stepEvolve(festive)
	default:
		return display.Frame{}
	}
}

func (p *Pet) updateWeather(w weather.Kind, festive bool) {
	if w == weather.Snow || festive {
		p.updateSnow()
	}
	if w == weather.Rain || w == weather.Storm {
		for i := range p.rain {
			p.rain[i].y += p.rain[i].vy
			p.rain[i].x -= 0.18
			if p.rain[i].y >= float64(display.Height-1) {
				p.rain[i].y = 0
				p.rain[i].x = float64(p.rng.Intn(display.Width))
			}
			if p.rain[i].x < 0 {
				p.rain[i].x += display.Width
			}
		}
	}
	if w == weather.Storm {
		if p.lightningTicks > 0 {
			p.lightningTicks--
		} else if p.tick >= p.nextLightning {
			p.lightningTicks = 3
			p.nextLightning = p.tick + 90 + p.rng.Intn(110)
		}
	} else {
		p.lightningTicks = 0
	}
}

func (p *Pet) updateSnow() {
	for i := range p.snow {
		p.snow[i].y += p.snow[i].vy
		p.snow[i].x += 0.05 * math.Sin(float64(p.tick)*0.12+p.snow[i].phase)
		if p.snow[i].y >= float64(display.Height-1) {
			p.snow[i].y = 0
			p.snow[i].x = float64(p.rng.Intn(display.Width))
		}
		if p.snow[i].x < 0 {
			p.snow[i].x += display.Width
		}
		if p.snow[i].x >= display.Width {
			p.snow[i].x -= display.Width
		}
	}
}

func (p *Pet) drawWeatherBG(f *display.Frame, w weather.Kind, festive bool) {
	switch w {
	case weather.Storm:
		if p.lightningTicks > 0 {
			// Crisp zig-zag lightning bolt in upper corner + soft sky flash!
			boltX := 19
			if p.lightningTicks == 2 {
				display.SetPixel(f, boltX, 0, 255)
				display.SetPixel(f, boltX-1, 1, 255)
				display.SetPixel(f, boltX, 2, 255)
				display.SetPixel(f, boltX-1, 3, 255)
				display.SetPixel(f, boltX-2, 4, 210)
			} else {
				display.SetPixel(f, boltX, 0, 140)
				display.SetPixel(f, boltX-1, 1, 140)
				display.SetPixel(f, boltX, 2, 120)
			}
		}
		for _, r := range p.rain {
			x, y := int(math.Round(r.x)), int(math.Round(r.y))
			display.SetPixel(f, x, y, r.lum)
			display.SetPixel(f, x, y-1, r.lum/2)
		}
	case weather.Rain:
		for _, r := range p.rain {
			x, y := int(math.Round(r.x)), int(math.Round(r.y))
			display.SetPixel(f, x, y, r.lum)
			display.SetPixel(f, x, y-1, r.lum/2)
		}
	case weather.Sun:
		if (p.tick/8)%2 == 0 {
			display.DrawSprite(f, 20, 0, spriteSunA, false, 0.85)
		} else {
			display.DrawSprite(f, 20, 0, spriteSunB, false, 0.85)
		}
		if festive {
			p.drawSnow(f)
		}
	case weather.Night:
		display.DrawSprite(f, 20, 0, spriteMoon, false, 0.9)
		// Subtle twinkling stars in upper left sky!
		if (p.tick/7)%2 == 0 {
			display.SetPixel(f, 3, 1, 80)
			display.SetPixel(f, 11, 2, 45)
		} else {
			display.SetPixel(f, 3, 1, 40)
			display.SetPixel(f, 11, 2, 90)
		}
		if festive {
			p.drawSnow(f)
		}
	case weather.Cloudy:
		cx := ((p.tick / 18) % (display.Width + 7)) - 7
		display.DrawSprite(f, cx, 0, spriteCloud, false, 0.9)
		if festive {
			p.drawSnow(f)
		}
	case weather.Snow:
		p.drawSnow(f)
	default:
		if festive {
			p.drawSnow(f)
		}
	}
}

func (p *Pet) drawSnow(f *display.Frame) {
	for _, s := range p.snow {
		x := int(math.Round(s.x))
		y := int(math.Round(s.y))
		display.SetPixel(f, x, y, s.lum)
	}
}

// drawHeadwear renders weather/seasonal/evolution headwear cleanly without overlaps:
// Umbrella (rain/storm) > Santa hat (holiday) > Royal crown (stage 3), plus sunny shades!
func (p *Pet) drawHeadwear(f *display.Frame, ix, iy int, flipX bool, w weather.Kind, festive bool, allowUmbrella, allowShades bool) {
	isBaby := p.stage == StageBaby
	if allowUmbrella && (w == weather.Rain || w == weather.Storm) {
		ux := ix
		if isBaby {
			ux = ix - 1
		}
		display.DrawSprite(f, ux, iy-5, spriteUmbrella, false, 1.0)
	} else if festive {
		hx := ix + 2
		if isBaby {
			hx = ix + 1
		}
		display.DrawSprite(f, hx, iy-3, spriteSantaHat, flipX, 1.0)
	} else if p.stage == StageRoyal {
		display.DrawSprite(f, ix+3, iy-2, spriteCrown, false, 1.0)
	}
	if allowShades && w == weather.Sun && !isBaby {
		display.DrawSprite(f, ix+1, iy+2, spriteSunglasses, false, 1.0)
	}
}

func (p *Pet) updateParticles() {
	n := 0
	var popped []particle
	for _, pt := range p.particles {
		pt.age++
		if pt.age >= pt.maxAge {
			if pt.kind == partBubbleBig || pt.kind == partBubbleSmall {
				popped = append(popped, particle{
					kind: partSparkle, x: pt.x, y: pt.y, maxAge: 6,
				})
			}
			continue
		}
		pt.x += pt.vx
		pt.y += pt.vy
		if pt.kind == partDot {
			pt.vy += 0.14
		} else if pt.kind == partFirework {
			pt.vx *= 0.94
			pt.vy = pt.vy*0.94 + 0.055
		}
		p.particles[n] = pt
		n++
	}
	p.particles = p.particles[:n]
	if len(popped) > 0 && len(p.particles) < 28 {
		p.particles = append(p.particles, popped...)
	}
}

func (p *Pet) drawParticles(f *display.Frame) {
	for _, pt := range p.particles {
		life := 1.0 - float64(pt.age)/float64(pt.maxAge)
		scale := math.Min(1.0, life*1.6)
		x, y := int(math.Round(pt.x)), int(math.Round(pt.y))
		switch pt.kind {
		case partHeart:
			display.DrawSprite(f, x, y, spriteHeart, false, scale)
		case partMiniHeart:
			display.DrawSprite(f, x, y, spriteMiniHeart, false, scale)
		case partSparkle:
			display.DrawSprite(f, x, y, spriteSparkle, false, scale)
		case partZBig:
			display.DrawSprite(f, x, y, spriteZBig, false, scale)
		case partZSmall:
			display.DrawSprite(f, x, y, spriteZSmall, false, scale)
		case partNoteA:
			display.DrawSprite(f, x, y, spriteNoteA, false, scale)
		case partNoteB:
			display.DrawSprite(f, x, y, spriteNoteB, false, scale)
		case partBubbleSmall:
			display.DrawSprite(f, x, y, spriteBubbleSmall, false, scale)
		case partBubbleBig:
			display.DrawSprite(f, x, y, spriteBubbleBig, false, scale)
		case partDot:
			display.SetPixel(f, x, y, display.ScaleBrightness(220, scale))
		case partFirework:
			display.SetPixel(f, x, y, display.ScaleBrightness(255, scale))
		}
	}
}

func drawGround(f *display.Frame) {
	for x := 0; x < display.Width; x++ {
		if x%2 == 0 {
			f[15][x] = 42
		} else {
			f[15][x] = 18
		}
	}
}

func drawEqualizerGround(f *display.Frame, tick int) {
	for x := 0; x < display.Width; x++ {
		wave := 0.5 + 0.5*math.Sin(float64(tick)*0.55+float64(x)*0.75)
		f[15][x] = uint8(24 + wave*110)
	}
}

func (p *Pet) stepListening(w weather.Kind, festive bool) display.Frame {
	p.listenTick++
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	if ix < 1 {
		ix = 1
	}
	if ix > 13 {
		ix = 13
	}
	iy := 6
	if (p.listenTick/6)%2 == 0 {
		display.DrawSprite(&f, ix, iy, spriteListenA, false, 1.0)
	} else {
		display.DrawSprite(&f, ix, iy, spriteListenB, false, 1.0)
	}
	p.drawHeadwear(&f, ix, iy, false, w, festive, false, false)

	qx := ix + 11
	if qx > display.Width-4 {
		qx = ix - 4
	}
	if qx < 0 {
		qx = 0
	}
	qy := 1
	if (p.listenTick/4)%2 == 1 {
		qy = 0
	}
	display.DrawSprite(&f, qx, qy, spriteQuestion, false, 1.0)
	p.drawParticles(&f)
	return f
}

func (p *Pet) stepHatching(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)
	cx := 8
	switch {
	case p.modeTick < 8:
		display.DrawSprite(&f, cx, 6, spriteEgg, false, 1.0)
	case p.modeTick < 14:
		dx := -1
		if (p.modeTick/2)%2 == 0 {
			dx = 1
		}
		display.DrawSprite(&f, cx+dx, 6, spriteEgg, false, 1.0)
	case p.modeTick < 22:
		dx := 0
		if p.modeTick%2 == 0 {
			dx = 1
		}
		display.DrawSprite(&f, cx+dx, 6, spriteEggCrack, false, 1.0)
	case p.modeTick < 28:
		if p.modeTick == 22 {
			p.spawnSparkle(5, 3)
			p.spawnSparkle(17, 3)
			p.spawnHeart(10, 2)
		}
		off := p.modeTick - 22
		fade := math.Max(0, 1.0-float64(off)/6.0)
		if p.stage == StageBaby {
			display.DrawSprite(&f, 8, 9-off/2, spriteBabyHappy, false, 1.0)
		} else {
			display.DrawSprite(&f, 7, 7-off/2, spriteHappyA, false, 1.0)
		}
		display.DrawSprite(&f, cx-off, 3-off, spriteShellTop, false, fade)
		display.DrawSprite(&f, cx+off, 12, spriteShellBottom, false, fade)
	default:
		p.mode = ModeHappy
		p.modeTick = 0
		return p.stepHappy(w, festive)
	}
	p.drawParticles(&f)
	return f
}

func (p *Pet) startRandomIdleEvent(now time.Time) {
	// Include close-up glass knock more often if user hasn't interacted for >15m.
	choices := []idleEventKind{
		idleEventButterfly,
		idleEventYawn,
		idleEventSneeze,
		idleEventBubbles,
		idleEventKnock,
	}
	var ev idleEventKind
	if now.Sub(p.lastInteractionAt) > 15*time.Minute && p.lastIdleEvent != idleEventKnock && p.rng.Intn(2) == 0 {
		ev = idleEventKnock
	} else {
		ev = choices[p.rng.Intn(len(choices))]
		if ev == p.lastIdleEvent {
			ev = choices[int(ev)%len(choices)]
		}
	}
	p.idleEvent = ev
	p.lastIdleEvent = ev
	p.idleEventTick = 0
	p.walking = false
	p.yOffset = 0
	p.nextIdleEvent = p.tick + 260 + p.rng.Intn(200) // ~22..38s

	if ev == idleEventButterfly {
		if p.rng.Intn(2) == 0 {
			p.butterflyX = -2
			p.butterflyDir = 1
		} else {
			p.butterflyX = display.Width + 1
			p.butterflyDir = -1
		}
		p.butterflyY = 2.5
	}
}

func (p *Pet) stepIdleEvent(w weather.Kind, festive bool) (display.Frame, bool) {
	p.idleEventTick++
	var f display.Frame

	if p.idleEvent == idleEventKnock {
		// Smiling close-up face on left (x=0..16), bright paw tapping twice on dark glass (x=18..24)
		// with unmistakable expanding ripple rings around the tap!
		drawKnockRipple := func(age int) {
			switch age {
			case 0, 1:
				display.SetPixel(&f, 18, 5, 255)
				display.SetPixel(&f, 23, 5, 255)
				display.SetPixel(&f, 18, 10, 255)
				display.SetPixel(&f, 23, 10, 255)
			case 2, 3:
				display.SetPixel(&f, 20, 4, 180)
				display.SetPixel(&f, 21, 4, 180)
				display.SetPixel(&f, 17, 7, 180)
				display.SetPixel(&f, 17, 8, 180)
				display.SetPixel(&f, 24, 7, 180)
				display.SetPixel(&f, 24, 8, 180)
				display.SetPixel(&f, 20, 11, 180)
				display.SetPixel(&f, 21, 11, 180)
			case 4, 5:
				display.SetPixel(&f, 20, 3, 85)
				display.SetPixel(&f, 21, 3, 85)
				display.SetPixel(&f, 17, 6, 85)
				display.SetPixel(&f, 24, 6, 85)
				display.SetPixel(&f, 17, 9, 85)
				display.SetPixel(&f, 24, 9, 85)
				display.SetPixel(&f, 20, 12, 85)
				display.SetPixel(&f, 21, 12, 85)
			}
		}

		// Two crisp knocks starting at tick 10 and tick 26.
		t := p.idleEventTick
		knockAge := -1
		if t >= 10 && t < 18 {
			knockAge = t - 10
		} else if t >= 26 && t < 34 {
			knockAge = t - 26
		}

		faceY := 0
		if knockAge == 0 || knockAge == 1 {
			faceY = 1 // playful tiny jolt on glass tap!
		}
		blink := (t >= 20 && t <= 23) || (t >= 38 && t <= 41)
		if blink {
			display.DrawSprite(&f, 0, faceY, spriteCloseupBlink, false, 1.0)
		} else {
			display.DrawSprite(&f, 0, faceY, spriteCloseupOpen, false, 1.0)
		}

		// Paw lifts from resting position (y=11) up onto the glass (y=6) for each knock.
		pawY := 11
		switch {
		case knockAge >= 0 && knockAge <= 3:
			pawY = 6
		case knockAge == 4 || knockAge == 5:
			pawY = 8
		case t == 9 || t == 25:
			pawY = 8
		}
		display.DrawSprite(&f, 19, pawY, spritePaw, false, 1.0)
		if knockAge >= 0 {
			drawKnockRipple(knockAge)
		}

		if t >= 46 {
			p.idleEvent = idleEventNone
			p.nextRoam = p.tick + 24
		}
		return f, true
	}

	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	switch p.idleEvent {
	case idleEventButterfly:
		p.butterflyX += p.butterflyDir * 0.48
		p.butterflyY = 2.4 + 1.4*math.Sin(float64(p.idleEventTick)*0.32)
		targetX := p.butterflyX - 4
		if targetX < 1 {
			targetX = 1
		}
		if targetX > 13 {
			targetX = 13
		}
		dx := targetX - p.x
		if math.Abs(dx) > 0.55 {
			if dx > 0 {
				p.x += 0.55
				p.facingLeft = false
			} else {
				p.x -= 0.55
				p.facingLeft = true
			}
		}
		if p.idleEventTick == 18 || p.idleEventTick == 36 {
			p.hopTick = 6
		}
		yOff := 0
		if p.hopTick > 0 {
			p.hopTick--
			if p.hopTick > 3 {
				yOff = -2
			} else {
				yOff = -1
			}
		}
		ix := int(math.Round(p.x))
		iy := 7 + yOff
		if yOff < 0 {
			display.DrawSprite(&f, ix, iy, spriteHappyA, false, 1.0)
		} else if (p.tick/3)%2 == 0 {
			display.DrawSprite(&f, ix, iy, spriteWalkA, p.facingLeft, 1.0)
		} else {
			display.DrawSprite(&f, ix, iy-1, spriteWalkB, p.facingLeft, 1.0)
		}
		p.drawHeadwear(&f, ix, iy, p.facingLeft, w, festive, false, true)
		bx, by := int(math.Round(p.butterflyX)), int(math.Round(p.butterflyY))
		if (p.idleEventTick/2)%2 == 0 {
			display.DrawSprite(&f, bx, by, spriteButterflyA, false, 1.0)
		} else {
			display.DrawSprite(&f, bx, by, spriteButterflyB, false, 1.0)
		}
		p.drawParticles(&f)
		if p.idleEventTick >= 56 || (p.butterflyDir > 0 && p.butterflyX > display.Width+2) || (p.butterflyDir < 0 && p.butterflyX < -4) {
			p.idleEvent = idleEventNone
			p.nextRoam = p.tick + 24
		}
		return f, true

	case idleEventYawn:
		ix := int(math.Round(p.x))
		iy := 7
		if p.idleEventTick < 5 || p.idleEventTick > 21 {
			display.DrawSprite(&f, ix, iy, spriteBlink, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, iy, spriteYawn, false, 1.0)
		}
		p.drawHeadwear(&f, ix, iy, false, w, festive, true, false)
		p.drawParticles(&f)
		if p.idleEventTick >= 26 {
			p.idleEvent = idleEventNone
			p.nextRoam = p.tick + 20
		}
		return f, true

	case idleEventSneeze:
		ix := int(math.Round(p.x))
		iy := 7
		switch {
		case p.idleEventTick < 10:
			display.DrawSprite(&f, ix, iy, spriteScrunch, false, 1.0)
		case p.idleEventTick == 10:
			dir := 1.0
			puffX := p.x + 10
			if p.facingLeft {
				dir = -1.0
				puffX = p.x
			}
			p.spawnSplash(puffX, 10, dir*0.95)
			p.spawnSplash(puffX, 11, dir*0.75)
			p.spawnSplash(puffX, 9, dir*0.6)
			display.DrawSprite(&f, ix-int(dir), iy-1, spriteHappyB, false, 1.0)
		case p.idleEventTick < 16:
			display.DrawSprite(&f, ix, iy, spriteBlink, false, 1.0)
		default:
			display.DrawSprite(&f, ix, iy, spriteIdle, false, 1.0)
		}
		p.drawHeadwear(&f, ix, iy, false, w, festive, false, false)
		p.drawParticles(&f)
		if p.idleEventTick >= 24 {
			p.idleEvent = idleEventNone
			p.nextRoam = p.tick + 20
		}
		return f, true

	case idleEventBubbles:
		ix := int(math.Round(p.x))
		iy := 7
		if p.idleEventTick == 4 || p.idleEventTick == 14 || p.idleEventTick == 24 {
			bx := p.x + 8
			if p.facingLeft {
				bx = p.x + 1
			}
			p.spawnBubble(bx, 6, p.idleEventTick == 14)
		}
		if p.idleEventTick%10 < 4 {
			display.DrawSprite(&f, ix, iy, spriteHappyB, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, iy, spriteIdle, false, 1.0)
		}
		p.drawHeadwear(&f, ix, iy, false, w, festive, true, true)
		p.drawParticles(&f)
		if p.idleEventTick >= 38 {
			p.idleEvent = idleEventNone
			p.nextRoam = p.tick + 20
		}
		return f, true
	}
	return f, false
}

func (p *Pet) stepAlive(now time.Time, w weather.Kind, festive bool) display.Frame {
	if p.pendingEvolve {
		p.pendingEvolve = false
		p.startEvolve()
		return p.stepEvolve(festive)
	}
	if p.musicPlaying {
		p.mode = ModeDancing
		p.modeTick = 0
		p.idleEvent = idleEventNone
		p.walking = false
		return p.stepDancing(now, w, festive)
	}

	if p.idleEvent != idleEventNone {
		if f, ok := p.stepIdleEvent(w, festive); ok {
			return f
		}
	}

	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	if p.hopTick > 0 {
		p.hopTick--
		if p.hopTick > 4 {
			p.yOffset = -2
		} else if p.hopTick > 1 {
			p.yOffset = -1
		} else {
			p.yOffset = 0
		}
	} else {
		p.yOffset = 0
	}

	if p.walking {
		dx := p.walkTarget - p.x
		if math.Abs(dx) <= 0.45 {
			p.x = p.walkTarget
			p.walking = false
			p.nextRoam = p.tick + 24 + p.rng.Intn(48)
			if p.rng.Intn(4) == 0 {
				p.hopTick = 7
				p.spawnMiniHeart(p.x+4, 3)
			}
		} else {
			if dx > 0 {
				p.x += 0.45
				p.facingLeft = false
			} else {
				p.x -= 0.45
				p.facingLeft = true
			}
		}
	} else if p.tick >= p.nextIdleEvent && p.hopTick == 0 {
		p.startRandomIdleEvent(now)
		if f2, ok := p.stepIdleEvent(w, festive); ok {
			return f2
		}
	} else if p.tick >= p.nextRoam {
		target := float64(1 + p.rng.Intn(13))
		if math.Abs(target-p.x) < 2 {
			if p.x > 7 {
				target = 2
			} else {
				target = 12
			}
		}
		p.walkTarget = target
		p.walking = true
	}

	if p.tick >= p.nextBlink {
		p.blinkUntil = p.tick + 3
		p.nextBlink = p.tick + 30 + p.rng.Intn(50)
	}

	hungry := p.hunger < 30 || now.Sub(p.lastFedAt) > 25*time.Minute
	ix := int(math.Round(p.x))

	// Cute flinch during storm lightning flash!
	if p.lightningTicks > 0 {
		display.DrawSprite(&f, ix, 6, spriteScared, false, 1.0)
		p.drawParticles(&f)
		return f
	}

	if p.stage == StageBaby {
		iy := 9 + int(math.Round(p.yOffset))
		hatY := iy
		if p.walking {
			if (p.tick/3)%2 == 0 {
				display.DrawSprite(&f, ix+1, iy, spriteBabyWalkA, p.facingLeft, 1.0)
			} else {
				hatY = iy - 1
				display.DrawSprite(&f, ix+1, iy-1, spriteBabyWalkB, p.facingLeft, 1.0)
			}
		} else if p.hopTick > 2 {
			display.DrawSprite(&f, ix+1, iy, spriteBabyHappy, false, 1.0)
		} else if p.tick < p.blinkUntil {
			display.DrawSprite(&f, ix+1, iy, spriteBabyBlink, false, 1.0)
		} else {
			display.DrawSprite(&f, ix+1, iy, spriteBabyIdle, false, 1.0)
		}
		p.drawHeadwear(&f, ix+1, hatY, p.walking && p.facingLeft, w, festive, true, false)
	} else {
		iy := 7 + int(math.Round(p.yOffset))
		hatY := iy
		allowShades := true
		if p.walking {
			allowShades = false
			if (p.tick/3)%2 == 0 {
				display.DrawSprite(&f, ix, iy, spriteWalkA, p.facingLeft, 1.0)
			} else {
				hatY = iy - 1
				display.DrawSprite(&f, ix, iy-1, spriteWalkB, p.facingLeft, 1.0)
			}
		} else if p.hopTick > 2 {
			allowShades = false
			display.DrawSprite(&f, ix, iy, spriteHappyA, false, 1.0)
		} else if p.tick < p.blinkUntil {
			allowShades = false
			display.DrawSprite(&f, ix, iy, spriteBlink, false, 1.0)
		} else if hungry {
			display.DrawSprite(&f, ix, iy, spriteHungry, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, iy, spriteIdle, false, 1.0)
		}
		p.drawHeadwear(&f, ix, hatY, p.walking && p.facingLeft, w, festive, true, allowShades)
	}

	if hungry && w != weather.Sun && w != weather.Night {
		pulse := 0.45 + 0.55*math.Abs(math.Sin(float64(p.tick)*0.15))
		display.DrawSprite(&f, 20, 0, spriteFoodFull, false, pulse)
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) drawFood(f *display.Frame, x, y, bites int) {
	var rows []string
	switch p.foodKind {
	case FoodFish:
		switch bites {
		case 0:
			rows = spriteFishFull
		case 1:
			rows = spriteFishHalf
		default:
			rows = spriteFishTiny
		}
	case FoodCake:
		switch bites {
		case 0:
			rows = spriteCakeFull
		case 1:
			rows = spriteCakeHalf
		default:
			rows = spriteCakeTiny
		}
	case FoodCandy:
		y++
		switch bites {
		case 0:
			rows = spriteCandyFull
		case 1:
			rows = spriteCandyHalf
		default:
			rows = spriteCandyTiny
		}
	default:
		switch bites {
		case 0:
			rows = spriteFoodFull
		case 1:
			rows = spriteFoodHalf
		default:
			rows = spriteFoodTiny
		}
	}
	display.DrawSprite(f, x, y, rows, false, 1.0)
	if p.foodKind == FoodCake && bites == 0 && p.tick%4 < 2 {
		display.SetPixel(f, x+2, y, 160)
	}
}

func (p *Pet) stepFeeding(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	switch p.foodStage {
	case 0:
		p.foodY += 0.9
		if p.foodY >= 10 {
			p.foodY = 10
			p.foodStage = 1
		}
		p.facingLeft = p.foodX < p.x
		ix := int(math.Round(p.x))
		display.DrawSprite(&f, ix, 7, spriteIdle, false, 1.0)
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)
		p.drawFood(&f, int(math.Round(p.foodX)), int(math.Round(p.foodY)), 0)

	case 1:
		var desiredX float64
		if p.foodX > p.x {
			desiredX = p.foodX - 10
			p.facingLeft = false
		} else {
			desiredX = p.foodX + 4
			p.facingLeft = true
		}
		if desiredX < 1 {
			desiredX = 1
		}
		if desiredX > 13 {
			desiredX = 13
		}
		dx := desiredX - p.x
		if math.Abs(dx) <= 0.7 {
			p.x = desiredX
			p.foodStage = 2
			p.modeTick = 0
		} else if dx > 0 {
			p.x += 0.7
		} else {
			p.x -= 0.7
		}
		ix := int(math.Round(p.x))
		hatY := 7
		if (p.tick/2)%2 == 0 {
			display.DrawSprite(&f, ix, 7, spriteWalkA, p.facingLeft, 1.0)
		} else {
			hatY = 6
			display.DrawSprite(&f, ix, 6, spriteWalkB, p.facingLeft, 1.0)
		}
		p.drawHeadwear(&f, ix, hatY, p.facingLeft, w, festive, false, false)
		p.drawFood(&f, int(math.Round(p.foodX)), 10, 0)

	case 2:
		ix := int(math.Round(p.x))
		openMouth := (p.modeTick/4)%2 == 0
		if p.modeTick%8 == 4 {
			p.foodBites++
			cx := p.foodX + 2
			p.spawnCrumb(cx, 11)
			p.spawnCrumb(cx, 11)
		}
		if openMouth {
			display.DrawSprite(&f, ix, 7, spriteEatOpen, p.facingLeft, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteEatClose, p.facingLeft, 1.0)
		}
		p.drawHeadwear(&f, ix, 7, p.facingLeft, w, festive, false, false)
		if p.foodBites < 3 {
			p.drawFood(&f, int(math.Round(p.foodX)), 10, p.foodBites)
		} else {
			p.foodStage = 3
			p.modeTick = 0
			p.spawnHeart(p.x+3, 3)
			if p.foodKind == FoodCake || p.foodKind == FoodCandy {
				p.spawnSparkle(p.x+1, 2)
				p.spawnSparkle(p.x+9, 2)
			}
		}

	default:
		p.mode = ModeHappy
		p.modeTick = 0
		return p.stepHappy(w, festive)
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepBathing(now time.Time, w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	drawGround(&f)

	ix := int(math.Round(p.x))
	switch {
	case p.modeTick <= 38:
		display.DrawSprite(&f, ix+1, 0, spriteShowerHead, false, 1.0)
		for col := 0; col < 5; col++ {
			wx := ix + 2 + col*2
			offset := (p.modeTick*2 + col*3) % 13
			for dy := 0; dy < 13; dy += 4 {
				wy := 2 + (dy+offset)%13
				lum := uint8(85 + ((col+wy)%3)*55)
				display.SetPixel(&f, wx, wy, lum)
			}
		}
		dx := 0
		if (p.modeTick/5)%2 == 1 {
			dx = 1
		}
		if (p.modeTick/4)%2 == 0 {
			display.DrawSprite(&f, ix+dx, 7, spriteBathA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix+dx, 7, spriteBathB, false, 1.0)
		}
		if p.modeTick%6 == 2 {
			side := -1.0
			if (p.modeTick/6)%2 == 0 {
				side = 10.0
			}
			p.spawnBubble(p.x+side, 7, (p.modeTick/6)%3 == 0)
		}

	case p.modeTick <= 54:
		dx := -1
		if (p.modeTick/2)%2 == 0 {
			dx = 1
		}
		display.DrawSprite(&f, ix+dx, 7, spriteBlink, false, 1.0)
		if p.modeTick%4 == 0 {
			p.spawnSplash(p.x, 9, -0.85)
			p.spawnSplash(p.x+10, 9, 0.85)
		}

	case p.modeTick <= 68:
		if p.modeTick == 55 || p.modeTick == 61 {
			p.spawnSparkle(p.x, 3)
			p.spawnSparkle(p.x+9, 2)
			p.spawnHeart(p.x+4, 3)
		}
		if (p.modeTick/3)%2 == 0 {
			display.DrawSprite(&f, ix, 6, spriteHappyA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
		}

	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 20
		return p.stepAlive(now, w, festive)
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepPlaying(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	p.ballVY += 0.13
	p.ballX += p.ballVX
	p.ballY += p.ballVY

	if p.ballX < 1 {
		p.ballX = 1
		p.ballVX = math.Abs(p.ballVX)
	} else if p.ballX > 21 {
		p.ballX = 21
		p.ballVX = -math.Abs(p.ballVX)
	}

	targetX := p.ballX - 4
	if targetX < 1 {
		targetX = 1
	}
	if targetX > 13 {
		targetX = 13
	}
	dx := targetX - p.x
	moving := math.Abs(dx) > 0.65
	if moving {
		if dx > 0 {
			p.x += 0.72
			p.facingLeft = false
		} else {
			p.x -= 0.72
			p.facingLeft = true
		}
	}

	if p.ballVY > 0 && p.ballY >= 5.5 && p.ballY <= 10.5 && math.Abs(p.ballX-(p.x+4.5)) <= 5.5 {
		p.ballY = 5.5
		p.ballVY = -1.25 - p.rng.Float64()*0.18
		if p.x < 7 {
			p.ballVX = 0.45 + p.rng.Float64()*0.35
		} else {
			p.ballVX = -(0.45 + p.rng.Float64()*0.35)
		}
		p.hopTick = 6
		p.playBounces++
		p.spawnSparkle(p.ballX, p.ballY-1)
	} else if p.ballY >= 12 {
		p.ballY = 12
		p.ballVY = -1.1
	}

	yOff := 0
	if p.hopTick > 0 {
		p.hopTick--
		if p.hopTick > 3 {
			yOff = -2
		} else {
			yOff = -1
		}
	}
	ix := int(math.Round(p.x))
	iy := 7 + yOff
	hatY := iy
	if yOff < 0 {
		display.DrawSprite(&f, ix, iy, spriteHappyA, false, 1.0)
	} else if moving {
		if (p.tick/2)%2 == 0 {
			display.DrawSprite(&f, ix, iy, spriteWalkA, p.facingLeft, 1.0)
		} else {
			hatY = iy - 1
			display.DrawSprite(&f, ix, iy-1, spriteWalkB, p.facingLeft, 1.0)
		}
	} else {
		display.DrawSprite(&f, ix, iy, spriteIdle, false, 1.0)
	}
	p.drawHeadwear(&f, ix, hatY, moving && p.facingLeft, w, festive, false, false)

	display.DrawSprite(&f, int(math.Round(p.ballX)), int(math.Round(p.ballY)), spriteBall, false, 1.0)
	p.drawParticles(&f)

	if p.playBounces >= 4 || p.modeTick >= 84 {
		p.mode = ModeHappy
		p.modeTick = 0
		p.spawnHeart(p.x+3, 3)
	}
	return f
}

func (p *Pet) stepDancing(now time.Time, w weather.Kind, festive bool) display.Frame {
	if p.manualDanceTicks > 0 {
		p.manualDanceTicks--
	}
	if !p.musicPlaying && p.manualDanceTicks <= 0 {
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 24
		return p.stepAlive(now, w, festive)
	}

	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawEqualizerGround(&f, p.tick)

	baseX := int(math.Round(p.x))
	if baseX < 2 {
		baseX = 2
	}
	if baseX > 10 {
		baseX = 10
	}
	sway := 0
	switch (p.modeTick / 6) % 4 {
	case 0:
		sway = -1
	case 2:
		sway = 1
	}
	ix := baseX + sway

	if (p.modeTick/3)%2 == 0 {
		display.DrawSprite(&f, ix, 6, spriteDanceA, false, 1.0)
	} else {
		display.DrawSprite(&f, ix, 6, spriteDanceB, false, 1.0)
	}

	if p.modeTick%10 == 2 {
		nx := float64(ix + 11)
		if (p.modeTick/10)%2 == 1 {
			nx = float64(ix - 3)
			if nx < 0 {
				nx = 0
			}
		}
		if nx > display.Width-5 {
			nx = display.Width - 5
		}
		p.spawnMusicNote(nx, 4, (p.modeTick/10)%2 == 0)
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepCoffee(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	switch {
	case p.modeTick <= 18:
		// Stage 0: sipping hot steaming coffee mug!
		ix := int(math.Round(p.x))
		if (p.modeTick/3)%2 == 0 {
			display.DrawSprite(&f, ix, 7, spriteEatOpen, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteEatClose, false, 1.0)
		}
		mx := ix + 11
		if mx > display.Width-5 {
			mx = ix - 5
		}
		display.DrawSprite(&f, mx, 11, spriteCoffee, false, 1.0)
		// Rising steam!
		sy := 9 - (p.modeTick % 3)
		display.SetPixel(&f, mx+1, sy, 140)
		display.SetPixel(&f, mx+3, sy-1, 110)
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)

	case p.modeTick <= 66:
		// Stage 1: CAFFEINE TURBO ZOOMIES back and forth with speed lines & sparks!
		p.x += p.coffeeDir * 1.95
		if p.x >= 13 {
			p.x = 13
			p.coffeeDir = -1
			p.spawnSparkle(21, 12)
		} else if p.x <= 1 {
			p.x = 1
			p.coffeeDir = 1
			p.spawnSparkle(1, 12)
		}
		p.facingLeft = p.coffeeDir < 0
		ix := int(math.Round(p.x))
		if p.modeTick%2 == 0 {
			display.DrawSprite(&f, ix, 7, spriteWalkA, p.facingLeft, 1.0)
		} else {
			display.DrawSprite(&f, ix, 5, spriteWalkB, p.facingLeft, 1.0)
		}
		// Speed trail lines behind pet!
		trailX := ix - 3
		if p.facingLeft {
			trailX = ix + 12
		}
		display.SetPixel(&f, trailX, 9, 170)
		display.SetPixel(&f, trailX+1, 9, 90)
		display.SetPixel(&f, trailX, 12, 150)
		if p.modeTick%3 == 0 {
			p.spawnSplash(float64(ix+5), 14, -p.coffeeDir*0.8)
		}
		p.drawHeadwear(&f, ix, 6, p.facingLeft, w, festive, false, false)

	case p.modeTick <= 78:
		// Stage 2: breathless happy pant!
		ix := int(math.Round(p.x))
		if (p.modeTick/3)%2 == 0 {
			display.DrawSprite(&f, ix, 7, spriteHappyA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
		}
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)

	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 24
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepFlip(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	switch {
	case p.modeTick <= 6:
		// Crouch to build power!
		display.DrawSprite(&f, ix, 8, spriteScrunch, false, 1.0)
	case p.modeTick <= 9:
		// Launch up!
		display.DrawSprite(&f, ix, 4, spriteHappyA, false, 1.0)
	case p.modeTick <= 13:
		// 90° spin
		display.DrawSprite(&f, ix, 1, spriteFlip90, false, 1.0)
	case p.modeTick <= 17:
		// 180° upside down at apex!
		if p.modeTick == 15 {
			p.spawnSparkle(p.x+4, 10)
		}
		display.DrawSprite(&f, ix, 0, spriteFlip180, false, 1.0)
	case p.modeTick <= 21:
		// 270° spin coming down!
		display.DrawSprite(&f, ix, 2, spriteFlip270, false, 1.0)
	case p.modeTick <= 24:
		// Hero landing + starburst!
		if p.modeTick == 22 {
			p.spawnSparkle(p.x-1, 11)
			p.spawnSparkle(p.x+10, 11)
			p.spawnHeart(p.x+3, 2)
		}
		display.DrawSprite(&f, ix, 8, spriteHappyB, false, 1.0)
	case p.modeTick <= 40:
		// Proud victory pose!
		if (p.modeTick/4)%2 == 0 {
			display.DrawSprite(&f, ix, 6, spriteHappyA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
		}
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)
	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 20
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepScare(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	ex := ix + 11
	if ex > display.Width-2 {
		ex = ix - 3
	}
	switch {
	case p.modeTick <= 10:
		// Jumps right up near the ceiling in shock!
		y := 1
		if p.modeTick > 6 {
			y = 3
		}
		display.DrawSprite(&f, ix, y, spriteScared, false, 1.0)
		display.DrawSprite(&f, ex, 0, spriteExclaim, false, 1.0)
	case p.modeTick <= 24:
		// Shivers rapidly left-right on the ground!
		dx := -1
		if p.modeTick%2 == 0 {
			dx = 1
		}
		display.DrawSprite(&f, ix+dx, 6, spriteScared, false, 1.0)
	case p.modeTick <= 42:
		// Grumpy pout after being startled!
		display.DrawSprite(&f, ix, 7, spriteHungry, false, 1.0)
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)
	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 24
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepTickle(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	if p.modeTick%8 == 2 {
		p.spawnMiniHeart(p.x+2+float64(p.rng.Intn(7)), 4)
	}
	if p.modeTick%10 == 5 {
		p.spawnSparkle(p.x+float64(p.rng.Intn(10)), 3)
	}
	dx := 0
	if (p.modeTick/4)%2 == 1 {
		dx = 1
	}
	if (p.modeTick/2)%2 == 0 {
		display.DrawSprite(&f, ix+dx, 8, spriteTickleA, false, 1.0)
	} else {
		display.DrawSprite(&f, ix+dx, 8, spriteTickleB, false, 1.0)
	}
	p.drawParticles(&f)

	if p.modeTick >= 44 {
		p.mode = ModeHappy
		p.modeTick = 0
	}
	return f
}

func (p *Pet) stepGift(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	gx := int(math.Round(p.giftX))
	switch {
	case p.modeTick <= 14:
		// Gift box drops smoothly from sky onto floor (y=9).
		p.giftY += 1.05
		if p.giftY > 9 {
			p.giftY = 9
		}
		ix := int(math.Round(p.x))
		display.DrawSprite(&f, ix, 7, spriteIdle, false, 1.0)
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)
		display.DrawSprite(&f, gx, int(math.Round(p.giftY)), spriteGiftClosed, false, 1.0)

	case p.modeTick <= 30:
		// Pet trots over and gift box shakes excitedly!
		desiredX := p.giftX - 11
		if p.giftX < 8 {
			desiredX = p.giftX + 8
		}
		if desiredX < 1 {
			desiredX = 1
		}
		if desiredX > 13 {
			desiredX = 13
		}
		dx := desiredX - p.x
		if math.Abs(dx) > 0.6 {
			if dx > 0 {
				p.x += 0.6
				p.facingLeft = false
			} else {
				p.x -= 0.6
				p.facingLeft = true
			}
		}
		ix := int(math.Round(p.x))
		display.DrawSprite(&f, ix, 7, spriteWalkA, p.facingLeft, 1.0)
		p.drawHeadwear(&f, ix, 7, p.facingLeft, w, festive, false, false)
		shake := 0
		if p.modeTick > 18 && p.modeTick%2 == 0 {
			shake = 1
		}
		display.DrawSprite(&f, gx+shake, 9, spriteGiftClosed, false, 1.0)

	case p.modeTick <= 56:
		// POP! Confetti explosion + floating surprise!
		if p.modeTick == 31 {
			p.spawnFireworkBurst(p.giftX+3, 7)
			p.spawnHeart(p.x+3, 2)
		}
		ix := int(math.Round(p.x))
		if (p.modeTick/3)%2 == 0 {
			display.DrawSprite(&f, ix, 5, spriteHappyA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
		}
		display.DrawSprite(&f, gx, 9, spriteGiftOpen, false, 1.0)
		// Rising prize above open box!
		py := 4
		if (p.modeTick/4)%2 == 1 {
			py = 3
		}
		switch p.giftPrize {
		case 0:
			display.DrawSprite(&f, gx+1, py, spriteHeart, false, 1.0)
		case 1:
			display.DrawSprite(&f, gx+1, py, spriteStarBig, false, 1.0)
		default:
			display.DrawSprite(&f, gx+1, py, spriteCakeFull, false, 1.0)
		}

	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 20
	}

	p.drawParticles(&f)
	return f
}

func (p *Pet) stepFireworks(festive bool) display.Frame {
	var f display.Frame
	drawGround(&f)

	// Seated pet centered at bottom gazing up in awe at the fireworks!
	display.DrawSprite(&f, 7, 8, spriteLookUp, false, 1.0)
	if festive {
		display.DrawSprite(&f, 9, 5, spriteSantaHat, false, 1.0)
	}

	// Launch 4 staggered firework rockets across the night sky!
	if p.modeTick == 2 || p.modeTick == 22 || p.modeTick == 42 || p.modeTick == 62 {
		xs := []float64{5, 19, 12, 17}
		ys := []float64{3, 4, 2, 3}
		idx := (p.modeTick / 20) % len(xs)
		p.fwRocketX = xs[idx]
		p.fwRocketY = 14
		p.fwTargetY = ys[idx]
		p.fwRocketOn = true
	}

	if p.fwRocketOn {
		p.fwRocketY -= 1.35
		rx, ry := int(math.Round(p.fwRocketX)), int(math.Round(p.fwRocketY))
		display.SetPixel(&f, rx, ry, 255)
		display.SetPixel(&f, rx, ry+1, 130)
		display.SetPixel(&f, rx, ry+2, 55)
		if p.fwRocketY <= p.fwTargetY {
			p.fwRocketOn = false
			p.spawnFireworkBurst(p.fwRocketX, p.fwTargetY)
		}
	}

	p.drawParticles(&f)
	if p.modeTick >= 92 {
		p.mode = ModeHappy
		p.modeTick = 0
	}
	return f
}

func (p *Pet) stepFriend(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	switch {
	case p.modeTick <= 22:
		// Pet steps neatly to left (x=2), mini buddy trots in from right to x=15!
		if p.x > 2.4 {
			p.x -= 0.6
			p.facingLeft = true
		} else if p.x < 1.8 {
			p.x += 0.6
			p.facingLeft = false
		}
		if p.friendX > 15 {
			p.friendX -= 0.65
		}
		ix := int(math.Round(p.x))
		fx := int(math.Round(p.friendX))
		display.DrawSprite(&f, ix, 7, spriteIdle, false, 1.0)
		p.drawHeadwear(&f, ix, 7, false, w, festive, false, false)
		if (p.tick/2)%2 == 0 {
			display.DrawSprite(&f, fx, 9, spriteFriendA, false, 1.0)
		} else {
			display.DrawSprite(&f, fx, 8, spriteFriendB, false, 1.0)
		}

	case p.modeTick <= 56:
		// Playful synchronized bouncing together + hearts between them!
		if p.modeTick == 25 || p.modeTick == 39 || p.modeTick == 50 {
			p.spawnHeart(10, 2)
			p.spawnSparkle(5, 3)
			p.spawnSparkle(19, 3)
		}
		bounce := 0
		if (p.modeTick/3)%2 == 0 {
			bounce = -2
		}
		ix := int(math.Round(p.x))
		fx := int(math.Round(p.friendX))
		if bounce < 0 {
			display.DrawSprite(&f, ix, 7+bounce, spriteHappyA, false, 1.0)
			display.DrawSprite(&f, fx, 9+bounce, spriteFriendB, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
			display.DrawSprite(&f, fx, 9, spriteFriendA, false, 1.0)
		}
		p.drawHeadwear(&f, ix, 7+bounce, false, w, festive, false, false)

	case p.modeTick <= 76:
		// Buddy waves & trots cheerfully back off the right edge!
		p.friendX += 0.75
		ix := int(math.Round(p.x))
		fx := int(math.Round(p.friendX))
		if (p.modeTick/3)%2 == 0 {
			display.DrawSprite(&f, ix, 7, spriteWaveA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteWaveB, false, 1.0)
		}
		if (p.tick/2)%2 == 0 {
			display.DrawSprite(&f, fx, 9, spriteFriendA, false, 1.0)
		} else {
			display.DrawSprite(&f, fx, 8, spriteFriendB, false, 1.0)
		}

	default:
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 24
	}

	p.drawParticles(&f)
	return f
}

func drawStatusBar(f *display.Frame, y, pct int) {
	// Crisp 17px progress bar from x=7..23 (top/bottom dim frame, bright fill).
	fill := int(math.Round(float64(pct) / 100.0 * 15.0))
	if fill < 0 {
		fill = 0
	}
	if fill > 15 {
		fill = 15
	}
	for x := 7; x <= 23; x++ {
		display.SetPixel(f, x, y, 45)
		display.SetPixel(f, x, y+3, 45)
	}
	display.SetPixel(f, 7, y+1, 45)
	display.SetPixel(f, 7, y+2, 45)
	display.SetPixel(f, 23, y+1, 45)
	display.SetPixel(f, 23, y+2, 45)
	for i := 0; i < fill; i++ {
		display.SetPixel(f, 8+i, y+1, 255)
		display.SetPixel(f, 8+i, y+2, 255)
	}
}

func (p *Pet) stepStatus(now time.Time) display.Frame {
	p.decayStats(now)
	var f display.Frame
	h, cl, m := p.Stats()

	display.DrawSprite(&f, 1, 0, spriteIconFood, false, 1.0)
	drawStatusBar(&f, 0, h)

	display.DrawSprite(&f, 1, 5, spriteIconDrop, false, 1.0)
	drawStatusBar(&f, 5, cl)

	display.DrawSprite(&f, 1, 10, spriteIconHeart, false, 1.0)
	drawStatusBar(&f, 10, m)

	// Bottom row shows evolution stage stars (1..4 stars = Baby / Child / Adult / Royal)!
	stars := int(p.stage) + 1
	for i := 0; i < 4; i++ {
		sx := 7 + i*4
		if i < stars {
			lum := uint8(255)
			if (p.modeTick/4+i)%2 == 0 {
				lum = 175
			}
			display.SetPixel(&f, sx, 15, lum)
			display.SetPixel(&f, sx+1, 15, lum)
		} else {
			display.SetPixel(&f, sx, 15, 35)
		}
	}

	if p.modeTick >= 48 { // ~4 seconds
		p.mode = ModeAlive
		p.modeTick = 0
	}
	return f
}

func (p *Pet) stepEvolve(festive bool) display.Frame {
	var f display.Frame
	drawGround(&f)
	ix := int(math.Round(p.x))
	if p.modeTick%4 == 1 {
		p.spawnSparkle(p.x+float64(p.rng.Intn(11)), float64(2+p.rng.Intn(6)))
	}
	if p.modeTick == 18 {
		p.spawnHeart(p.x+3, 2)
	}
	// Flash between happy frames as pet grows into its new evolution stage!
	scale := 1.0
	if p.modeTick < 18 && p.modeTick%2 == 0 {
		scale = 0.55
	}
	if (p.modeTick/3)%2 == 0 {
		display.DrawSprite(&f, ix, 6, spriteHappyA, false, scale)
	} else {
		display.DrawSprite(&f, ix, 7, spriteHappyB, false, scale)
	}
	if p.modeTick >= 18 {
		if p.stage == StageRoyal && !festive {
			display.DrawSprite(&f, ix+3, 4, spriteCrown, false, 1.0)
		}
	}
	p.drawParticles(&f)
	if p.modeTick >= 34 {
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 20
	}
	return f
}

func (p *Pet) stepHappy(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	if p.modeTick == 12 || p.modeTick == 26 {
		p.spawnHeart(p.x+3, 3)
	}
	if p.modeTick == 18 || p.modeTick == 32 {
		p.spawnSparkle(p.x+9, 2)
	}
	ix := int(math.Round(p.x))
	if p.stage == StageBaby {
		iy := 9
		if (p.modeTick/3)%2 == 0 {
			iy = 7
		}
		display.DrawSprite(&f, ix+1, iy, spriteBabyHappy, false, 1.0)
		p.drawHeadwear(&f, ix+1, iy, false, w, festive, false, false)
	} else {
		hatY := 7
		if (p.modeTick/3)%2 == 0 {
			hatY = 5
			display.DrawSprite(&f, ix, 5, spriteHappyA, false, 1.0)
		} else {
			display.DrawSprite(&f, ix, 7, spriteHappyB, false, 1.0)
		}
		p.drawHeadwear(&f, ix, hatY, false, w, festive, false, false)
	}
	p.drawParticles(&f)

	if p.modeTick >= 42 {
		p.mode = ModeAlive
		p.modeTick = 0
		p.nextRoam = p.tick + 18
	}
	return f
}

func (p *Pet) stepSleep(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	if (p.modeTick/12)%2 == 0 {
		display.DrawSprite(&f, ix, 9, spriteSleepA, false, 0.92)
	} else {
		display.DrawSprite(&f, ix, 9, spriteSleepB, false, 1.0)
	}
	p.drawHeadwear(&f, ix, 9, false, w, festive, false, false)

	if p.modeTick%16 == 2 {
		zx := p.x + 8
		if zx > 20 {
			zx = p.x - 2
		}
		kind := partZBig
		if (p.modeTick/16)%2 == 1 {
			kind = partZSmall
		}
		p.particles = append(p.particles, particle{
			kind:   kind,
			x:      zx,
			y:      6,
			vx:     0.12,
			vy:     -0.22,
			maxAge: 28,
		})
	}
	p.drawParticles(&f)
	return f
}

func (p *Pet) stepBye(w weather.Kind, festive bool) display.Frame {
	var f display.Frame
	p.drawWeatherBG(&f, w, festive)
	drawGround(&f)

	ix := int(math.Round(p.x))
	if p.modeTick == 1 {
		p.spawnMiniHeart(p.x+4, 2)
	}
	if (p.modeTick/3)%2 == 0 {
		display.DrawSprite(&f, ix, 7, spriteWaveA, false, 1.0)
	} else {
		display.DrawSprite(&f, ix, 7, spriteWaveB, false, 1.0)
	}
	p.drawHeadwear(&f, ix+1, 7, false, w, festive, false, false)
	p.drawParticles(&f)

	if p.modeTick >= 16 {
		p.mode = ModeHidden
		p.modeTick = 0
		p.particles = nil
	}
	return f
}
