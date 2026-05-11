package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func ListAuditLogs(c echo.Context) error {
	var logs []models.AuditLog

	if err := config.DB.Order("created_at DESC").Find(&logs).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch audit logs",
		})
	}

	return c.JSON(http.StatusOK, logs)
}
