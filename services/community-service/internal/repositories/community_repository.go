package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityRepository interface {
	Create(community *models.Community) error
	GetByID(id uuid.UUID) (*models.Community, error)
	Update(community *models.Community) error
	FindAll(limit, offset int) ([]*models.Community, int64, error)
	Search(query string, limit, offset int) ([]*models.Community, int64, error)
	FindManyByIDs(ids []uuid.UUID, limit, offset int) ([]*models.Community, int64, error)
	FindJoinedByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error)             // New method
	FindPendingJoinRequestByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error) // New method for pending requests
	GetCommunityDetailsWithMemberCount(communityID uuid.UUID) (*models.Community, int64, error)             // New method to fetch community details and member count
	FindMembersByCommunityID(communityID uuid.UUID) ([]*models.CommunityMember, error)
	FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) // New method to fetch community members by community ID with pagination support
}

type communityRepository struct {
	db *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) CommunityRepository {
	return &communityRepository{db: db}
}

func (r *communityRepository) Create(community *models.Community) error {
	if community.ID == uuid.Nil {
		community.ID = uuid.New()
	}
	return r.db.Create(community).Error
}

func (r *communityRepository) GetByID(id uuid.UUID) (*models.Community, error) {
	var community models.Community
	err := r.db.First(&community, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &community, nil
}

func (r *communityRepository) Update(community *models.Community) error {
	return r.db.Save(community).Error
}

func (r *communityRepository) FindAll(limit, offset int) ([]*models.Community, int64, error) {
	var communities []*models.Community
	var total int64

	query := r.db.Model(&models.Community{})

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&communities).Error
	return communities, total, err
}

func (r *communityRepository) Search(queryText string, limit, offset int) ([]*models.Community, int64, error) {
	var communities []*models.Community
	var total int64

	dbQuery := r.db.Model(&models.Community{}).Where("name LIKE ? OR description LIKE ?", "%"+queryText+"%", "%"+queryText+"%")

	err := dbQuery.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = dbQuery.Limit(limit).Offset(offset).Find(&communities).Error
	return communities, total, err
}

func (r *communityRepository) FindManyByIDs(ids []uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	var communities []*models.Community
	var total int64

	if len(ids) == 0 {
		return communities, 0, nil
	}

	query := r.db.Model(&models.Community{}).Where("id IN ?", ids)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&communities).Error
	return communities, total, err
}

func (r *communityRepository) FindJoinedByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	var communities []*models.Community
	var total int64

	dbQuery := r.db.Model(&models.Community{}).
		Joins("JOIN community_members cm ON cm.community_id = communities.id").
		Where("cm.user_id = ?", userID)

	err := dbQuery.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = dbQuery.Limit(limit).Offset(offset).Find(&communities).Error
	return communities, total, err
}

func (r *communityRepository) FindPendingJoinRequestByUserID(userID uuid.UUID, limit, offset int) ([]*models.Community, int64, error) {
	var communities []*models.Community
	var total int64

	dbQuery := r.db.Model(&models.Community{}).
		Joins("JOIN community_join_requests cjr ON cjr.community_id = communities.id").
		Where("cjr.user_id = ? AND LOWER(cjr.status) = ?", userID, "pending")

	err := dbQuery.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = dbQuery.Limit(limit).Offset(offset).Order("communities.created_at DESC").Find(&communities).Error
	return communities, total, err
}

// Add a method to fetch community details and member count
func (r *communityRepository) GetCommunityDetailsWithMemberCount(communityID uuid.UUID) (*models.Community, int64, error) {
	var community models.Community
	var memberCount int64

	err := r.db.Model(&models.Community{}).
		Where("id = ?", communityID).
		First(&community).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, nil
		}
		return nil, 0, err
	}

	err = r.db.Model(&models.CommunityMember{}).
		Where("community_id = ?", communityID).
		Count(&memberCount).Error
	if err != nil {
		return nil, 0, err
	}

	return &community, memberCount, nil
}

// Add FindMembersByCommunityID method to the CommunityRepository interface
func (r *communityRepository) FindMembersByCommunityID(communityID uuid.UUID) ([]*models.CommunityMember, error) {
	var members []*models.CommunityMember
	result := r.db.Where("community_id = ?", communityID).Find(&members)
	if result.Error != nil {
		return nil, result.Error
	}
	return members, nil
}

// Add FindByCommunityID method to the CommunityRepository interface
func (r *communityRepository) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	var members []*models.CommunityMember
	var total int64

	err := r.db.Model(&models.CommunityMember{}).
		Where("community_id = ?", communityID).
		Count(&total).
		Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Model(&models.CommunityMember{}).
		Where("community_id = ?", communityID).
		Limit(limit).
		Offset(offset).
		Find(&members).
		Error
	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}
