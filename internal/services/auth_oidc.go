package services

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/safebucket/safebucket/internal/activity"
	"github.com/safebucket/safebucket/internal/auth/rolemapping"
	"github.com/safebucket/safebucket/internal/auth/session"
	"github.com/safebucket/safebucket/internal/cache"
	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	h "github.com/safebucket/safebucket/internal/helpers"
	"github.com/safebucket/safebucket/internal/mfa"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/outbox"
	"github.com/safebucket/safebucket/internal/rbac"
	"github.com/safebucket/safebucket/internal/sql"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

func (s AuthService) OpenIDBegin(providerName, state, nonce, verifier string) (string, error) {
	provider, ok := s.Providers[providerName]
	if !ok || provider.Type != models.OIDCProviderType {
		return "", apierrors.New(http.StatusNotFound, apierrors.CodeProviderNotFound)
	}

	url := provider.OauthConfig.AuthCodeURL(
		state, oidc.Nonce(nonce), oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
	)
	return url, nil
}

func (s AuthService) OpenIDCallback(
	ctx context.Context, logger *zap.Logger, providerKey, code, nonce, verifier string,
) (models.OIDCCallbackResult, error) {
	provider, ok := s.Providers[providerKey]
	if !ok || provider.Type != models.OIDCProviderType {
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusNotFound, apierrors.CodeProviderNotFound)
	}

	oauth2Token, err := provider.OauthConfig.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		logger.Error("Failed to exchange OAuth2 token", zap.Error(err))
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusBadRequest, apierrors.CodeOAuthExchangeFailed)
	}

	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusBadRequest, apierrors.CodeIDTokenMissing)
	}

	idToken, err := provider.Verifier.Verify(ctx, rawIDToken)
	if err != nil {
		logger.Error("Failed to verify ID token", zap.Error(err))
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusUnauthorized, apierrors.CodeIDTokenVerifyFailed)
	}

	if idToken.Nonce != nonce {
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusBadRequest, apierrors.CodeOIDCNonceMismatch)
	}

	userInfo, err := provider.Provider.UserInfo(ctx, oauth2.StaticTokenSource(oauth2Token))
	if err != nil {
		logger.Error("Failed to get user info from provider", zap.Error(err))
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusBadGateway, apierrors.CodeOAuthUserinfoFailed)
	}

	if userInfo.Subject != idToken.Subject {
		logger.Warn("OIDC userinfo sub doesn't match token sub", zap.String("provider", providerKey))
		return models.OIDCCallbackResult{}, apierrors.New(http.StatusUnauthorized, apierrors.CodeOIDCSubjectMismatch)
	}

	if emailErr := checkOIDCEmail(logger, provider, providerKey, idToken, userInfo); emailErr != nil {
		return models.OIDCCallbackResult{}, emailErr
	}

	searchUser, found, err := sql.FindUserByIdentityProvider(
		s.DB, userInfo.Email, models.OIDCProviderType, providerKey, false,
	)
	if err != nil {
		logger.Error("Failed to look up OIDC user", zap.Error(err))
		return models.OIDCCallbackResult{}, apierrors.New(
			http.StatusInternalServerError,
			apierrors.CodeInternalServerError,
		)
	}

	firstName, lastName, ok := oidcNames(userInfo)
	if !ok {
		logger.Warn("Failed to retrieve OIDC name claims")
	}
	if !found {
		searchUser = models.User{
			FirstName:    firstName,
			LastName:     lastName,
			Email:        userInfo.Email,
			ProviderType: models.OIDCProviderType,
			ProviderKey:  providerKey,
			Role:         models.RoleUser,
		}
		if createErr := sql.CreateUserWithInvites(logger, s.DB, &searchUser); createErr != nil {
			logger.Error("Failed to create OIDC user", zap.Error(createErr))
			return models.OIDCCallbackResult{}, apierrors.New(
				http.StatusInternalServerError,
				apierrors.CodeInternalServerError,
			)
		}
	} else if ok && (searchUser.FirstName != firstName || searchUser.LastName != lastName) {
		names := models.User{FirstName: firstName, LastName: lastName}
		if updateErr := s.DB.Model(&searchUser).Updates(names).Error; updateErr != nil {
			logger.Warn("Failed to set OIDC user names",
				zap.String("user_id", searchUser.ID.String()), zap.Error(updateErr))
		}
	}

	if syncErr := s.syncOIDCRole(logger, provider, idToken, userInfo, &searchUser); syncErr != nil {
		return models.OIDCCallbackResult{}, syncErr
	}

	verifiedCount, countErr := sql.CountVerifiedMFADevices(s.DB, searchUser.ID)
	if countErr != nil {
		logger.Error("Failed to count verified MFA devices", zap.Error(countErr))
		return models.OIDCCallbackResult{}, apierrors.New(
			http.StatusInternalServerError,
			apierrors.CodeInternalServerError,
		)
	}

	if provider.MFARequired || verifiedCount > 0 {
		mfaToken, mfaErr := mfa.HandleMFARequired(logger, s.AuthConfig, &searchUser)
		if mfaErr != nil {
			return models.OIDCCallbackResult{}, mfaErr
		}
		return models.OIDCCallbackResult{MFAToken: mfaToken, MFARequired: true}, nil
	}

	return s.issueOIDCSession(logger, &searchUser, providerKey)
}

