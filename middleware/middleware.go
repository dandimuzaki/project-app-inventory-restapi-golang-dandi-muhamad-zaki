package middleware

import (
	"github.com/project-app-inventory-restapi-golang/service"
	"go.uber.org/zap"
)

type MiddlewareCustom struct {
	Service service.Service
	Log     *zap.Logger
}

func NewMiddlewareCustom(service service.Service, log *zap.Logger) MiddlewareCustom {
	return MiddlewareCustom{
		Service: service,
		Log:     log,
	}
}
