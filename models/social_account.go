package models

import (
	"time"

	"go.laravel.com/auth/social"
)

// SocialAccount links a user to one OAuth provider account. Each provider
// account belongs to exactly one user.
type SocialAccount struct {
	ID         int64           `json:"id"`
	UserID     int64           `json:"user_id"`
	Provider   social.Provider `json:"provider"`
	ProviderID string          `json:"-"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (SocialAccount) TableName() string {
	return "social_accounts"
}
