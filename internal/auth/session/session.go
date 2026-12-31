package session

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/cache"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	h "github.com/safebucket/safebucket/internal/helpers"
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func GenerateTokens(
	authConfig models.AuthConfig,
	user *models.User,
	providerKey string,
) (string, TokenPair, error) {
	sid := uuid.New().String()

	accessToken, err := h.NewAccessToken(
		authConfig.TokenSecret,
		user,
		providerKey,
		sid,
	)
	if err != nil {
		return "", TokenPair{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeGenerateAccessTokenFailed)
	}

	refreshToken, err := h.NewRefreshToken(
		authConfig.TokenSecret,
		user,
		providerKey,
		sid,
	)
	if err != nil {
		return "", TokenPair{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeGenerateRefreshTokenFailed)
	}

	return sid, TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func Start(
	logger *zap.Logger,
	authConfig models.AuthConfig,
	c cache.ICache,
	user *models.User,
	providerKey string,
) (TokenPair, error) {
	sid, tokens, err := GenerateTokens(authConfig, user, providerKey)
	if err != nil {
		logger.Error("Failed to generate session tokens", zap.Error(err))
		return TokenPair{}, err
	}

	if err = cache.CreateSession(c, user.ID.String(), sid); err != nil {
		logger.Error("Failed to create session", zap.Error(err))
		return TokenPair{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}

	return tokens, nil
}
