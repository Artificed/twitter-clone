package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReportStatus string

const (
	ReportStatusPending  ReportStatus = "Pending"
	ReportStatusApproved ReportStatus = "Approved"
	ReportStatusRejected ReportStatus = "Rejected"
)

// Report represents the structure for the reports table.
type Report struct {
	ID             uuid.UUID    `json:"id" gorm:"primary_key;type:uuid;"`
	ReporterID     uuid.UUID    `json:"reporter_id" gorm:"type:uuid;not null"`
	ReportedUserID uuid.UUID    `json:"reported_user_id" gorm:"type:uuid;not null"`
	Reason         string       `json:"reason" gorm:"type:varchar(255);not null"`
	Status         ReportStatus `json:"status" gorm:"type:enum('Pending', 'Approved', 'Rejected');default:'Pending';not null"`
	ApprovedAt     *time.Time   `json:"approved_at"` 
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	// Define relationships if needed, e.g.:
	Reporter    User `gorm:"foreignKey:ReporterID"`
	ReportedUser User `gorm:"foreignKey:ReportedUserID"`
}

func (report *Report) BeforeCreate(tx *gorm.DB) (err error) {
	report.ID = uuid.New()
	report.Status = ReportStatusPending 
	return
}