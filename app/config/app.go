package config

import (
	"go-gin-api-gateway/app/global"
	"go-gin-api-gateway/app/handler"
	"go-gin-api-gateway/app/repository"
	"go-gin-api-gateway/app/router"
	"go-gin-api-gateway/app/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Config     *global.EnvConfig
	DB         *gorm.DB
	Server     *gin.Engine
	Validator  *validator.Validate
	Logger     *logrus.Logger
	HttpClient *resty.Client
}

func InitConfig(config *BootstrapConfig) {

	// REPOSITORY
	configRepo := repository.NewConfigRepository()

	// SERVICE
	healthService := service.NewHealthService(config.DB, configRepo)

	// HANDLER
	healthHandler := handler.NewHealthHandler(healthService)

	// Routers
	routeConfig := router.Config{
		Server:        config.Server,
		Logger:        config.Logger,
		Config:        config.Config,
		DB:            config.DB,
		HealthHandler: healthHandler,
	}

	routeConfig.Init()
}
