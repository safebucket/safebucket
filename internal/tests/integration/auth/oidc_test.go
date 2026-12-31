//go:build integration

package auth_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests/integration/bootstrap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	oidcUserEmail = "alice@example.com"
	oidcUserName  = "alice"
)

func TestOIDC(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			app := bootstrap.BootScenarioWithOIDC(t, scenario, bootstrap.OIDCSetup{
				ProviderKey: oidcProviderKey,
				Users: []bootstrap.DexUser{
					{Email: oidcUserEmail, Password: bootstrap.TestPassword, Username: oidcUserName},
				},
			})

			resp, jar := runOIDCAuthCodeFlow(t, app, oidcUserEmail, bootstrap.TestPassword)
			defer resp.Body.Close()

			require.Equal(t, http.StatusFound, resp.StatusCode, "callback should 302 to webURL on success")

			loc, err := resp.Location()
			require.NoError(t, err)
			assert.Equal(t, app.Config.App.WebURL+"/auth/complete", loc.String())

			u, _ := url.Parse(app.BaseURL)
			access := cookieFromJar(jar, u, cookieAccessToken)
			require.NotNil(t, access, "access token cookie must be set on success")
			require.NotEmpty(t, access.Value)
			refresh := cookieFromJar(jar, u, cookieRefreshToken)
			require.NotNil(t, refresh, "refresh token cookie must be set on success")

			var user models.User
			require.NoError(t,
				app.DB().Where("email = ?", oidcUserEmail).First(&user).Error,
				"user must be persisted in DB",
			)
			assert.Equal(t, oidcUserEmail, user.Email)
			assert.Equal(t, models.RoleUser, user.Role)

			var identity models.UserIdentity
			require.NoError(t, app.DB().Where("user_id = ?", user.ID).First(&identity).Error)
			assert.Equal(t, oidcProviderKey, identity.ProviderKey)
			assert.Equal(t, models.OIDCProviderType, identity.ProviderType)
			assert.NotEmpty(t, identity.Subject)
			assert.NotEmpty(t, identity.Issuer)
		})
	}
}

func TestOIDCRejectsEmailOfAnotherAccount(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			app := bootstrap.BootScenarioWithOIDC(t, scenario, bootstrap.OIDCSetup{
				ProviderKey: oidcProviderKey,
				Users: []bootstrap.DexUser{
					{Email: oidcUserEmail, Password: bootstrap.TestPassword, Username: oidcUserName},
				},
			})
			local := models.User{Email: oidcUserEmail, Role: models.RoleUser, HashedPassword: "hash"}
			require.NoError(t, app.DB().Create(&local).Error)

			resp, _ := runOIDCAuthCodeFlow(t, app, oidcUserEmail, bootstrap.TestPassword)
			defer resp.Body.Close()

			require.Equal(t, http.StatusFound, resp.StatusCode)
			loc, err := resp.Location()
			require.NoError(t, err)
			assert.Equal(t, app.Config.App.WebURL+"/auth/login?error=ACCOUNT_EXISTS_OTHER_PROVIDER", loc.String())

			var count int64
			require.NoError(t, app.DB().Model(&models.UserIdentity{}).Count(&count).Error)
			assert.Zero(t, count)
		})
	}
}

func TestOIDCClaimsMigratedIdentity(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			app := bootstrap.BootScenarioWithOIDC(t, scenario, bootstrap.OIDCSetup{
				ProviderKey: oidcProviderKey,
				Users: []bootstrap.DexUser{
					{Email: oidcUserEmail, Password: bootstrap.TestPassword, Username: oidcUserName},
				},
			})
			existing := models.User{Email: oidcUserEmail, Role: models.RoleUser}
			require.NoError(t, app.DB().Create(&existing).Error)
			legacy := models.UserIdentity{
				UserID:       existing.ID,
				ProviderKey:  oidcProviderKey,
				ProviderType: models.OIDCProviderType,
			}
			require.NoError(t, app.DB().Create(&legacy).Error)

			resp, _ := runOIDCAuthCodeFlow(t, app, oidcUserEmail, bootstrap.TestPassword)
			defer resp.Body.Close()
			require.Equal(t, http.StatusFound, resp.StatusCode)

			var users int64
			require.NoError(t, app.DB().Model(&models.User{}).Where("email = ?", oidcUserEmail).Count(&users).Error)
			assert.Equal(t, int64(1), users)
			var identity models.UserIdentity
			require.NoError(t, app.DB().First(&identity, "id = ?", legacy.ID).Error)
			assert.Equal(t, existing.ID, identity.UserID)
			assert.NotEmpty(t, identity.Subject, "the subject is stored at first login")
		})
	}
}
