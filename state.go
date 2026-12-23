package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const defaultPetStatePath = "/data/local/tmp/ya-tamagotchi/run/pet_state.json"

type PetStage int

const (
	StageBaby PetStage = iota
	StageChild
	StageAdult
	StageRoyal
)

func (s PetStage) String() string {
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

func stageForXP(xp int) PetStage {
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

type PetSaveState struct {
	BornAt          time.Time   `json:"born_at"`
	LastUpdatedAt   time.Time   `json:"last_updated_at"`
	CareXP          int         `json:"care_xp"`
	Hunger          float64     `json:"hunger"`      // 0..100 (100 = full)
	Cleanliness     float64     `json:"cleanliness"` // 0..100 (100 = sparkling clean)
	Mood            float64     `json:"mood"`        // 0..100 (100 = ecstatic)
	FeedCount       int         `json:"feed_count"`
	BathCount       int         `json:"bath_count"`
	PlayCount       int         `json:"play_count"`
	PetCount        int         `json:"pet_count"`
	FestiveMode     FestiveMode `json:"festive_mode"`
	LastNewYearYear int         `json:"last_new_year_year"`
}

func defaultPetSaveState(now time.Time) PetSaveState {
	return PetSaveState{
		BornAt:        now,
		LastUpdatedAt: now,
		CareXP:        0,
		Hunger:        85,
		Cleanliness:   90,
		Mood:          85,
		FestiveMode:   FestiveAuto,
	}
}

func loadPetState(path string, now time.Time) (PetSaveState, bool) {
	if path == "" {
		return defaultPetSaveState(now), false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return defaultPetSaveState(now), false
	}
	var st PetSaveState
	if err := json.Unmarshal(b, &st); err != nil {
		return defaultPetSaveState(now), false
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

func savePetState(path string, st PetSaveState) error {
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
