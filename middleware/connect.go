package middleware

import (
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/models"
)

// ConnectOption is a provider the signed-in user can still connect.
type ConnectOption struct {
	Provider string
	Label    string
}

// ShareConnect shares the providers the signed-in user hasn't linked yet, so
// the account menu can offer to connect them (spec 04, amendment 2026-12-30).
func ShareConnect(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	unlinked, err := models.UnlinkedProviders(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]ConnectOption, 0, len(unlinked))
	for _, provider := range unlinked {
		options = append(options, ConnectOption{Provider: string(provider), Label: models.ProviderLabel(provider)})
	}

	return next(view.Share(r, "connect", options))
}
