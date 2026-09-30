package preflight

import (
	"github.com/labstack/echo/v5"
)

func RegisterRoutes(g *echo.Group, handler *Handler) {
	g.POST("/preflight", handler.Evaluate)
}
