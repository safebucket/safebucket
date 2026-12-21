package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOpenIDBeginHandler(t *testing.T) {
	mockOpenIDBegin := new(tests.MockOpenIDBeginFunc)
	providerName := "google"
	redirectURL := "https://oauth.google.com/auth"

	mockOpenIDBegin.On(
		"OpenIDBegin",
		providerName,
		mock.AnythingOfType("string"),
		mock.AnythingOfType("string"),
		mock.AnythingOfType("string"),
	).Return(redirectURL, nil)

	req := httptest.NewRequest(http.MethodGet, "/auth/google", nil)
	recorder := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("provider", providerName)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	handler := OpenIDBeginHandler(mockOpenIDBegin.OpenIDBegin)
	handler(recorder, req)

	mockOpenIDBegin.AssertExpectations(t)
	assert.Equal(t, http.StatusFound, recorder.Code)
	assert.Equal(t, redirectURL, recorder.Header().Get("Location"))

	args := mockOpenIDBegin.Calls[0].Arguments
	state := args.Get(1)
	nonce := args.Get(2)
	verifier := args.Get(3)

	cookies := recorder.Result().Cookies()
	assert.Len(t, cookies, 3)
	assert.Equal(t, "state", cookies[0].Name)
	assert.Equal(t, state, cookies[0].Value)
	assert.Equal(t, "nonce", cookies[1].Name)
	assert.Equal(t, nonce, cookies[1].Value)
	assert.Equal(t, "code_verifier", cookies[2].Name)
	assert.Equal(t, verifier, cookies[2].Value)
	assert.NotEqual(t, state, verifier)
}

func TestOpenIDBeginHandler_ProviderNotFound(t *testing.T) {
	mockOpenIDBegin := new(tests.MockOpenIDBeginFunc)
	providerName := "github"

	mockOpenIDBegin.On(
		"OpenIDBegin",
		providerName,
		mock.AnythingOfType("string"),
		mock.AnythingOfType("string"),
		mock.AnythingOfType("string"),
	).Return("", apierrors.New(http.StatusNotFound, apierrors.CodeProviderNotFound))

	req := httptest.NewRequest(http.MethodGet, "/auth/github", nil)
	recorder := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("provider", providerName)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	handler := OpenIDBeginHandler(mockOpenIDBegin.OpenIDBegin)
	handler(recorder, req)

	mockOpenIDBegin.AssertExpectations(t)
	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "PROVIDER_NOT_FOUND")

	cookies := recorder.Result().Cookies()
	assert.Empty(t, cookies)
}

func TestOpenIDCallbackHandler(t *testing.T) {
	mockOpenIDCallback := new(tests.MockOpenIDCallbackFunc)
	providerName := "google"
	webURL := "https://safebucket.com"
	code := "test_code"
	state := "test_state"
	nonce := "test_nonce"
	verifier := "test_verifier"
	accessToken := "test_access_token"
	refreshToken := "test_refresh_token"

	mockOpenIDCallback.On(
		"OpenIDCallback",
		mock.Anything, // ctx context.Context
		mock.Anything, // logger *zap.Logger
		providerName,
		code,
		nonce,
		verifier,
	).Return(models.OIDCCallbackResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/auth/callback/%s?code=%s&state=%s", providerName, code, state),
		nil,
	)
	recorder := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("provider", providerName)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	req.AddCookie(&http.Cookie{Name: "state", Value: state})
	req.AddCookie(&http.Cookie{Name: "nonce", Value: nonce})
	req.AddCookie(&http.Cookie{Name: "code_verifier", Value: verifier})

	handler := OpenIDCallbackHandler(webURL, false, mockOpenIDCallback.OpenIDCallback)
	handler(recorder, req)

	mockOpenIDCallback.AssertExpectations(t)

	assert.Equal(t, http.StatusFound, recorder.Code)
	assert.Equal(t, fmt.Sprintf("%s/auth/complete", webURL), recorder.Header().Get("Location"))

	cookies := recorder.Result().Cookies()
	assert.Len(t, cookies, 4)

	expectedCookies := map[string]string{
		"safebucket_access_token":  accessToken,
		"safebucket_auth_provider": providerName,
		"safebucket_refresh_token": refreshToken,
	}

	for _, cookie := range cookies {
		if cookie.Name == "safebucket_mfa_token" {
			assert.Empty(t, cookie.Value, "MFA cookie should be cleared")
			assert.Less(t, cookie.MaxAge, 0, "MFA cookie should be expired")
			continue
		}
		expectedValue, exists := expectedCookies[cookie.Name]
		assert.True(t, exists, "Unexpected cookie: %s", cookie.Name)
		assert.Equal(t, expectedValue, cookie.Value)
		assert.Equal(t, "/", cookie.Path)
		assert.True(t, cookie.Expires.After(time.Now().Add(364*24*time.Hour)))
	}
}

func TestOpenIDCallbackHandler_Errors(t *testing.T) {
	mockOpenIDCallback := new(tests.MockOpenIDCallbackFunc)
	providerName := "google"
	webURL := "https://example.com"
	code := "test_code"
	state := "test_state"
	nonce := "test_nonce"
	verifier := "test_verifier"

	testCases := []struct {
		name               string
		setupRequest       func(*http.Request)
		expectedStatusCode int
		expectedError      string
	}{
		{
			name: "Missing state cookie",
			setupRequest: func(req *http.Request) {
				req.AddCookie(&http.Cookie{Name: "nonce", Value: nonce})
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "OIDC_STATE_NOT_FOUND",
		},
		{
			name: "State mismatch",
			setupRequest: func(req *http.Request) {
				req.AddCookie(&http.Cookie{Name: "state", Value: "wrong_state"})
				req.AddCookie(&http.Cookie{Name: "nonce", Value: nonce})
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "OIDC_STATE_MISMATCH",
		},
		{
			name: "Missing nonce cookie",
			setupRequest: func(req *http.Request) {
				req.AddCookie(&http.Cookie{Name: "state", Value: state})
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "OIDC_NONCE_NOT_FOUND",
		},
		{
			name: "Missing code verifier cookie",
			setupRequest: func(req *http.Request) {
				req.AddCookie(&http.Cookie{Name: "state", Value: state})
				req.AddCookie(&http.Cookie{Name: "nonce", Value: nonce})
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "OIDC_VERIFIER_NOT_FOUND",
		},
		{
			name: "OpenIDCallback error",
			setupRequest: func(req *http.Request) {
				req.AddCookie(&http.Cookie{Name: "state", Value: state})
				req.AddCookie(&http.Cookie{Name: "nonce", Value: nonce})
				req.AddCookie(&http.Cookie{Name: "code_verifier", Value: verifier})
				mockOpenIDCallback.On(
					"OpenIDCallback",
					mock.Anything, // ctx context.Context
					mock.Anything, // logger *zap.Logger
					providerName,
					code,
					nonce,
					verifier,
				).Return(models.OIDCCallbackResult{}, errors.New("OpenIDCallback error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedError:      "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				fmt.Sprintf("/auth/callback/%s?code=%s&state=%s", providerName, code, state),
				nil,
			)
			recorder := httptest.NewRecorder()

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("provider", providerName)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			tc.setupRequest(req)

			handler := OpenIDCallbackHandler(webURL, false, mockOpenIDCallback.OpenIDCallback)
			handler(recorder, req)

			assert.Equal(t, tc.expectedStatusCode, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedError)
		})
	}

	mockOpenIDCallback.AssertExpectations(t)
}
