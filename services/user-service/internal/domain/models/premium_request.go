package models

import (
	"time"

	utils "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/encrypt"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PremiumRequestStatus string

const (
	PremiumRequestStatusPending  PremiumRequestStatus = "Pending"
	PremiumRequestStatusApproved PremiumRequestStatus = "Approved"
	PremiumRequestStatusRejected PremiumRequestStatus = "Rejected"
)

type PremiumRequest struct {
	ID              uuid.UUID            `json:"id" gorm:"primary_key;type:uuid;column:id"`
	UserID          uuid.UUID            `json:"user_id" gorm:"type:uuid;column:user_id"`
	EncryptedIDCard []byte               `json:"-" gorm:"column:encrypted_id_card_number"`
	Reason          string               `json:"reason" gorm:"type:varchar(255);column:reason"`
	FaceImageURL    string               `json:"face_image_url" gorm:"type:varchar(255);column:face_image_url"`
	Status          PremiumRequestStatus `json:"status" gorm:"type:varchar(10);default:'Pending';column:status"`
	ApproveAt       *time.Time           `json:"approve_at" gorm:"column:approve_at"`
	CreatedAt       time.Time            `json:"created_at" gorm:"column:created_at"`
	UpdatedAt       time.Time            `json:"updated_at" gorm:"column:updated_at"`

	User User `gorm:"foreignKey:UserID"`
	IdentityCardNumber int `gorm:"-" json:"identity_card_number"`
}

func (premiumRequest *PremiumRequest) BeforeCreate(tx *gorm.DB) (err error) {
	premiumRequest.ID = uuid.New()
	premiumRequest.Status = PremiumRequestStatus(ReportStatusPending)
	return
}

func (r *PremiumRequest) BeforeSave(tx *gorm.DB) (err error) {
	if r.IdentityCardNumber != 0 {
		r.EncryptedIDCard, err = utils.EncryptInt(r.IdentityCardNumber)
	}
	return
}

func (r *PremiumRequest) AfterFind(tx *gorm.DB) (err error) {
	if len(r.EncryptedIDCard) > 0 {
		r.IdentityCardNumber, err = utils.DecryptInt(r.EncryptedIDCard)
	}
	return
}
