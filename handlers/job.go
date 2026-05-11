package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func ListJobs(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	role := c.Get("role").(models.Role)

	var jobs []models.ReportJob
	query := config.DB.Model(&models.ReportJob{})

	if role == models.RoleManager {
		query = query.Joins("JOIN report_subscriptions ON report_subscriptions.id = report_jobs.subscription_id").
			Where("report_subscriptions.manager_id = ?", userID)
	} else if role == models.RoleAnalyst {
		query = query.Joins("JOIN report_subscriptions ON report_subscriptions.id = report_jobs.subscription_id").
			Where("report_subscriptions.user_id = ?", userID)
	}

	if err := query.Order("created_at DESC").Find(&jobs).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch jobs",
		})
	}

	return c.JSON(http.StatusOK, jobs)
}
