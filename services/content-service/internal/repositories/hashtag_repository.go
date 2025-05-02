package repositories

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type HashtagRepository struct {
	db *gorm.DB
}

func NewHashtagRepository(db *gorm.DB) *HashtagRepository {
	return &HashtagRepository{db: db}
}

func (r *HashtagRepository) Create(hashtag *models.Hashtag) (*models.Hashtag, error) {
	err := r.db.Create(hashtag).Error
	return hashtag, err
}

func (r *HashtagRepository) FindByID(id uuid.UUID) (*models.Hashtag, error) {
	var hashtag models.Hashtag
	err := r.db.First(&hashtag, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &hashtag, nil
}

func (r *HashtagRepository) FindByText(text string) (*models.Hashtag, error) {
	var hashtag models.Hashtag
	err := r.db.Where("text = ?", text).First(&hashtag).Error
	if err != nil {
		return nil, err
	}
	return &hashtag, nil
}

func (r *HashtagRepository) FindAll() ([]models.Hashtag, error) {
	var hashtags []models.Hashtag
	err := r.db.Find(&hashtags).Error
	return hashtags, err
}

func (r *HashtagRepository) FindOrCreate(hashtag *models.Hashtag) (*models.Hashtag, error) {
	err := r.db.FirstOrCreate(hashtag, models.Hashtag{Text: hashtag.Text}).Error
	return hashtag, err
}

func (r *HashtagRepository) FindTrending(limit int) ([]dto.TrendingHashtag, error) {
    var results []dto.TrendingHashtag

    err := r.db.Table("hashtags"). 
                    Select("hashtags.text, count(thread_hashtags.hashtag_id) as usage_count").
                    Joins("join thread_hashtags on thread_hashtags.hashtag_id = hashtags.id").
                    Group("hashtags.id, hashtags.text").           
                    Scan(&results).Error      
    if err != nil {
        return nil, err
    }
    return results, nil
}