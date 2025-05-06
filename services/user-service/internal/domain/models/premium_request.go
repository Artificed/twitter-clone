package models

import (
	"time"

	"github.com/google/uuid"
)

type PremiumRequestStatus string

const (
	PremiumRequestStatusPending  PremiumRequestStatus = "Pending"
	PremiumRequestStatusApproved PremiumRequestStatus = "Approved"
	PremiumRequestStatusRejected PremiumRequestStatus = "Rejected"
)

type PremiumRequest struct {
	ID                 uuid.UUID            `json:"id" gorm:"primary_key;type:uuid;column:id"`
	UserID             uuid.UUID            `json:"user_id" gorm:"type:uuid;column:user_id"`
	IdentityCardNumber int                  `json:"identity_card_number" gorm:"column:identity_card_number"`
	Reason             string               `json:"reason" gorm:"type:varchar(255);column:reason"`
	FaceImageURL       string               `json:"face_image_url" gorm:"type:varchar(255);column:face_image_url"`
	Status             PremiumRequestStatus `json:"status" gorm:"type:varchar(10);default:'Pending';column:status"`
	ApproveAt          *time.Time           `json:"approve_at" gorm:"column:approve_at"`
	CreatedAt          time.Time            `json:"created_at" gorm:"column:created_at"`
	UpdatedAt          time.Time            `json:"updated_at" gorm:"column:updated_at"`

	User User `gorm:"foreignKey:UserID"`
}
