package preflight

import (
	"net/http"

	"github.com/Arvind215271/askito/internal/youtube/preflight"
	"github.com/labstack/echo/v5"
)

type Handler struct {
	preflightService *preflight.Service
}

func NewHandler(preflightService *preflight.Service) *Handler {
	return &Handler{
		preflightService: preflightService,
	}
}

func (h *Handler) Evaluate(c *echo.Context) error {
	var req PreflightRequest
	if err := c.Bind(&req); err != nil {
		return Err.BadRequest("invalid request body").Wrap(err)
	}

	// In the absence of an explicit identity extraction mechanism in the API layer,
	// and per feature 025 (anonymous identity extraction/usage isolation),
	// we use a default/anonymous user ID if not provided.
	userID := "anonymous"

	ctx := c.Request().Context()

	pReq := preflight.PreflightRequest{
		UserID:            userID,
		ResourceType:      req.ResourceType,
		ExpectedResources: req.ExpectedResources,
	}

	result, err := h.preflightService.Evaluate(ctx, pReq)
	if err != nil {
		return Err.AdmissionDenied(err)
	}

	return c.JSON(http.StatusOK, PreflightResponse{
		IsAdmitted:   result.IsAdmitted,
		Reason:       result.Reason,
		CostEstimate: result.CostEstimate,
	})
}
