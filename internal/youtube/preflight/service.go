package preflight

import (
	"context"
	"fmt"
	"time"
)

// UsageRepository defines the interface for checking usage limits.
type UsageRepository interface {
	GetDailyUsage(ctx context.Context, userID string, date time.Time) (int, error)
}

// LimitsConfig defines the thresholds for preflight evaluation.
type LimitsConfig struct {
	DailyLimit int
	// Add other cost factors here if needed
	CostPerResource float64
}

// Service handles pre-admission evaluation of resource requests.
type Service struct {
	repo   UsageRepository
	limits LimitsConfig
}

// NewService creates a new Preflight Service instance.
func NewService(repo UsageRepository, limits LimitsConfig) *Service {
	return &Service{
		repo:   repo,
		limits: limits,
	}
}

// Evaluate performs a pre-admission check based on current usage and requested resources.
func (s *Service) Evaluate(ctx context.Context, req PreflightRequest) (*PreflightResult, error) {
	if req.UserID == "" {
		return nil, &AdmissionError{Message: "userID is required"}
	}

	// 1. Estimate Cost
	cost := float64(req.ExpectedResources) * s.limits.CostPerResource

	// 2. Check current daily usage
	currentUsage, err := s.repo.GetDailyUsage(ctx, req.UserID, time.Now())
	if err != nil {
		return nil, &AdmissionError{Message: "failed to retrieve usage", Err: err}
	}

	// 3. Evaluate Admission
	totalUsage := currentUsage + req.ExpectedResources
	if totalUsage > s.limits.DailyLimit {
		return &PreflightResult{
			IsAdmitted:   false,
			Reason:       fmt.Sprintf("daily limit exceeded: current usage %d, requested %d, limit %d", currentUsage, req.ExpectedResources, s.limits.DailyLimit),
			CostEstimate: cost,
		}, nil
	}

	return &PreflightResult{
		IsAdmitted:   true,
		Reason:       "within limits",
		CostEstimate: cost,
	}, nil
}
