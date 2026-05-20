package config

import (
	"go-gin-api-gateway/app/global"

	"github.com/go-resty/resty/v2"
)

func InitHTTPClient(config *global.EnvConfig) *resty.Client {
	client := resty.New().
		SetTimeout(config.HTTPRequestTimeout).
		EnableTrace()

	return client
}
