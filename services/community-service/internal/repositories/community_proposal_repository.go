package repositories

import (
	"fmt"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityProposalRepository interface {
	CreateCommunityProposal(proposal *models.CommunityProposal, categoryIDs []uuid.UUID) error
	GetCommunityProposalByID(proposalID uuid.UUID) (*models.CommunityProposal, error)
	FindMappingsByProposalID(proposalID uuid.UUID) ([]models.CommunityProposalCategoryMapping, error)
	GetAllCommunityProposals() ([]models.CommunityProposal, error)
	UpdateCommunityProposalStatus(proposalID uuid.UUID, status models.CommunityProposalStatus) error
}

type GormCommunityProposalRepository struct {
	db *gorm.DB
}

func NewGormCommunityProposalRepository(db *gorm.DB) CommunityProposalRepository {
	return &GormCommunityProposalRepository{db: db}
}

func (r *GormCommunityProposalRepository) CreateCommunityProposal(proposal *models.CommunityProposal, categoryIDs []uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(proposal).Error; err != nil {
			return fmt.Errorf("failed to create proposal core: %w", err)
		}

		if len(categoryIDs) > 0 {
			mappings := make([]models.CommunityProposalCategoryMapping, len(categoryIDs))
			for i, catID := range categoryIDs {
				mappings[i] = models.CommunityProposalCategoryMapping{
					CommunityProposalID: proposal.ID,
					CommunityCategoryID: catID,
				}
			}
			if err := tx.Create(&mappings).Error; err != nil {
				return fmt.Errorf("failed to create proposal category mappings: %w", err)
			}
		}
		return nil
	})
}

func (r *GormCommunityProposalRepository) GetCommunityProposalByID(proposalID uuid.UUID) (*models.CommunityProposal, error) {
	var proposal models.CommunityProposal
	err := r.db.First(&proposal, "id = ?", proposalID).Error
	if err != nil {
		return nil, err
	}
	return &proposal, nil
}

func (r *GormCommunityProposalRepository) UpdateCommunityProposalStatus(proposalID uuid.UUID, status models.CommunityProposalStatus) error {
	return r.db.Model(&models.CommunityProposal{}).Where("id = ?", proposalID).Update("status", status).Error
}

func (r *GormCommunityProposalRepository) FindMappingsByProposalID(proposalID uuid.UUID) ([]models.CommunityProposalCategoryMapping, error) {
	var mappings []models.CommunityProposalCategoryMapping
	err := r.db.Where("community_proposal_id = ?", proposalID).Find(&mappings).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find category mappings for proposal %s: %w", proposalID, err)
	}
	return mappings, nil
}

func (r *GormCommunityProposalRepository) GetAllCommunityProposals() ([]models.CommunityProposal, error) {
	var proposals []models.CommunityProposal
	err := r.db.Model(&models.CommunityProposal{}).Order("created_at DESC").Find(&proposals).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get all community proposals: %w", err)
	}
	return proposals, nil
}
