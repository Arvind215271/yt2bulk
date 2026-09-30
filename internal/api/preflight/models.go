package preflight

type PreflightRequest struct {
	ResourceType      string `json:"resourceType" validate:"required"`
	ExpectedResources int    `json:"expectedResources" validate:"required,min=1"`
}

type PreflightResponse struct {
	IsAdmitted   bool    `json:"isAdmitted"`
	Reason       string  `json:"reason,omitempty"`
	CostEstimate float64 `json:"costEstimate"`
}
