package services

import (
	"errors"
	"net/http"

	ldapclient "github.com/safebucket/safebucket/internal/auth/ldap"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	h "github.com/safebucket/safebucket/internal/helpers"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/sql"

	"go.uber.org/zap"
)

func (s AuthService) LDAPLogin(
	isSecure bool,
	logger *zap.Logger,
	providerKey string,
	body models.AuthExternalLoginBody,
) (handlers.AuthFlowResult, error) {
	provider, ok := s.Providers[providerKey]
	if !ok || provider.Type != models.LDAPProviderType {
		return handlers.AuthFlowResult{}, apierrors.New(http.StatusNotFound, apierrors.CodeProviderNotFound)
	}

	if !h.IsDomainAllowed(body.Email, provider.Domains) {
		logger.Debug("Domain not allowed for LDAP provider", zap.String("provider", providerKey))
		return handlers.AuthFlowResult{}, apierrors.New(http.StatusForbidden, apierrors.CodeForbidden)
	}

	ldapUser, err := ldapclient.AuthenticateAndFetch(*provider.LDAPConfig, body.Email, body.Password)
	if err != nil {
		return handlers.AuthFlowResult{}, mapLDAPAuthError(logger, providerKey, err)
	}

	email := models.NormalizeEmail(ldapUser.Email)
	subject := ldapUser.UniqueID
	if subject == "" {
		logger.Warn("LDAP entry has no unique ID attribute, identifying the user by email",
			zap.String("provider", providerKey), zap.String("dn", ldapUser.DN))
		subject = email
	}

	user, err := sql.ResolveIdentity(logger, s.DB, models.UserIdentity{
		ProviderKey:  providerKey,
		ProviderType: models.LDAPProviderType,
		Subject:      subject,
	}, models.User{Email: email})
	if err != nil {
		return handlers.AuthFlowResult{}, identityError(logger, providerKey, err)
	}

	return s.finalizeLogin(isSecure, logger, &user, providerKey)
}

func mapLDAPAuthError(logger *zap.Logger, providerKey string, err error) error {
	if errors.Is(err, ldapclient.ErrInvalidCredentials) {
		return apierrors.New(http.StatusUnauthorized, apierrors.CodeInvalidCredentials)
	}
	logger.Error("LDAP provider error",
		zap.String("provider", providerKey),
		zap.Error(err),
	)
	return apierrors.New(http.StatusServiceUnavailable, apierrors.CodeAuthProviderUnavailable)
}
