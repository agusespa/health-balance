package testutil

import (
	"time"

	"health-balance/internal/models"
)

// MockDB is an empty database whose ingest and insight calls can be replaced.
type MockDB struct {
	SaveIngestFunc       func(run models.IngestRun, values []models.DailyMetric, clear []models.DayMetric) (int64, error)
	GetLatestInsightFunc func() (*models.Insight, error)
}

func (m *MockDB) GetUserProfile() (*models.UserProfile, error) { return nil, nil }

func (m *MockDB) SaveUserProfile(models.UserProfile) error { return nil }

func (m *MockDB) SaveIngest(run models.IngestRun, values []models.DailyMetric, clear []models.DayMetric) (int64, error) {
	if m.SaveIngestFunc != nil {
		return m.SaveIngestFunc(run, values, clear)
	}
	return 0, nil
}

func (m *MockDB) GetDailyMetrics(_, _ string, _ ...string) ([]models.DailyMetric, error) {
	return []models.DailyMetric{}, nil
}

func (m *MockDB) GetLatestDataDate() (string, error) { return "", nil }

func (m *MockDB) GetLastSync() (time.Time, error) { return time.Time{}, nil }

func (m *MockDB) SaveInsight(models.Insight) error { return nil }

func (m *MockDB) GetLatestInsight() (*models.Insight, error) {
	if m.GetLatestInsightFunc != nil {
		return m.GetLatestInsightFunc()
	}
	return nil, nil
}
