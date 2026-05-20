package handler

import (
	"go-gin-api-gateway/app/constant"
	"go-gin-api-gateway/app/helper"
	"go-gin-api-gateway/app/service"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	HealthService service.HealthServiceInterface
}

func NewHealthHandler(healthService service.HealthServiceInterface) *HealthHandler {
	return &HealthHandler{
		HealthService: healthService,
	}
}

func (h *HealthHandler) HealthCheck(ctx *gin.Context) {
	apiCallID := ctx.GetString(constant.RequestIDKey)
	data, res := h.HealthService.Health(apiCallID)
	helper.ResponseAPI(ctx, res, data)
}
