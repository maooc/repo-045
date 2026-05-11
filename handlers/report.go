package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
	"mvp-bi-report/utils"
)

func DownloadReport(c echo.Context) error {
	jobID, err := uuid.Parse(c.Param("job_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid job id",
		})
	}

	var job models.ReportJob
	if err := config.DB.First(&job, jobID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "job not found",
		})
	}

	utils.LogAudit(c, models.AuditActionDownloadReport, "job", jobID, "downloaded report for job: "+jobID.String())

	return c.Blob(http.StatusOK, "application/json", []byte(job.ReportContent))
}
