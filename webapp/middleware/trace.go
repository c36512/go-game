package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/liangdas/mqant/module"
	"github.com/liangdas/mqantserver/internal/logger"
)

func TraceMiddleware(app module.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		var traceID string

		if tid := c.GetHeader("traceId"); tid != "" {
			traceID = tid
		} else {
			traceID = uuid.NewString()
		}

		ctx := context.WithValue(c.Request.Context(), logger.TraceIDKey, traceID)
		c.Request = c.Request.WithContext(ctx)

		c.Header("traceId", traceID)
		c.Next()
	}
}
