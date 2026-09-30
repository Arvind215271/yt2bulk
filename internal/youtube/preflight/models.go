package preflight

import (
	"errors"
	"fmt"
)

// PreflightRequest contains information about the resource request for pre-admission evaluation.
type PreflightRequest struct {
	UserID            string
	ResourceType      string
	ExpectedResources int
}

// PreflightResult contains the outcome of the pre-admission evaluation.
type PreflightResult struct {
	IsAdmitted   bool
	Reason       string
	CostEstimate float64
}

// AdmissionError represents a custom error type for preflight failures.
type AdmissionError struct {
	Message string
	Err     error
}

func (e *AdmissionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("admission error: %s: %v", e.Message, e.Err)
	}
	return fmt.Sprintf("admission error: %s", e.Message)
}

func (e *AdmissionError) Unwrap() error {
	return e.Err
}

var ErrAdmissionDenied = errors.New("admission denied")