func checkOIDCEmail(
	logger *zap.Logger,
	provider configuration.Provider,
	providerKey string,
	idToken *oidc.IDToken,
	userInfo *oidc.UserInfo,
) error {
	if !h.IsDomainAllowed(userInfo.Email, provider.Domains) {
		if strings.TrimSpace(userInfo.Email) == "" {
			logger.Warn("OIDC user has no email, login rejected",
				zap.String("provider", providerKey),
				zap.String("subject", userInfo.Subject))
		} else {
			logger.Debug("Domain not allowed")
		}
		return apierrors.New(http.StatusForbidden, apierrors.CodeForbidden)
	}

	verified, present := oidcEmailVerified(userInfo, idToken)
	if (present && !verified) || (!present && provider.RequireEmailVerified) {
		logger.Warn("OIDC email is not verified, login rejected",
			zap.String("provider", providerKey),
			zap.Bool("claim_present", present))
		return apierrors.New(http.StatusForbidden, apierrors.CodeOIDCEmailNotVerified)
	}

	if !present {
		logger.Debug("OIDC provider sent no email_verified claim", zap.String("provider", providerKey))
	}

	return nil
}

func oidcEmailVerified(sources ...interface{ Claims(v any) error }) (bool, bool) {
	for _, source := range sources {
		var claims struct {
			EmailVerified json.RawMessage `json:"email_verified"`
		}
		if err := source.Claims(&claims); err != nil || claims.EmailVerified == nil ||
			string(claims.EmailVerified) == "null" {
			continue
		}

		var verified bool
		if err := json.Unmarshal(claims.EmailVerified, &verified); err == nil {
			return verified, true
		}
		var verifiedStr string
		if err := json.Unmarshal(claims.EmailVerified, &verifiedStr); err != nil {
			return false, true
		}
		verified, err := strconv.ParseBool(verifiedStr)
		return err == nil && verified, true
	}
	return false, false
}

func oidcNames(userInfo *oidc.UserInfo) (string, string, bool) {
	var claims struct {
		Name       string `json:"name"`
		GivenName  string `json:"given_name"`
		FamilyName string `json:"family_name"`
	}
	if err := userInfo.Claims(&claims); err != nil {
		return "", "", false
	}

	given := strings.TrimSpace(claims.GivenName)
	family := strings.TrimSpace(claims.FamilyName)
	if given != "" || family != "" {
		return given, family, true
	}
	return strings.TrimSpace(claims.Name), "", true
}

func (s AuthService) issueOIDCSession(
	logger *zap.Logger, user *models.User, providerKey string,
) (models.OIDCCallbackResult, error) {
	tokens, err := session.Start(logger, s.AuthConfig, s.Cache, user)
	if err != nil {
		return models.OIDCCallbackResult{}, err
	}

	action := models.Activity{
		Message: activity.UserLoggedIn,
		Object:  user.ToActivity(),
		Filter: activity.NewLogFilter(models.ActivityFields{
			Action:       activity.UserLoggedIn,
			UserID:       user.ID.String(),
			ObjectType:   rbac.ResourceUser.String(),
			ProviderType: string(models.OIDCProviderType),
			ProviderName: s.Providers[providerKey].Name,
		}),
	}
	if logErr := outbox.AddActivities(s.DB, action); logErr != nil {
		logger.Error("Failed to log login activity", zap.Error(logErr))
	}

	return models.OIDCCallbackResult{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken}, nil
}

func (s AuthService) syncOIDCRole(
	logger *zap.Logger,
	provider configuration.Provider,
	idToken *oidc.IDToken,
	userInfo *oidc.UserInfo,
	user *models.User,
) error {
	if len(provider.AdminGroups) == 0 {
		return nil
	}

	groups, err := rolemapping.OIDCGroups(provider.GroupsClaim, idToken, userInfo)
	if err != nil {
		logger.Warn("Could not read IdP groups, treating user as in no group",
			zap.String("provider", user.ProviderKey),
			zap.String("user_id", user.ID.String()),
			zap.String("claim", provider.GroupsClaim),
			zap.Error(err))
	}

	previousRole := user.Role
	newRole := rolemapping.Resolve(previousRole, groups, provider.AdminGroups)
	if newRole == previousRole {
		return nil
	}

	if previousRole == models.RoleAdmin {
		if revokeErr := cache.RevokeAllSessions(s.Cache, user.ID.String()); revokeErr != nil {
			logger.Error("Failed to revoke sessions of demoted admin", zap.Error(revokeErr))
			return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
		}
	}

	action := models.Activity{
		Message: activity.UserUpdated,
		Object:  user.ToActivity(),
		Filter: activity.NewLogFilter(models.ActivityFields{
			Action:       activity.UserUpdated,
			UserID:       user.ID.String(),
			ObjectType:   rbac.ResourceUser.String(),
			ProviderType: string(provider.Type),
			ProviderName: provider.Name,
		}),
		Changes: map[string]models.ActivityChange{
			"role": {From: string(previousRole), To: string(newRole)},
		},
	}
	txErr := s.DB.Transaction(func(tx *gorm.DB) error {
		if updateErr := tx.Model(&models.User{ID: user.ID}).Update("role", newRole).Error; updateErr != nil {
			return updateErr
		}
		return outbox.AddActivities(tx, action)
	})
	if txErr != nil {
		logger.Error("Failed to apply IdP mapped role", zap.Error(txErr))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	user.Role = newRole

	logger.Info("Role changed from IdP group mapping",
		zap.String("user_id", user.ID.String()),
		zap.String("provider", user.ProviderKey),
		zap.String("previous_role", string(previousRole)),
		zap.String("role", string(newRole)))

	return nil
}
