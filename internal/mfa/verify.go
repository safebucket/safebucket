package mfa

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/cache"
	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	h "github.com/safebucket/safebucket/internal/helpers"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func CheckRateLimit(logger *zap.Logger, c cache.ICache, userID uuid.UUID) error {
	attempts, err := cache.GetMFAAttempts(c, userID.String())
	if err != nil {
		logger.Error("Rate limit check failed, denying request", zap.Error(err))
		return apierrors.New(http.StatusServiceUnavailable, apierrors.CodeServiceUnavailable)
	}

	if attempts >= configuration.MFAMaxAttempts {
		logger.Warn("MFA rate limit exceeded",
			zap.String("user_id", userID.String()),
			zap.Int("attempts", attempts))
		return apierrors.New(http.StatusTooManyRequests, apierrors.CodeMFARateLimited)
	}
	return nil
}

func RecordFailedAttempt(logger *zap.Logger, c cache.ICache, userID uuid.UUID) {
	if err := cache.IncrementMFAAttempts(c, userID.String()); err != nil {
		logger.Error("Failed to increment MFA attempts", zap.Error(err))
	}
	logger.Warn("Invalid MFA code", zap.String("user_id", userID.String()))
}

func ConsumeCode(logger *zap.Logger, c cache.ICache, userID, deviceID uuid.UUID, code string) error {
	unused, err := cache.MarkTOTPCodeUsed(c, deviceID.String(), code)
	if err != nil {
		logger.Error("Failed to mark TOTP code as used", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeMFAVerificationFailed)
	}
	if !unused {
		logger.Warn("TOTP code replay attempt detected", zap.String("device_id", deviceID.String()))
		return apierrors.New(http.StatusUnauthorized, apierrors.CodeInvalidMFACode)
	}

	if err = cache.ResetMFAAttempts(c, userID.String()); err != nil {
		logger.Error("Failed to reset MFA attempts", zap.Error(err))
	}
	return nil
}

func VerifyCode(logger *zap.Logger, c cache.ICache, userID, deviceID uuid.UUID, secret, code string) error {
	if !h.ValidateTOTPCode(secret, code) {
		RecordFailedAttempt(logger, c, userID)
		return apierrors.New(http.StatusUnauthorized, apierrors.CodeInvalidMFACode)
	}
	return ConsumeCode(logger, c, userID, deviceID, code)
}
