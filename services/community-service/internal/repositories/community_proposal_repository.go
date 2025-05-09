package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommunityProposalRepository defines the interface for interacting with community proposal data.
type CommunityProposalRepository interface {
	CreateCommunityProposal(proposal *models.CommunityProposal) error
	GetCommunityProposalByID(proposalID uuid.UUID) (*models.CommunityProposal, error)
	UpdateCommunityProposalStatus(proposalID uuid.UUID, status models.CommunityProposalStatus) error
	// TODO: Add methods for listing proposals (e.g., GetAll, GetByStatus, GetByUserID if UserID is added to model)
}

// GormCommunityProposalRepository is the GORM implementation of CommunityProposalRepository.
type GormCommunityProposalRepository struct {
	db *gorm.DB
}

// NewGormCommunityProposalRepository creates a new GormCommunityProposalRepository.
func NewGormCommunityProposalRepository(db *gorm.DB) CommunityProposalRepository {
	return &GormCommunityProposalRepository{db: db}
}

// CreateCommunityProposal creates a new community proposal in the database.
func (r *GormCommunityProposalRepository) CreateCommunityProposal(proposal *models.CommunityProposal) error {
	return r.db.Create(proposal).Error
}

// GetCommunityProposalByID retrieves a community proposal by its ID.
// It preloads the Categories associated with the proposal.
func (r *GormCommunityProposalRepository) GetCommunityProposalByID(proposalID uuid.UUID) (*models.CommunityProposal, error) {
	var proposal models.CommunityProposal
	err := r.db.Preload("Categories").First(&proposal, "id = ?", proposalID).Error
	if err != nil {
		return nil, err
	}
	return &proposal, nil
}

// UpdateCommunityProposalStatus updates the status of an existing community proposal.
func (r *GormCommunityProposalRepository) UpdateCommunityProposalStatus(proposalID uuid.UUID, status models.CommunityProposalStatus) error {
	return r.db.Model(&models.CommunityProposal{}).Where("id = ?", proposalID).Update("status", status).Error
}
