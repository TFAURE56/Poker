package logic

import (
	"PokerApp/internal/storage"
	"fmt"
)

type Settings struct {
	BlindDuration int // secondes
}

func LoadSettings(db *storage.Database) (*Settings, error) {
	val, err := db.GetSetting("blind_duration")
	if err != nil || val == "" {
		// valeur par défaut
		db.SetSetting("blind_duration", "300")
		return &Settings{BlindDuration: 300}, nil
	}

	var dur int
	fmt.Sscanf(val, "%d", &dur)
	return &Settings{BlindDuration: dur}, nil
}

func SaveSettings(db *storage.Database, s *Settings) error {
	return db.SetSetting("blind_duration", fmt.Sprintf("%d", s.BlindDuration))
}
