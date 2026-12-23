package pet

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	FrameInterval    = 83 * time.Millisecond // ~12 FPS animation step
	DefaultStatePath = "/data/local/tmp/ya-tamagotchi/run/pet_state.json"
)

type Stage int

const (
	StageBaby Stage = iota
	StageChild
	StageAdult
	StageRoyal
)

func (s Stage) String() string {
	switch s {
	case StageBaby:
		return "baby"
	case StageChild:
		return "child"
	case StageAdult:
		return "adult"
	case StageRoyal:
		return "royal"
	default:
		return "child"
	}
}

func stageForXP(xp int) Stage {
	switch {
	case xp < 4:
		return StageBaby
	case xp < 15:
		return StageChild
	case xp < 30:
		return StageAdult
	default:
		return StageRoyal
	}
}

type SaveState struct {
	BornAt          time.Time   `json:"born_at"`
	LastUpdatedAt   time.Time   `json:"last_updated_at"`
	CareXP          int         `json:"care_xp"`
	Hunger          float64     `json:"hunger"`
	Cleanliness     float64     `json:"cleanliness"`
	Mood            float64     `json:"mood"`
	FeedCount       int         `json:"feed_count"`
	BathCount       int         `json:"bath_count"`
	PlayCount       int         `json:"play_count"`
	PetCount        int         `json:"pet_count"`
	FestiveMode     FestiveMode `json:"festive_mode"`
	LastNewYearYear int         `json:"last_new_year_year"`
}

func defaultSaveState(now time.Time) SaveState {
	return SaveState{
		BornAt:        now,
		LastUpdatedAt: now,
		CareXP:        0,
		Hunger:        85,
		Cleanliness:   90,
		Mood:          85,
		FestiveMode:   FestiveAuto,
	}
}

func LoadState(path string, now time.Time) (SaveState, bool) {
	if path == "" {
		return defaultSaveState(now), false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return defaultSaveState(now), false
	}
	var st SaveState
	if err := json.Unmarshal(b, &st); err != nil {
		return defaultSaveState(now), false
	}
	if st.BornAt.IsZero() {
		st.BornAt = now
	}
	if st.LastUpdatedAt.IsZero() {
		st.LastUpdatedAt = now
	}
	st.Hunger = clampStat(st.Hunger)
	st.Cleanliness = clampStat(st.Cleanliness)
	st.Mood = clampStat(st.Mood)
	return st, true
}

func SaveStateFile(path string, st SaveState) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func clampStat(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
