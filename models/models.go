package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleAnalyst Role = "analyst"
	RoleManager Role = "manager"
)

type User struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" gorm:"not null"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Role      Role           `json:"role" gorm:"type:varchar(20);not null"`
	Region    string         `json:"region,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type ReportTemplate struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string         `json:"name" gorm:"not null"`
	Description string         `json:"description"`
	Type        string         `json:"type" gorm:"not null"`
	Config      string         `json:"config" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type SubscriptionStatus string

const (
	StatusActive   SubscriptionStatus = "active"
	StatusPaused     SubscriptionStatus = "paused"
	StatusCancelled  SubscriptionStatus = "cancelled"
)

type ReportSubscription struct {
	ID             uuid.UUID          `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID         uuid.UUID          `json:"user_id" gorm:"type:uuid;not null"`
	TemplateID     uuid.UUID          `json:"template_id" gorm:"type:uuid;not null"`
	ManagerID      uuid.UUID          `json:"manager_id" gorm:"type:uuid;not null"`
	Name           string             `json:"name" gorm:"not null"`
	Status         SubscriptionStatus `json:"status" gorm:"type:varchar(20);default:active"`
	CronExpression string            `json:"cron_expression" gorm:"not null"`
	ReportType     string            `json:"report_type" gorm:"not null"`
	EmailSubject   string             `json:"email_subject" gorm:"not null"`
	Parameters   string             `json:"parameters" gorm:"type:text"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	DeletedAt      gorm.DeletedAt     `json:"-" gorm:"index"`

	User     User           `json:"-" gorm:"foreignKey:UserID"`
	Template ReportTemplate `json:"-" gorm:"foreignKey:TemplateID"`
	Manager  User           `json:"-" gorm:"foreignKey:ManagerID"`
}

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

type ReportJob struct {
	ID             uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	SubscriptionID uuid.UUID `json:"subscription_id" gorm:"type:uuid;not null;uniqueIndex:idx_subscription_date"`
	ReportDate     time.Time `json:"report_date" gorm:"not null;uniqueIndex:idx_subscription_date"`
	Status         JobStatus `json:"status" gorm:"type:varchar(20);default:pending"`
	ReportContent  string    `json:"report_content" gorm:"type:text"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`

	Subscription ReportSubscription `json:"-" gorm:"foreignKey:SubscriptionID"`
}

type PushStatus string

const (
	PushStatusSuccess PushStatus = "success"
	PushStatusFailed  PushStatus = "failed"
)

type PushLog struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	JobID     uuid.UUID  `json:"job_id" gorm:"type:uuid;not null"`
	ManagerID uuid.UUID  `json:"manager_id" gorm:"type:uuid;not null"`
	Email     string     `json:"email" gorm:"not null"`
	Status    PushStatus `json:"status" gorm:"type:varchar(20);not null"`
	Subject   string     `json:"subject" gorm:"not null"`
	Content   string     `json:"content" gorm:"type:text"`
	ErrorMessage string `json:"error_message,omitempty"`
	PushedAt  time.Time  `json:"pushed_at"`

	Job    ReportJob `json:"-" gorm:"foreignKey:JobID"`
	Manager User      `json:"-" gorm:"foreignKey:ManagerID"`
}

type AuditAction string

const (
	AuditActionLogin        AuditAction = "login"
	AuditActionCreateSubscription AuditAction = "create_subscription"
	AuditActionUpdateSubscription AuditAction = "update_subscription"
	AuditActionPauseSubscription  AuditAction = "pause_subscription"
	AuditActionResumeSubscription AuditAction = "resume_subscription"
	AuditActionExecuteSubscription AuditAction = "execute_subscription"
	AuditActionDownloadReport     AuditAction = "download_report"
)

type AuditLog struct {
	ID        uuid.UUID   `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID   `json:"user_id" gorm:"type:uuid;not null"`
	Action    AuditAction `json:"action" gorm:"type:varchar(50);not null"`
	Resource  string      `json:"resource"`
	ResourceID uuid.UUID   `json:"resource_id" gorm:"type:uuid"`
	Details   string      `json:"details" gorm:"type:text"`
	IPAddress string      `json:"ip_address"`
	CreatedAt time.Time   `json:"created_at"`

	User User `json:"-" gorm:"foreignKey:UserID"`
}
