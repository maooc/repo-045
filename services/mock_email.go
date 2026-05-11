package services

import (
	"time"

	"github.com/google/uuid"
	"mvp-bi-report/config"
	"mvp-bi-report/models"
)

type MockEmailService struct{}

func NewMockEmailService() *MockEmailService {
	return &MockEmailService{}
}

func (s *MockEmailService) Send(jobID uuid.UUID, managerID uuid.UUID, email string, subject string, content string) error {
	pushLog := models.PushLog{
		JobID:       jobID,
		ManagerID:   managerID,
		Email:       email,
		Status:      models.PushStatusSuccess,
		Subject:     subject,
		Content:     content,
		ErrorMessage: "",
		PushedAt:    time.Now(),
	}

	if err := config.DB.Create(&pushLog).Error; err != nil {
		return err
	}

	return nil
}
