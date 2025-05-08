package repositories

import (
	"errors"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommunityMemberRepository interface {
	Create(member *models.CommunityMember) error
	GetByCommunityIDAndUserID(communityID, userID uuid.UUID) (*models.CommunityMember, error)
	FindByUserID(userID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error)
	FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error)
	FindByCommunityIDAndRole(communityID uuid.UUID, role string, limit, offset int) ([]*models.CommunityMember, int64, error)
	UpdateRole(communityID, userID uuid.UUID, newRole string) error
	Delete(communityID, userID uuid.UUID) error
	CountByCommunityID(communityID uuid.UUID) (int64, error)
	CountByCommunityIDAndRole(communityID uuid.UUID, role string) (int64, error)
}

type communityMemberRepository struct {
	db *gorm.DB
}

func NewCommunityMemberRepository(db *gorm.DB) CommunityMemberRepository {
	return &communityMemberRepository{db: db}
}

func (r *communityMemberRepository) Create(member *models.CommunityMember) error {
	if member.ID == uuid.Nil {
		member.ID = uuid.New()
	}
	return r.db.Create(member).Error
}

func (r *communityMemberRepository) GetByCommunityIDAndUserID(communityID, userID uuid.UUID) (*models.CommunityMember, error) {
	var member models.CommunityMember
	err := r.db.First(&member, "community_id = ? AND user_id = ?", communityID, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &member, nil
}

func (r *communityMemberRepository) FindByUserID(userID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	var members []*models.CommunityMember
	var total int64

	query := r.db.Model(&models.CommunityMember{}).Where("user_id = ?", userID)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&members).Error
	return members, total, err
}

func (r *communityMemberRepository) FindByCommunityID(communityID uuid.UUID, limit, offset int) ([]*models.CommunityMember, int64, error) {
	var members []*models.CommunityMember
	var total int64

	query := r.db.Model(&models.CommunityMember{}).Where("community_id = ?", communityID)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&members).Error
	return members, total, err
}

func (r *communityMemberRepository) FindByCommunityIDAndRole(communityID uuid.UUID, role string, limit, offset int) ([]*models.CommunityMember, int64, error) {
	var members []*models.CommunityMember
	var total int64

	query := r.db.Model(&models.CommunityMember{}).Where("community_id = ? AND LOWER(role) = LOWER(?)", communityID, role)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&members).Error
	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

func (r *communityMemberRepository) UpdateRole(communityID, userID uuid.UUID, newRole string) error {
	return r.db.Model(&models.CommunityMember{}).Where("community_id = ? AND user_id = ?", communityID, userID).Update("role", newRole).Error
}

func (r *communityMemberRepository) Delete(communityID, userID uuid.UUID) error {
	return r.db.Delete(&models.CommunityMember{}, "community_id = ? AND user_id = ?", communityID, userID).Error
}

func (r *communityMemberRepository) CountByCommunityID(communityID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.CommunityMember{}).Where("community_id = ?", communityID).Count(&count).Error
	return count, err
}

func (r *communityMemberRepository) CountByCommunityIDAndRole(communityID uuid.UUID, role string) (int64, error) {
	var count int64
	err := r.db.Model(&models.CommunityMember{}).Where("community_id = ? AND role = ?", communityID, role).Count(&count).Error
	return count, err
}
