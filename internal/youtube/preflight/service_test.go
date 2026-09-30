package preflight

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockRepo struct {
	usage int
	err   error
}

func (m *mockRepo) GetDailyUsage(ctx context.Context, userID string, date time.Time) (int, error) {
	return m.usage, m.err
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name         string
		repo         *mockRepo
		req          PreflightRequest
		limits       LimitsConfig
		wantAdmitted bool
		wantErr      bool
	}{
		{
			name:         "admitted within limits",
			repo:         &mockRepo{usage: 10},
			req:          PreflightRequest{UserID: "user1", ExpectedResources: 5},
			limits:       LimitsConfig{DailyLimit: 20, CostPerResource: 1.0},
			wantAdmitted: true,
			wantErr:      false,
		},
		{
			name:         "denied over limits",
			repo:         &mockRepo{usage: 15},
			req:          PreflightRequest{UserID: "user1", ExpectedResources: 6},
			limits:       LimitsConfig{DailyLimit: 20, CostPerResource: 1.0},
			wantAdmitted: false,
			wantErr:      false,
		},
		{
			name:         "error retrieving usage",
			repo:         &mockRepo{err: errors.New("db error")},
			req:          PreflightRequest{UserID: "user1", ExpectedResources: 1},
			limits:       LimitsConfig{DailyLimit: 20, CostPerResource: 1.0},
			wantAdmitted: false,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.repo, tt.limits)
			res, err := s.Evaluate(context.Background(), tt.req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Evaluate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && res.IsAdmitted != tt.wantAdmitted {
				t.Errorf("Evaluate() IsAdmitted = %v, want %v", res.IsAdmitted, tt.wantAdmitted)
			}
		})
	}
}
