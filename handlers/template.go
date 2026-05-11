package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func ListTemplates(c echo.Context) error {
	var templates []models.ReportTemplate
	if err := config.DB.Find(&templates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch templates",
		})
	}

	return c.JSON(http.StatusOK, templates)
}
