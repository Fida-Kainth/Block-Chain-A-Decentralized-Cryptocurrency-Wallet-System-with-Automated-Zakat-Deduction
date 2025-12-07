package handlers

import (
	"blockchain-zakat-backend/internal/database"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LogsHandler struct {
	db database.Database
}

func NewLogsHandler(db database.Database) *LogsHandler {
	return &LogsHandler{db: db}
}

// GetSystemLogs returns system logs
func (h *LogsHandler) GetSystemLogs(c *gin.Context) {
	eventType := c.Query("event_type")
	limitStr := c.DefaultQuery("limit", "100")
	
	limit := 100
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
		limit = l
	}

	logs, err := h.db.GetSystemLogs(eventType, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
		"count": len(logs),
	})
}

