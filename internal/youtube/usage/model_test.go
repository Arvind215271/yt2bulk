package usage

import (
	"testing"
	"time"
)

func TestUsageAmount_Validate(t *testing.T) {
	tests := []struct {
		name    string
		amount  UsageAmount
		wantErr bool
	}{
		{"valid positive", UsageAmount{Count: 10}, false},
		{"valid zero", UsageAmount{Count: 0}, false},
		{"invalid negative", UsageAmount{Count: -1}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.amount.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewDailyUsage(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		userID  string
		date    time.Time
		amount  int64
		wantErr bool
	}{
		{"valid usage", "user1", now, 10, false},
		{"empty user", "", now, 10, true},
		{"negative amount", "user1", now, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewDailyUsage(tt.userID, tt.date, tt.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewDailyUsage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.UserID != tt.userID {
					t.Errorf("UserID = %v, want %v", got.UserID, tt.userID)
				}
				if got.Date.Location() != time.UTC {
					t.Errorf("Date location = %v, want UTC", got.Date.Location())
				}
				if got.Date.Hour() != 0 || got.Date.Minute() != 0 || got.Date.Second() != 0 || got.Date.Nanosecond() != 0 {
					t.Errorf("Date not normalized to midnight: %v", got.Date)
				}
			}
		})
	}
}

func TestDailyUsage_Validate(t *testing.T) {
	now := time.Now().UTC()
	normalized := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		usage   DailyUsage
		wantErr bool
	}{
		{"valid", DailyUsage{UserID: "u1", Date: normalized, Amount: UsageAmount{Count: 10}}, false},
		{"invalid user", DailyUsage{UserID: "", Date: normalized, Amount: UsageAmount{Count: 10}}, true},
		{"invalid amount", DailyUsage{UserID: "u1", Date: normalized, Amount: UsageAmount{Count: -1}}, true},
		{"not UTC", DailyUsage{UserID: "u1", Date: time.Now(), Amount: UsageAmount{Count: 10}}, true},
		{"not normalized", DailyUsage{UserID: "u1", Date: time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC), Amount: UsageAmount{Count: 10}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.usage.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
