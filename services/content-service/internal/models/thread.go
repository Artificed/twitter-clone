package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReplyPermission string

const (
	Everyone  ReplyPermission = "Everyone"
	Following ReplyPermission = "Following"
	Verified  ReplyPermission = "Verified"
)

type Thread struct {
	ID                uuid.UUID       `json:"id" gorm:"primary_key;type:uuid;"`
	UserID            uuid.UUID       `json:"user_id" gorm:"type:uuid"`
	CommunityID       *uuid.UUID      `json:"community_id" gorm:"type:uuid;index"`
	ParentThreadID    *uuid.UUID      `json:"parent_thread_id" gorm:"type:uuid"`
	ParentReplyID     *uuid.UUID      `json:"parent_reply_id" gorm:"type:uuid"`
	Content           string          `json:"content" gorm:"type:text"`
	ReplyPermission   ReplyPermission `json:"reply_permission" gorm:"type:varchar(20)"`
	IsAdvertisement   bool            `json:"is_advertisement" gorm:"default:false"`
	ScheduledPostTime *time.Time      `json:"scheduled_post_time"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	// --- Relationships ---
	// Assuming a Community model exists
	// Community    *Community        `gorm:"foreignKey:CommunityID;references:ID"`
	ParentThread *Thread           `gorm:"foreignKey:ParentThreadID;references:ID"`
	Replies      []Thread          `gorm:"foreignKey:ParentThreadID"`
	Medias       []ThreadMedia     `gorm:"foreignKey:ThreadID"`
	Poll         *Poll             `gorm:"foreignKey:ThreadID"`
	Hashtags     []*Hashtag        `gorm:"many2many:thread_hashtags;"`
	Categories   []*ThreadCategory `gorm:"many2many:thread_category_mappings;joinForeignKey:ThreadID;joinReferences:CategoryID"`
}

func (thread *Thread) BeforeCreate(tx *gorm.DB) (err error) {
	if thread.ID == uuid.Nil {
		thread.ID = uuid.New()
	}
	return
}
