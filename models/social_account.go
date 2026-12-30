package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/model"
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

// Providers are the sign-in providers the app offers, in menu order.
var Providers = []social.Provider{social.GitHub, "discord"}

// ProviderLabel is the provider's display name.
func ProviderLabel(provider social.Provider) string {
	switch provider {
	case social.GitHub:
		return "GitHub"
	case "discord":
		return "Discord"
	}

	return string(provider)
}

// UnlinkedProviders returns the providers the user has no linked account for.
func UnlinkedProviders(ctx context.Context, userID int64) ([]social.Provider, error) {
	accounts, err := model.Query[SocialAccount]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	var unlinked []social.Provider
	for _, provider := range Providers {
		if !slices.ContainsFunc(accounts, func(a SocialAccount) bool { return a.Provider == provider }) {
			unlinked = append(unlinked, provider)
		}
	}

	return unlinked, nil
}
