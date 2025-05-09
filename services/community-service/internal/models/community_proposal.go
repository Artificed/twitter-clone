package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityProposalStatus string

const (
	ProposalStatusPending  CommunityProposalStatus = "pending"
	ProposalStatusApproved CommunityProposalStatus = "approved"
	ProposalStatusRejected CommunityProposalStatus = "rejected"
)

type CommunityProposal struct {
	ID          uuid.UUID               `gorm:"type:uuid;primary_key"`
	Name        string                  `gorm:"type:varchar(255);not null"`
	Description string                  `gorm:"type:text;not null"`
	LogoURL     string                  `gorm:"type:varchar(255)"`
	BannerURL   string                  `gorm:"type:varchar(255)"`
	Rules       string                  `gorm:"type:text"`
	Status      CommunityProposalStatus `gorm:"type:varchar(50);not null;default:'pending'"`
	CreatedAt   time.Time               `gorm:"autoCreateTime"`
	UpdatedAt   time.Time               `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt          `gorm:"index"`
}

// BeforeCreate will set a UUID for the CommunityProposal if it's not already set.
func (cp *CommunityProposal) BeforeCreate(tx *gorm.DB) (err error) {
	if cp.ID == uuid.Nil {
		cp.ID = uuid.New()
	}
	return
}

type CommunityProposalCategoryMapping struct {
	CommunityProposalID uuid.UUID `gorm:"type:uuid;primaryKey"`
	CommunityCategoryID uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt           time.Time
}

func (m *CommunityProposalCategoryMapping) TableName() string {
	return "community_proposal_categories"
}
