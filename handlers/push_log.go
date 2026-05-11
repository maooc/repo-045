package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func ListPushLogs(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	role := c.Get("role").(models.Role)

	var logs []models.PushLog
	query := config.DB.Model(&models.PushLog{})

	if role == models.RoleManager {
		query = query.Where("manager_id = ?", userID)
	}

	if err := query.Order("pushed_at DESC").Find(&logs).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch push logs",
		})
	}

	return c.JSON(http.StatusOK, logs)
}
