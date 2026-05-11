package utils

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

func LogAudit(c echo.Context, action models.AuditAction, resource string, resourceID uuid.UUID, details string) {
	var userID uuid.UUID
	if uid, ok := c.Get("user_id").(uuid.UUID); ok {
		userID = uid
	}
	LogAuditWithUserID(userID, action, resource, resourceID, details, c.RealIP())
}

func LogAuditWithUserID(userID uuid.UUID, action models.AuditAction, resource string, resourceID uuid.UUID, details string, ipAddress string) {
	auditLog := models.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Details:    details,
		IPAddress:  ipAddress,
	}

	config.DB.Create(&auditLog)
}
