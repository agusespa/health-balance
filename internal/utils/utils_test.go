package utils

import (
	"health-balance/internal/models"
	"testing"
	"time"
)

func TestGetActiveWeekEndDate(t *testing.T) {
	dateStr := GetActiveWeekEndDate()

	parsed, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		t.Fatalf("GetActiveWeekEndDate() returned invalid format: %v", err)
	}

	if parsed.Weekday() != time.Sunday {
		t.Fatalf("GetActiveWeekEndDate() returned %v, which is a %v, not a Sunday", dateStr, parsed.Weekday())
	}

	now := time.Now()
	currentDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysSinceMonday := (int(currentDate.Weekday()) - int(time.Monday) + 7) % 7
	expected := currentDate.AddDate(0, 0, -daysSinceMonday-1)
	if parsed.Format("2006-01-02") != expected.Format("2006-01-02") {
		t.Fatalf("GetActiveWeekEndDate() = %s, want %s", dateStr, expected.Format("2006-01-02"))
	}
}

func TestGetActiveWeekDateRange(t *testing.T) {
	dateRange := GetActiveWeekDateRange()
	if dateRange == "" {
		t.Fatal("GetActiveWeekDateRange() returned empty string")
	}

	now := time.Now()
	weekRange := getActiveWeekRange(now)

	if weekRange.start.Weekday() != time.Monday {
		t.Fatalf("Calculated range start is %v, not Monday", weekRange.start.Weekday())
	}
	if weekRange.end.Weekday() != time.Sunday {
		t.Fatalf("Calculated range end is %v, not Sunday", weekRange.end.Weekday())
	}

	daysDiff := weekRange.end.Sub(weekRange.start).Hours() / 24
	if daysDiff != 6 {
		t.Fatalf("Date range should be 6 days, got %.0f days", daysDiff)
	}

	expected := formatWeekRange(weekRange.start, weekRange.end)
	if dateRange != expected {
		t.Fatalf("GetActiveWeekDateRange() = %q, want %q", dateRange, expected)
	}
}

func TestGetActiveWeekRange(t *testing.T) {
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
			got := getActiveWeekRange(tt.now)
			if got.start.Format("2006-01-02") != tt.wantStart {
				t.Fatalf("start = %s, want %s", got.start.Format("2006-01-02"), tt.wantStart)
			}
			if got.end.Format("2006-01-02") != tt.wantEnd {
				t.Fatalf("end = %s, want %s", got.end.Format("2006-01-02"), tt.wantEnd)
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
