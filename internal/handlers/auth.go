package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	apierrors "github.com/safebucket/safebucket/internal/errors"
	h "github.com/safebucket/safebucket/internal/helpers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tracing"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

type (
	OpenIDBeginFunc    func(providerName, state, nonce, verifier string) (string, error)
	OpenIDCallbackFunc func(
		ctx context.Context, logger *zap.Logger, providerName, code, nonce, verifier string,
	) (models.OIDCCallbackResult, error)
)

func providerKeyFromURL(r *http.Request) (string, error) {
	key := chi.URLParam(r, "provider")
	if err := h.ValidateProviderName(key); err != nil {
		return "", apierrors.New(http.StatusBadRequest, apierrors.CodeInvalidProviderName)
	}
	return key, nil
}

func OpenIDBeginHandler(openidBegin OpenIDBeginFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), "handlers.OpenIDBegin")
		defer span.End()
		r = r.WithContext(ctx)

		providerName, err := providerKeyFromURL(r)
		if err != nil {
			WriteError(span, w, err)
			return
		}

		state, _ := h.RandString(16)
		nonce, _ := h.RandString(16)
		verifier := oauth2.GenerateVerifier()

		authURL, err := openidBegin(providerName, state, nonce, verifier)
		if err != nil {
			WriteError(span, w, err)
			return
		}

		h.SetCallbackCookie(w, r, "state", state)
		h.SetCallbackCookie(w, r, "nonce", nonce)
		h.SetCallbackCookie(w, r, "code_verifier", verifier)

		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

func redirectError(span trace.Span, w http.ResponseWriter, r *http.Request, webURL string, err error) {
	status, code := resolveError(err)
	recordError(span, err, status)
	http.Redirect(w, r, fmt.Sprintf("%s/auth/login?error=%s", webURL, url.QueryEscape(code)), http.StatusFound)
}

func OpenIDCallbackHandler(webURL string, cookieSecureForce bool, openidCallback OpenIDCallbackFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), "handlers.OpenIDCallback")
		defer span.End()
		r = r.WithContext(ctx)

		providerName, err := providerKeyFromURL(r)
		if err != nil {
			redirectError(span, w, r, webURL, err)
			return
		}

		state, err := r.Cookie("state")
		if err != nil {
			redirectError(span, w, r, webURL, apierrors.New(http.StatusBadRequest, apierrors.CodeOIDCStateNotFound))
			return
		}
		if r.URL.Query().Get("state") != state.Value {
			redirectError(span, w, r, webURL, apierrors.New(http.StatusBadRequest, apierrors.CodeOIDCStateMismatch))
			return
		}

		nonce, err := r.Cookie("nonce")
		if err != nil {
			redirectError(span, w, r, webURL, apierrors.New(http.StatusBadRequest, apierrors.CodeOIDCNonceNotFound))
			return
		}

		verifier, err := r.Cookie("code_verifier")
		if err != nil {
			redirectError(span, w, r, webURL, apierrors.New(http.StatusBadRequest, apierrors.CodeOIDCVerifierNotFound))
			return
		}

		logger := m.GetLogger(r)

		result, err := openidCallback(
			r.Context(),
			logger,
			providerName,
			r.URL.Query().Get("code"),
			nonce.Value,
			verifier.Value,
		)
		if err != nil {
			redirectError(span, w, r, webURL, err)
			return
		}

		if result.MFARequired {
			SetMFACookie(w, r, result.MFAToken, cookieSecureForce)
			http.Redirect(w, r, fmt.Sprintf("%s/auth/complete?mfa=required", webURL), http.StatusFound)
			return
		}

		SetAuthCookies(w, r, result.AccessToken, result.RefreshToken, providerName, cookieSecureForce)

		http.Redirect(w, r, fmt.Sprintf("%s/auth/complete", webURL), http.StatusFound)
	}
}
