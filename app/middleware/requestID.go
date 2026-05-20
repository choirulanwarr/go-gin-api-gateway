package middleware

import (
	"go-gin-api-gateway/app/constant"
	"go-gin-api-gateway/app/helper"

	"github.com/gin-gonic/gin"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiID := helper.GenerateApiCallID()
		c.Set(constant.RequestIDKey, apiID)

		c.Next()
	}
}
