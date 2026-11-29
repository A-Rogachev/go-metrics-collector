package middleware

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	loggers "github.com/A-Rogachev/go-metrics-collector/internal/logger"
)

func GetLoggingMiddleware(logger loggers.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:           true,
		LogMethod:        true,
		LogStatus:        true,
		LogContentLength: true,
		LogResponseSize:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			message := fmt.Sprintf(
				"%d %s %s (contentLength=%s, responseSize=%d)",
				v.Status,
				v.Method,
				v.URI,
				v.ContentLength,
				v.ResponseSize,
			)
			if v.Status >= http.StatusBadRequest {
				logger.Error().Msg(message)
			} else {
				logger.Info().Msg(message)
			}
			return nil
		},
	})
}
