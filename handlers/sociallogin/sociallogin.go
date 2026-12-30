package sociallogin

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// connectFlowKey holds the connect flow a signed-in user started, so the
// callback links only for the user who started it (spec 04, amendment
// 2026-12-30, decision 2).
const connectFlowKey = "connect_flow"

type connectFlow struct {
	Provider social.Provider `json:"provider"`
	UserID   int64           `json:"user_id"`
}

// Redirect starts a sign-in, or, for a signed-in user, a connect flow for
// the provider.
func Redirect(r *web.Request) *web.Response {
	provider := social.Provider(r.PathValue("provider"))
	if user := models.CurrentUser(r); user != nil {
		r.Session().Put(connectFlowKey, connectFlow{Provider: provider, UserID: user.ID})
	} else {
		r.Session().Forget(connectFlowKey)
	}

	return social.Redirect(r, provider)
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	flow, started := r.Session().Pull[connectFlow](connectFlowKey)
	current := models.CurrentUser(r)
	if errors.Is(err, social.ErrDenied) {
		if current != nil {
			return web.Redirect("/teams").With("error", "Connecting was cancelled.")
		}
		return web.Redirect("/login").With("error", "Login was cancelled.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if current != nil {
		if !started || flow.Provider != profile.Provider || flow.UserID != current.ID {
			return web.Redirect("/teams").With("error", "That sign-in wasn't started from this account, so nothing was connected.")
		}
		return connect(r, current, profile)
	}

	user, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect("/login").With("error", "We couldn't confirm your email address.")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/teams")
}

// connect links the provider account to the signed-in user, whatever email
// it reports. A provider account linked to someone else is never moved.
func connect(r *web.Request, user *models.User, profile *social.Profile) *web.Response {
	label := models.ProviderLabel(profile.Provider)
	linked, err := linkedUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if linked != nil && linked.ID == user.ID {
		return web.Redirect("/teams").With("status", "Your "+label+" account is already connected.")
	}
	if linked != nil {
		return web.Redirect("/teams").With("error", "That "+label+" account is already linked to another account.")
	}

	account := models.SocialAccount{UserID: user.ID, Provider: profile.Provider, ProviderID: profile.ID}
	if err := model.Create(r, &account); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams").With("status", label+" connected. You can now sign in with "+label+".")
}

func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	// A provider account seen before signs in as its user, whatever its email
	// says now, so changing the email at a provider can't split the account.
	user, err := linkedUser(ctx, profile)
	if user != nil || err != nil {
		return user, err
	}

	user, err = userByVerifiedEmail(ctx, profile)
	if user == nil || err != nil {
		return user, err
	}

	account := models.SocialAccount{UserID: user.ID, Provider: profile.Provider, ProviderID: profile.ID}
	if err := model.Create(ctx, &account); err != nil {
		return nil, err
	}

	return user, nil
}

// linkedUser returns the user this provider account is linked to, or nil.
func linkedUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	account, err := model.Query[models.SocialAccount]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user, err := model.Query[models.User]().WhereEq("id", account.UserID).First(ctx)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// userByVerifiedEmail finds the user with the profile's verified email, or
// creates one, for a provider account that isn't linked yet. It returns nil
// when the provider reports no verified email.
func userByVerifiedEmail(ctx context.Context, profile *social.Profile) (*models.User, error) {
	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	// Providers can report the same address with different casing.
	user, err := model.Query[models.User]().
		WhereRaw("lower(email) = ?", strings.ToLower(email)).
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		if err := model.Update(ctx, &user, db.Values{"password": nil, "email_verified_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		if err := model.Update(ctx, &user, db.Values{"provider": profile.Provider, "provider_id": profile.ID}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
