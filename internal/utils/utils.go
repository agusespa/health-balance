package utils

import (
	"errors"
	"fmt"
	"health-balance/internal/models"
	"time"
)

// Weeks run Monday to Sunday. A week is scored once its Sunday has passed.

// CurrentWeek is the Monday-Sunday week in progress on now's date.
func CurrentWeek(now time.Time) (start, end time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysSinceMonday := (int(today.Weekday()) - int(time.Monday) + 7) % 7
	start = today.AddDate(0, 0, -daysSinceMonday)
	return start, start.AddDate(0, 0, 6)
}

// LastWeek is the most recently completed Monday-Sunday week before now's
// date, the one the dashboard scores and labels "Last week".
func LastWeek(now time.Time) (start, end time.Time) {
	monday, _ := CurrentWeek(now)
	return monday.AddDate(0, 0, -7), monday.AddDate(0, 0, -1)
}

func GetAge(p *models.UserProfile, now time.Time) (int, error) {
	if p.BirthDate == "" {
		return 0, errors.New("birth date is missing from user profile")
	}

	birthDate, err := time.Parse(time.DateOnly, p.BirthDate)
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
