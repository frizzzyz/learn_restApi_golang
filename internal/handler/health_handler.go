package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"pos-api/internal/response"
)

type Health struct {
	db *gorm.DB
}

func NewHealth(db *gorm.DB) *Health {
	return &Health{db: db}
}

func (h *Health) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB()
	if err == nil {
		err = sqlDB.PingContext(ctx)
	}
	if err != nil {
		// Detail error tidak dikirim ke client, cukup dicatat di server.
		c.Error(err)
		response.Fail(c, http.StatusServiceUnavailable, "database tidak dapat dijangkau")
		return
	}

	response.OK(c, http.StatusOK, "server sehat", gin.H{
		"database": "ok",
		"time":     time.Now().UTC().Format(time.RFC3339),
	})
}
