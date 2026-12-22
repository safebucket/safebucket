package mfa

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	h "github.com/safebucket/safebucket/internal/helpers"
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func HandleMFARequired(
	logger *zap.Logger,
	authConfig models.AuthConfig,
	user *models.User,
	providerKey string,
) (string, error) {
	restrictedToken, err := h.NewRestrictedAccessToken(
		authConfig.TokenSecret,
		user,
		providerKey,
		configuration.AudienceMFALogin,
		false,
		nil,
	)
	if err != nil {
		logger.Error("Failed to generate restricted access token", zap.Error(err))
		return "", apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	return restrictedToken, nil
}

func ContinueMFAReset(
	logger *zap.Logger,
	authConfig models.AuthConfig,
	isSecure bool,
	user *models.User,
	providerKey string,
	challengeID *uuid.UUID,
) (handlers.AuthFlowResult, error) {
	restrictedToken, err := h.NewRestrictedAccessToken(
		authConfig.TokenSecret,
		user,
		providerKey,
		configuration.AudienceMFAReset,
		true,
		challengeID,
	)
	if err != nil {
		logger.Error("Failed to generate restricted access token", zap.Error(err))
		return handlers.AuthFlowResult{}, apierrors.New(
			http.StatusInternalServerError,
			apierrors.CodeTokenGenerationFailed,
		)
	}

	return handlers.AuthFlowResult{
		Status:  http.StatusOK,
		Body:    models.AuthLoginResponse{},
		Cookies: handlers.BuildMFACookie(isSecure, restrictedToken),
	}, nil
}
