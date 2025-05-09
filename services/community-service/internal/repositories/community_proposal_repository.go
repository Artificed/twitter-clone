package repositories

import (
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommunityProposalRepository defines the interface for interacting with community proposal data.
type CommunityProposalRepository interface {
	CreateCommunityProposal(proposal *models.CommunityProposal, categoryIDs []uuid.UUID) error // Corrected signature
	GetCommunityProposalByID(proposalID uuid.UUID) (*models.CommunityProposal, error)
	FindMappingsByProposalID(proposalID uuid.UUID) ([]models.CommunityProposalCategoryMapping, error)
	GetAllCommunityProposals() ([]models.CommunityProposal, error)
	UpdateCommunityProposalStatus(proposalID uuid.UUID, status models.CommunityProposalStatus) error
}

// GormCommunityProposalRepository is the GORM implementation of CommunityProposalRepository.
type GormCommunityProposalRepository struct {
	db *gorm.DB
}

// NewGormCommunityProposalRepository creates a new GormCommunityProposalRepository.
func NewGormCommunityProposalRepository(db *gorm.DB) CommunityProposalRepository {
	return &GormCommunityProposalRepository{db: db}
}

// CreateCommunityProposal creates a new community proposal and its category mappings.
func (r *GormCommunityProposalRepository) CreateCommunityProposal(proposal *models.CommunityProposal, categoryIDs []uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// The BeforeCreate hook on models.CommunityProposal handles setting proposal.ID if nil.
		if err := tx.Create(proposal).Error; err != nil {
			return fmt.Errorf("failed to create proposal core: %w", err)
		}

		if len(categoryIDs) > 0 {
			mappings := make([]models.CommunityProposalCategoryMapping, len(categoryIDs))
			for i, catID := range categoryIDs {
				mappings[i] = models.CommunityProposalCategoryMapping{
					CommunityProposalID: proposal.ID, // proposal.ID is now set by GORM/hook
					CommunityCategoryID: catID,
				}
			}
			// Create the mapping records in the join table
			if err := tx.Create(&mappings).Error; err != nil {
				return fmt.Errorf("failed to create proposal category mappings: %w", err)
			}
		}
		return nil
	})
}

// GetCommunityProposalByID retrieves a community proposal by its ID.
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

// FindMappingsByProposalID retrieves all category mappings for a given proposal ID.
func (r *GormCommunityProposalRepository) FindMappingsByProposalID(proposalID uuid.UUID) ([]models.CommunityProposalCategoryMapping, error) {
	var mappings []models.CommunityProposalCategoryMapping
	// The table name for CommunityProposalCategoryMapping is defined by its TableName() method.
	// GORM will use that. We just need to filter by community_proposal_id.
	err := r.db.Where("community_proposal_id = ?", proposalID).Find(&mappings).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find category mappings for proposal %s: %w", proposalID, err)
	}
	return mappings, nil
}

func (r *GormCommunityProposalRepository) GetAllCommunityProposals() ([]models.CommunityProposal, error) {
	var proposals []models.CommunityProposal
	// Fetch all records, order by creation date or another relevant field if desired
	err := r.db.Model(&models.CommunityProposal{}).Order("created_at DESC").Find(&proposals).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get all community proposals: %w", err)
	}
	return proposals, nil
}
