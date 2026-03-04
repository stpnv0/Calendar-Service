package router

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type handler interface {
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	GetByDay(c *gin.Context)
	GetByWeek(c *gin.Context)
	GetByMonth(c *gin.Context)
	GetArchived(c *gin.Context)
	HealthCheck(c *gin.Context)
}

func InitRouter(h handler, mw ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, err any) {
		slog.Error("panic recovered",
			slog.Any("error", err),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}))
	r.Use(mw...)

	r.GET("/health", h.HealthCheck)

	r.POST("/create_event", h.Create)
	r.POST("/update_event", h.Update)
	r.POST("/delete_event", h.Delete)

	r.GET("/events_for_day", h.GetByDay)
	r.GET("/events_for_week", h.GetByWeek)
	r.GET("/events_for_month", h.GetByMonth)
	r.GET("/events_archived", h.GetArchived)

	return r
}
