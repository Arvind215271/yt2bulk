package usage

import (
	"testing"
	"time"
)

func TestBehavioral_DailyUsage(t *testing.T) {
	t.Run("Add and Validate DailyUsage", func(t *testing.T) {
		userID := "user123"
		// Using a date in IST (UTC+5:30) to test normalization
		istLoc, _ := time.LoadLocation("Asia/Kolkata")
		date := time.Date(2026, time.September, 30, 15, 30, 0, 0, istLoc)
		amount := int64(100)

		usage, err := NewDailyUsage(userID, date, amount)
		if err != nil {
			t.Fatalf("Failed to create DailyUsage: %v", err)
		}

		// Verify UTC normalization
		if usage.Date.Location() != time.UTC {
			t.Errorf("Expected UTC location, got %v", usage.Date.Location())
		}

		// Expected: 2026-09-30 00:00:00 UTC
		expectedDate := time.Date(2026, time.September, 30, 0, 0, 0, 0, time.UTC)
		if !usage.Date.Equal(expectedDate) {
			t.Errorf("Expected date %v, got %v", expectedDate, usage.Date)
		}

		// Verify non-negative invariant
		if err := usage.Validate(); err != nil {
			t.Errorf("Expected valid usage, got error: %v", err)
		}
	})

	t.Run("Invalid Negative Amount", func(t *testing.T) {
		userID := "user123"
		date := time.Now().UTC()
		_, err := NewDailyUsage(userID, date, -5)
		if err == nil {
			t.Error("Expected error for negative amount, got nil")
		}
	})
}
