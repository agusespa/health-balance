package utils

import (
	"health-balance/internal/models"
	"testing"
	"time"
)

func TestLastWeek(t *testing.T) {
	tests := []struct {
		name      string
		now       time.Time
		wantStart string
		wantEnd   string
	}{
		{
			name:      "Monday starts a new week",
			now:       time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC),
			wantStart: "2026-11-23",
			wantEnd:   "2026-11-29",
		},
		{
			name:      "Sunday still shows the previous completed week",
			now:       time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC),
			wantStart: "2026-11-16",
			wantEnd:   "2026-11-22",
		},
		{
			name:      "Thursday stays in the same week",
			now:       time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC),
			wantStart: "2026-11-16",
			wantEnd:   "2026-11-22",
		},
		{
			name:      "Cross year boundary",
			now:       time.Date(2027, 1, 4, 8, 0, 0, 0, time.UTC),
			wantStart: "2026-12-28",
			wantEnd:   "2027-01-03",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := LastWeek(tt.now)
			if got := start.Format(time.DateOnly); got != tt.wantStart {
				t.Fatalf("start = %s, want %s", got, tt.wantStart)
			}
			if got := end.Format(time.DateOnly); got != tt.wantEnd {
				t.Fatalf("end = %s, want %s", got, tt.wantEnd)
			}
		})
	}
}

func TestGetAge(t *testing.T) {
	refTime := time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		birthDate string
		wantAge   int
		wantErr   bool
	}{
		{
			name:      "Birthday was yesterday",
			birthDate: "1990-12-26",
			wantAge:   35,
			wantErr:   false,
		},
		{
			name:      "Birthday is today",
			birthDate: "1990-12-27",
			wantAge:   35,
			wantErr:   false,
		},
		{
			name:      "Birthday is tomorrow (not occurred yet)",
			birthDate: "1990-12-28",
			wantAge:   34,
			wantErr:   false,
		},
		{
			name:      "Birthday is months away",
			birthDate: "1990-06-01",
			wantAge:   35,
			wantErr:   false,
		},
		{
			name:      "Empty birth date",
			birthDate: "",
			wantAge:   0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &models.UserProfile{BirthDate: tt.birthDate}
			got, err := GetAge(p, refTime)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetAge() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.wantAge {
				t.Errorf("GetAge() = %v, want %v", got, tt.wantAge)
			}
		})
	}
}
