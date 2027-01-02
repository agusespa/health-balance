package database

import (
	"database/sql"
	"errors"
	"time"

	"health-balance/internal/models"
)

type Querier interface {
	GetUserProfile() (*models.UserProfile, error)
	SaveUserProfile(profile models.UserProfile) error
	SaveIngest(run models.IngestRun, values []models.DailyMetric, clear []models.DayMetric) (int64, error)
	GetDailyMetrics(from, to string, metrics ...string) ([]models.DailyMetric, error)
	GetLatestDataDate() (string, error)
	GetLastSync() (time.Time, error)
	SaveInsight(in models.Insight) error
	GetLatestInsight() (*models.Insight, error)
}

func (db *DB) GetUserProfile() (*models.UserProfile, error) {
	var profile models.UserProfile
	err := db.QueryRow("SELECT id, birth_date, sex, height_cm FROM user_profile ORDER BY id DESC LIMIT 1").
		Scan(&profile.Id, &profile.BirthDate, &profile.Sex, &profile.HeightCm)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &profile, err
}

// SaveUserProfile stores the single profile, replacing the newest one if there is one.
func (db *DB) SaveUserProfile(profile models.UserProfile) error {
	_, err := db.Exec(`
		INSERT INTO user_profile (id, birth_date, sex, height_cm)
		VALUES (COALESCE((SELECT MAX(id) FROM user_profile), 1), ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			birth_date = excluded.birth_date,
			sex = excluded.sex,
			height_cm = excluded.height_cm`,
		profile.BirthDate, profile.Sex, profile.HeightCm)
	return err
}
