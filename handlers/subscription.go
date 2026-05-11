package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
	"mvp-bi-report/scheduler"
	"mvp-bi-report/services"
	"mvp-bi-report/utils"
)

var (
	emailService  = services.NewMockEmailService()
	reportService = services.NewMockReportService()
)

type CreateSubscriptionRequest struct {
	TemplateID     uuid.UUID `json:"template_id" validate:"required"`
	ManagerID      uuid.UUID `json:"manager_id" validate:"required"`
	Name           string    `json:"name" validate:"required"`
	CronExpression string    `json:"cron_expression" validate:"required"`
	ReportType     string    `json:"report_type" validate:"required"`
	EmailSubject   string    `json:"email_subject" validate:"required"`
	Parameters     string    `json:"parameters"`
}

type UpdateSubscriptionStatusRequest struct {
	Action string `json:"action" validate:"required,oneof=pause resume"`
}

func CreateSubscription(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	var req CreateSubscriptionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	var manager models.User
	if err := config.DB.Where("id = ? AND role = ?", req.ManagerID, models.RoleManager).First(&manager).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid manager_id: must be a manager role user",
		})
	}

	var template models.ReportTemplate
	if err := config.DB.Where("id = ?", req.TemplateID).First(&template).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid template_id",
		})
	}

	subscription := models.ReportSubscription{
		UserID:         userID,
		TemplateID:     req.TemplateID,
		ManagerID:      req.ManagerID,
		Name:           req.Name,
		Status:         models.StatusActive,
		CronExpression: req.CronExpression,
		ReportType:     req.ReportType,
		EmailSubject:   req.EmailSubject,
		Parameters:     req.Parameters,
	}

	if err := config.DB.Create(&subscription).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to create subscription",
		})
	}

	scheduler.ScheduleSubscription(subscription)

	utils.LogAudit(c, models.AuditActionCreateSubscription, "subscription", subscription.ID, "created subscription: "+subscription.Name)

	return c.JSON(http.StatusCreated, subscription)
}

func ListSubscriptions(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)
	role := c.Get("role").(models.Role)

	var subscriptions []models.ReportSubscription
	query := config.DB

	if role == models.RoleManager {
		query = query.Where("manager_id = ?", userID)
	} else if role == models.RoleAnalyst {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.Order("created_at DESC").Find(&subscriptions).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch subscriptions",
		})
	}

	return c.JSON(http.StatusOK, subscriptions)
}

func UpdateSubscriptionStatus(c echo.Context) error {
	subscriptionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid subscription id",
		})
	}

	var req UpdateSubscriptionStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	var subscription models.ReportSubscription
	if err := config.DB.First(&subscription, subscriptionID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "subscription not found",
		})
	}

	var newStatus models.SubscriptionStatus
	var action models.AuditAction

	if req.Action == "pause" {
		if subscription.Status != models.StatusActive {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "only active subscriptions can be paused",
			})
		}
		newStatus = models.StatusPaused
		action = models.AuditActionPauseSubscription
	} else if req.Action == "resume" {
		if subscription.Status != models.StatusPaused {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "only paused subscriptions can be resumed",
			})
		}
		newStatus = models.StatusActive
		action = models.AuditActionResumeSubscription
	}

	subscription.Status = newStatus
	if err := config.DB.Save(&subscription).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to update subscription status",
		})
	}

	if req.Action == "pause" {
		scheduler.UnscheduleSubscription(subscriptionID)
	} else if req.Action == "resume" {
		scheduler.ScheduleSubscription(subscription)
	}

	utils.LogAudit(c, action, "subscription", subscription.ID, "updated subscription status to: "+string(newStatus))

	return c.JSON(http.StatusOK, subscription)
}

func ExecuteSubscription(c echo.Context) error {
	subscriptionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid subscription id",
		})
	}

	var subscription models.ReportSubscription
	if err := config.DB.First(&subscription, subscriptionID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "subscription not found",
		})
	}

	if subscription.Status != models.StatusActive {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "subscription is not active",
		})
	}

	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)

	var existingJob models.ReportJob
	err = config.DB.Where("subscription_id = ? AND report_date >= ? AND report_date < ?",
		subscriptionID, today, tomorrow).First(&existingJob).Error

	if err == nil {
		return c.JSON(http.StatusConflict, map[string]interface{}{
			"error":  "job already exists for today",
			"job_id": existingJob.ID,
		})
	}

	var manager models.User
	if err := config.DB.First(&manager, subscription.ManagerID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch manager info",
		})
	}

	region := "全国"
	if subscription.Parameters != "" {
		var params map[string]interface{}
		if err := json.Unmarshal([]byte(subscription.Parameters), &params); err == nil {
			if r, ok := params["region"].(string); ok {
				region = r
			}
		}
	}

	reportContent, err := reportService.GenerateDailySalesReport(region, today, subscriptionID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to generate report",
		})
	}

	now := time.Now()
	job := models.ReportJob{
		SubscriptionID: subscriptionID,
		ReportDate:     today,
		Status:         models.JobStatusCompleted,
		ReportContent:  reportContent,
		ErrorMessage:   "",
		StartedAt:      &now,
		CompletedAt:    &now,
	}

	if err := config.DB.Create(&job).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to create job",
		})
	}

	if err := emailService.Send(job.ID, subscription.ManagerID, manager.Email,
		subscription.EmailSubject+" - "+today.Format("2006-01-02"),
		reportContent); err != nil {
		job.Status = models.JobStatusFailed
		job.ErrorMessage = err.Error()
		config.DB.Save(&job)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to send email: " + err.Error(),
		})
	}

	utils.LogAudit(c, models.AuditActionExecuteSubscription, "subscription", subscription.ID, "executed subscription and created job: "+job.ID.String())

	return c.JSON(http.StatusCreated, job)
}
