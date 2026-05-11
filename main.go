package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"mvp-bi-report/config"
	"mvp-bi-report/handlers"
	customMiddleware "mvp-bi-report/middleware"
	"mvp-bi-report/models"
	"mvp-bi-report/scheduler"
	"mvp-bi-report/seed"
)

func main() {
	fmt.Println("Starting MVP BI Report System...")

	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	fmt.Println("Database connected successfully")

	if err := config.DB.Exec("CREATE EXTENSION IF NOT EXISTS \"pgcrypto\"").Error; err != nil {
		log.Printf("Warning: Failed to create pgcrypto extension: %v (PostgreSQL 13+ has built-in gen_random_uuid)", err)
	} else {
		fmt.Println("UUID extension enabled")
	}

	if err := config.DB.AutoMigrate(
		&models.User{},
		&models.ReportTemplate{},
		&models.ReportSubscription{},
		&models.ReportJob{},
		&models.PushLog{},
		&models.AuditLog{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	fmt.Println("Database migrated successfully")

	seed.RunSeed()
	fmt.Println("Seed data loaded successfully")

	scheduler.Init()
	fmt.Println("Scheduler initialized")

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	api := e.Group("/api/v1")

	api.POST("/login", handlers.Login)

	auth := api.Group("")
	auth.Use(customMiddleware.AuthMiddleware)

	auth.GET("/templates", handlers.ListTemplates)

	subscriptions := auth.Group("/subscriptions")
	{
		subscriptions.GET("", handlers.ListSubscriptions)
		subscriptions.POST("", handlers.CreateSubscription,
			customMiddleware.RequireRole(models.RoleAdmin, models.RoleAnalyst))
		subscriptions.PUT("/:id/status", handlers.UpdateSubscriptionStatus,
			customMiddleware.RequireRole(models.RoleAdmin, models.RoleAnalyst))
		subscriptions.POST("/:id/execute", handlers.ExecuteSubscription,
			customMiddleware.RequireRole(models.RoleAdmin, models.RoleAnalyst))
	}

	auth.GET("/jobs", handlers.ListJobs)

	auth.GET("/push-logs", handlers.ListPushLogs)

	auth.GET("/reports/:job_id/download", handlers.DownloadReport)

	admin := auth.Group("/admin")
	admin.Use(customMiddleware.RequireRole(models.RoleAdmin))
	{
		admin.GET("/audit-logs", handlers.ListAuditLogs)
	}

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	go func() {
		fmt.Println("Server starting on :8080")
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("Shutting down server...")

	scheduler.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server exited properly")
}
