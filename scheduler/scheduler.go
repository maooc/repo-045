package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
	"mvp-bi-report/services"
	"mvp-bi-report/utils"
)

var (
	scheduler     *cron.Cron
	emailService  *services.MockEmailService
	reportService *services.MockReportService
	entryMap      sync.Map
)

func Init() {
	scheduler = cron.New()
	emailService = services.NewMockEmailService()
	reportService = services.NewMockReportService()
	entryMap = sync.Map{}

	loadSubscriptions()

	scheduler.Start()
	log.Println("Scheduler started")
}

func Stop() {
	if scheduler != nil {
		scheduler.Stop()
		log.Println("Scheduler stopped")
	}
}

func loadSubscriptions() {
	var subscriptions []models.ReportSubscription
	if err := config.DB.Where("status = ?", models.StatusActive).Find(&subscriptions).Error; err != nil {
		log.Printf("Failed to load subscriptions: %v", err)
		return
	}

	for _, sub := range subscriptions {
		ScheduleSubscription(sub)
	}
}

func ScheduleSubscription(sub models.ReportSubscription) {
	if sub.Status != models.StatusActive {
		return
	}

	cronExpr := sub.CronExpression
	if cronExpr == "" {
		cronExpr = "0 8 * * *"
	}

	if entryID, ok := entryMap.Load(sub.ID); ok {
		scheduler.Remove(entryID.(cron.EntryID))
		entryMap.Delete(sub.ID)
		log.Printf("Removed existing schedule for subscription %s", sub.ID)
	}

	entryID, err := scheduler.AddFunc(cronExpr, func() {
		executeSubscriptionJob(sub.ID)
	})

	if err != nil {
		log.Printf("Failed to schedule subscription %s: %v", sub.ID, err)
	} else {
		entryMap.Store(sub.ID, entryID)
		log.Printf("Scheduled subscription %s with cron: %s (entryID: %d)", sub.ID, cronExpr, entryID)
	}
}

func UnscheduleSubscription(subscriptionID uuid.UUID) {
	if entryID, ok := entryMap.Load(subscriptionID); ok {
		scheduler.Remove(entryID.(cron.EntryID))
		entryMap.Delete(subscriptionID)
		log.Printf("Unscheduled subscription %s", subscriptionID)
	}
}

func executeSubscriptionJob(subscriptionID uuid.UUID) {
	log.Printf("Executing scheduled job for subscription: %s", subscriptionID)

	var subscription models.ReportSubscription
	if err := config.DB.First(&subscription, subscriptionID).Error; err != nil {
		log.Printf("Subscription not found: %v", err)
		return
	}

	if subscription.Status != models.StatusActive {
		log.Printf("Subscription is not active, skipping: %s", subscriptionID)
		return
	}

	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)

	var existingJob models.ReportJob
	err := config.DB.Where("subscription_id = ? AND report_date >= ? AND report_date < ?",
		subscriptionID, today, tomorrow).First(&existingJob).Error

	if err == nil {
		log.Printf("Job already exists for today, skipping: %s", existingJob.ID)
		return
	}

	var manager models.User
	if err := config.DB.First(&manager, subscription.ManagerID).Error; err != nil {
		log.Printf("Failed to fetch manager: %v", err)
		return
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
		log.Printf("Failed to generate report: %v", err)
		return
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
		log.Printf("Failed to create job: %v", err)
		return
	}

	emailSubject := fmt.Sprintf("%s - %s", subscription.EmailSubject, today.Format("2006-01-02"))
	if err := emailService.Send(job.ID, subscription.ManagerID, manager.Email, emailSubject, reportContent); err != nil {
		job.Status = models.JobStatusFailed
		job.ErrorMessage = err.Error()
		config.DB.Save(&job)
		log.Printf("Failed to send email: %v", err)
		return
	}

	utils.LogAuditWithUserID(subscription.UserID, models.AuditActionExecuteSubscription, "subscription", subscription.ID,
		fmt.Sprintf("scheduled execution created job: %s", job.ID.String()), "scheduler")

	log.Printf("Successfully executed job: %s for subscription: %s", job.ID, subscriptionID)
}
