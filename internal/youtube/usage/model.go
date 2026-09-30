package usage

import (
	"errors"
	"fmt"
	"time"
)

// UsageAmount represents the amount of resources used.
type UsageAmount struct {
	Count int64
}

// Validate ensures the usage amount is non-negative.
func (u *UsageAmount) Validate() error {
	if u.Count < 0 {
		return errors.New("usage amount cannot be negative")
	}
	return nil
}

// DailyUsage represents the usage for a user on a specific day.
type DailyUsage struct {
	UserID string
	Date   time.Time
	Amount UsageAmount
}

// NewDailyUsage creates a new DailyUsage instance with normalized UTC date.
func NewDailyUsage(userID string, date time.Time, amount int64) (*DailyUsage, error) {
	if userID == "" {
		return nil, errors.New("userID is required")
	}

	// Normalize date to UTC
	utcDate := date.UTC()
	// Normalize to start of the day in UTC
	normalizedDate := time.Date(utcDate.Year(), utcDate.Month(), utcDate.Day(), 0, 0, 0, 0, time.UTC)

	u := &DailyUsage{
		UserID: userID,
		Date:   normalizedDate,
		Amount: UsageAmount{Count: amount},
	}

	if err := u.Validate(); err != nil {
		return nil, err
	}

	return u, nil
}

// Validate ensures the DailyUsage fields are valid.
func (d *DailyUsage) Validate() error {
	if d.UserID == "" {
		return errors.New("userID is required")
	}

	if err := d.Amount.Validate(); err != nil {
		return fmt.Errorf("invalid usage amount: %w", err)
	}

	// Ensure date is UTC and normalized to midnight
	if d.Date.Location() != time.UTC {
		return errors.New("date must be in UTC")
	}

	y, m, day := d.Date.Date()
	if d.Date != time.Date(y, m, day, 0, 0, 0, 0, time.UTC) {
		return errors.New("date must be normalized to midnight UTC")
	}

	return nil
}
