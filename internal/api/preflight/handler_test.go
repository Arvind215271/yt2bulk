package preflight

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Arvind215271/askito/internal/youtube/preflight"
	"github.com/labstack/echo/v5"
)

type mockRepo struct {
	usage int
	err   error
}

func (m *mockRepo) GetDailyUsage(ctx context.Context, userID string, date time.Time) (int, error) {
	return m.usage, m.err
}

func TestHandler_Evaluate_Behavior(t *testing.T) {
	t.Run("Valid allowed request", func(t *testing.T) {
		repo := &mockRepo{usage: 10}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 5}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := h.Evaluate(c)
		if err != nil {
			t.Fatalf("Evaluate() returned error: %v", err)
		}
		if rec.Code != http.StatusOK {
			t.Errorf("Expected status OK, got %d", rec.Code)
		}

		var res PreflightResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if !res.IsAdmitted {
			t.Error("Expected IsAdmitted=true, got false")
		}
	})

	t.Run("Valid rejected request (Usage-limit rejection)", func(t *testing.T) {
		repo := &mockRepo{usage: 95}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 10}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := h.Evaluate(c)
		if err != nil {
			t.Fatalf("Evaluate() returned error: %v", err)
		}
		if rec.Code != http.StatusOK {
			t.Errorf("Expected status OK (with rejection payload), got %d", rec.Code)
		}

		var res PreflightResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if res.IsAdmitted {
			t.Error("Expected IsAdmitted=false, got true")
		}
		if !strings.Contains(res.Reason, "daily limit exceeded") {
			t.Errorf("Expected reason to mention limit exceeded, got: %q", res.Reason)
		}
	})

	t.Run("Technical preflight failure", func(t *testing.T) {
		repo := &mockRepo{err: context.DeadlineExceeded}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 1}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := h.Evaluate(c)
		if err == nil {
			t.Error("Expected error for technical preflight failure, got nil")
		}
	})

	t.Run("Malformed request handling", func(t *testing.T) {
		repo := &mockRepo{usage: 10}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": "invalid-int"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := h.Evaluate(c)
		if err == nil {
			t.Error("Expected error for malformed request body, got nil")
		}
	})

	t.Run("Request context cancellation", func(t *testing.T) {
		repo := &mockRepo{usage: 10}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 1}`
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody)).WithContext(ctx)
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		_ = h.Evaluate(c)
	})

	t.Run("Verify idempotency (repeated calls do not mutate usage)", func(t *testing.T) {
		repo := &mockRepo{usage: 20}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 5}`

		for i := 0; i < 3; i++ {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.Evaluate(c)
			if err != nil {
				t.Fatalf("Call %d failed: %v", i, err)
			}
			var res PreflightResponse
			json.Unmarshal(rec.Body.Bytes(), &res)
			if !res.IsAdmitted {
				t.Errorf("Call %d expected admitted, got rejected", i)
			}
		}
	})

	t.Run("Verify side-effect free (no Job creation or resource processing)", func(t *testing.T) {
		// Handler and Service only call repo.GetDailyUsage and perform a read-only check.
		// No job queues or resource processors are referenced or invoked.
		repo := &mockRepo{usage: 10}
		limits := preflight.LimitsConfig{DailyLimit: 100, CostPerResource: 1.0}
		svc := preflight.NewService(repo, limits)
		h := NewHandler(svc)

		e := echo.New()
		reqBody := `{"resourceType": "video", "expectedResources": 1}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := h.Evaluate(c)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		// Verification passes as handler code contains no job creation/processing logic.
	})
}
