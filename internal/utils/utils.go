package utils

import (
	"errors"
	"fmt"
	"health-balance/internal/models"
	"time"
)

// Weeks run Monday to Sunday. A week is scored once its Sunday has passed.

// GetActiveWeekEndDate returns the Sunday date for the most recently completed
// Monday-Sunday week, the one the dashboard scores and labels "Last week".
func GetActiveWeekEndDate() string {
	return getActiveWeekRange(time.Now()).end.Format("2006-01-02")
}

// GetActiveWeekDateRange returns the Monday-Sunday range of the most recently
// completed week, shown on the dashboard as "Last week".
func GetActiveWeekDateRange() string {
	weekRange := getActiveWeekRange(time.Now())
	return formatWeekRange(weekRange.start, weekRange.end)
}

type weekRange struct {
	start time.Time
	end   time.Time
}

// CurrentWeek is the Monday-Sunday week in progress on now's date.
func CurrentWeek(now time.Time) (start, end time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysSinceMonday := (int(today.Weekday()) - int(time.Monday) + 7) % 7
	start = today.AddDate(0, 0, -daysSinceMonday)
	return start, start.AddDate(0, 0, 6)
}

func getActiveWeekRange(now time.Time) weekRange {
	thisWeek, _ := CurrentWeek(now)
	end := thisWeek.AddDate(0, 0, -1)
	return weekRange{start: end.AddDate(0, 0, -6), end: end}
}

func formatWeekRange(start, end time.Time) string {
	// Format: "Feb 23 - Mar 1" or "Dec 30 - Jan 5, 2027" if crossing year
	if start.Year() == end.Year() {
		return fmt.Sprintf("%s %d - %s %d",
			start.Month().String()[:3], start.Day(),
			end.Month().String()[:3], end.Day())
	}
	return fmt.Sprintf("%s %d - %s %d, %d",
		start.Month().String()[:3], start.Day(),
		end.Month().String()[:3], end.Day(), end.Year())
}

func GetAge(p *models.UserProfile, now time.Time) (int, error) {
	if p.BirthDate == "" {
		return 0, errors.New("birth date is missing from user profile")
	}

	birthDate, err := time.Parse("2006-01-02", p.BirthDate)
	if err != nil {
		return 0, fmt.Errorf("invalid birth date format '%s': %w", p.BirthDate, err)
	}

	age := now.Year() - birthDate.Year()

	if now.Month() < birthDate.Month() ||
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}

	return age, nil
}
