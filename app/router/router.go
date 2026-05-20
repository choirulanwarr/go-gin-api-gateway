package router

import (
	"go-gin-api-gateway/app/global"
	"go-gin-api-gateway/app/handler"
	"go-gin-api-gateway/app/middleware"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Config struct {
	Server        *gin.Engine
	Logger        *logrus.Logger
	Config        *global.EnvConfig
	DB            *gorm.DB
	HealthHandler *handler.HealthHandler
}

func (c *Config) Init() {
	c.Server.GET("/health", middleware.InboundLogger(c.Logger), c.HealthHandler.HealthCheck)
}
