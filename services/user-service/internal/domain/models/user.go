package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                     uuid.UUID  `json:"id" gorm:"primary_key;type:uuid;"`
	Name                   string     `json:"name"`
	Username               string     `json:"username"`
	Email                  string     `json:"email"`
	PasswordHash           string     `json:"password_hash"`
	Gender                 string     `json:"gender"`
	ProfileImage           string     `json:"profile_image_url"`
	BannerImage            string     `json:"banner_image_url"`
	DateOfBirth            time.Time  `json:"date_of_birth"`
	Bio                    string     `json:"bio"`
	IsAdmin                bool       `json:"is_admin"`
	IsVerified             bool       `json:"is_verified"`
	IsActive               bool       `json:"is_active"`
	IsBanned               bool       `json:"is_banned"`
	IsPrivate              bool       `json:"is_private" gorm:"default:false"`
	PinnedThreadID         *uuid.UUID `json:"pinned_thread_id"`
	PinnedReplyID          *uuid.UUID `json:"pinned_reply_id"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	LastLoginAt            *time.Time `json:"last_login_at"`
	SubscribedToNewsletter bool       `json:"subscribed_to_newsletter" gorm:"default:false"`
	DisplayFontSize        string     `json:"display_font_size" gorm:"default:'medium'"`
	DisplayFontColor       string     `json:"display_font_color" gorm:"default:'#000000'"`
	NotifyOnLike           bool       `json:"notify_on_like" gorm:"default:true"`
	NotifyOnRepost         bool       `json:"notify_on_repost" gorm:"default:true"`
	NotifyOnFollow         bool       `json:"notify_on_follow" gorm:"default:true"`
	NotifyOnMention        bool       `json:"notify_on_mention" gorm:"default:true"`
	NotifyOnCommunity      bool       `json:"notify_on_community" gorm:"default:true"` 
}

func (user *User) BeforeCreate(tx *gorm.DB) (err error) {
	user.ID = uuid.New()
	return
}
