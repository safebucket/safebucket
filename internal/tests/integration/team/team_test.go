//go:build integration

package team_test

import (
	"net/http"
	"testing"

	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests/integration/bootstrap"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type teamEnv struct {
	app   *bootstrap.TestApp
	admin string
}

func (e teamEnv) createTeam(t *testing.T, name string) models.TeamResponse {
	t.Helper()
	var team models.TeamResponse
	require.Equal(t, http.StatusCreated,
		e.app.Do(t, http.MethodPost, "/api/v1/teams", e.admin, models.TeamBody{Name: name}, &team))
	return team
}

func (e teamEnv) expectError(t *testing.T, status int, code, method, path, token string, body any) {
	t.Helper()
	got, codes := e.app.DoExpectError(t, method, path, token, body)
	require.Equal(t, status, got, "%s %s", method, path)
	require.Contains(t, codes, code)
}

func (e teamEnv) join(t *testing.T, teamID, userID uuid.UUID, source models.TeamSource, role models.TeamRole) {
	t.Helper()
	row := models.TeamMember{UserID: userID, TeamID: teamID, Source: source, Role: role}
	require.NoError(t, e.app.DB().Create(&row).Error)
}

func (e teamEnv) entries(t *testing.T, message string, teamID uuid.UUID) []map[string]any {
	t.Helper()
	var page models.Page[map[string]any]
	require.Equal(t, http.StatusOK,
		e.app.Do(t, http.MethodGet, "/api/v1/admin/activity?type=team", e.admin, nil, &page))
	var found []map[string]any
	for _, entry := range page.Data {
		if entry["message"] == message && entry["team_id"] == teamID.String() {
			found = append(found, entry)
		}
	}
	return found
}

func TestTeams_API(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			app := bootstrap.BootScenario(t, scenario)
			e := teamEnv{app: app, admin: app.LoginAdmin(t)}
			owner := app.CreateUser(t, "owner@example.com")
			member := app.CreateUser(t, "member@example.com")
			outsider := app.CreateUser(t, "outsider@example.com")
			guest := app.CreateUser(t, "guest@example.com")
			app.SetUserRole(t, guest.Email, models.RoleGuest)
			ownerToken, memberToken := app.LoginAs(t, owner.Email), app.LoginAs(t, member.Email)
			outsiderToken, guestToken := app.LoginAs(t, outsider.Email), app.LoginAs(t, guest.Email)

			design := e.createTeam(t, "Design")
			e.createTeam(t, "Ops")
			designPath := "/api/v1/teams/" + design.ID.String()
			e.join(t, design.ID, owner.ID, models.TeamSourceManual, models.TeamRoleOwner)
			e.join(t, design.ID, owner.ID, models.TeamSourceIDP, models.TeamRoleMember)
			e.join(t, design.ID, member.ID, models.TeamSourceIDP, models.TeamRoleMember)

			t.Run("create", func(t *testing.T) {
				assert.Empty(t, design.CurrentUserRole, "creating a team doesn't add its creator")
				e.expectError(t, http.StatusConflict, "TEAM_NAME_CONFLICT", http.MethodPost, "/api/v1/teams", e.admin,
					models.TeamBody{Name: "Design"})
				require.Equal(t, http.StatusBadRequest,
					app.DoStatus(t, http.MethodPost, "/api/v1/teams", e.admin, models.TeamBody{}))
				for _, token := range []string{ownerToken, guestToken} {
					require.Equal(t, http.StatusForbidden,
						app.DoStatus(t, http.MethodPost, "/api/v1/teams", token, models.TeamBody{Name: "Other"}))
				}
			})

			t.Run("list", func(t *testing.T) {
				list := func(token string) []models.TeamResponse {
					var page models.Page[models.TeamResponse]
					require.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, "/api/v1/teams", token, nil, &page))
					return page.Data
				}

				all := list(e.admin)
				require.Len(t, all, 2, "platform admins see every team")
				assert.Equal(t, "Design", all[0].Name)
				assert.Empty(t, all[0].CurrentUserRole)
				assert.EqualValues(t, 2, *all[0].MemberCount, "people, not rows")
				assert.EqualValues(t, 0, *all[0].BucketCount)

				for token, role := range map[string]models.TeamRole{
					ownerToken:  models.TeamRoleOwner,
					memberToken: models.TeamRoleMember,
				} {
					own := list(token)
					require.Len(t, own, 1, "everyone else sees only their own teams")
					assert.Equal(t, design.ID, own[0].ID)
					assert.Equal(t, role, own[0].CurrentUserRole)
				}
				assert.Empty(t, list(outsiderToken))
				assert.Empty(t, list(guestToken))
			})

			t.Run("get", func(t *testing.T) {
				for token, role := range map[string]models.TeamRole{
					ownerToken:  models.TeamRoleOwner,
					memberToken: models.TeamRoleMember,
					e.admin:     "",
				} {
					var team models.TeamResponse
					require.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, designPath, token, nil, &team))
					assert.Equal(t, role, team.CurrentUserRole)
				}

				require.Equal(t, http.StatusForbidden, app.DoStatus(t, http.MethodGet, designPath, outsiderToken, nil))
				require.Equal(t, http.StatusForbidden,
					app.DoStatus(t, http.MethodGet, "/api/v1/teams/"+uuid.NewString(), outsiderToken, nil),
					"someone outside a team gets 403 even if it doesn't exist")
				e.expectError(t, http.StatusNotFound, "TEAM_NOT_FOUND", http.MethodGet,
					"/api/v1/teams/"+uuid.NewString(), e.admin, nil)
				e.expectError(t, http.StatusBadRequest, "INVALID_UUID", http.MethodGet, "/api/v1/teams/not-a-uuid",
					outsiderToken, nil)
			})

			t.Run("update", func(t *testing.T) {
				description := "Product design"
				rename := models.TeamBody{Name: "Design team", Description: &description}
				require.Equal(
					t,
					http.StatusForbidden,
					app.DoStatus(t, http.MethodPatch, designPath, ownerToken, rename),
					"only platform admins edit teams",
				)
				require.Equal(t, http.StatusNoContent,
					app.DoStatus(t, http.MethodPatch, designPath, e.admin, models.TeamBody{Name: "Design"}))
				require.Equal(t, http.StatusNoContent, app.DoStatus(t, http.MethodPatch, designPath, e.admin, rename))

				var team models.TeamResponse
				require.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, designPath, e.admin, nil, &team))
				assert.Equal(t, "Design team", team.Name)
				assert.Equal(t, description, team.Description)

				e.expectError(t, http.StatusConflict, "TEAM_NAME_CONFLICT", http.MethodPatch, designPath, e.admin,
					models.TeamBody{Name: "Ops"})
				e.expectError(t, http.StatusNotFound, "TEAM_NOT_FOUND", http.MethodPatch,
					"/api/v1/teams/"+uuid.NewString(), e.admin, models.TeamBody{Name: "Other"})
			})

			t.Run("activity", func(t *testing.T) {
				app.Eventually(t, func() bool {
					return len(e.entries(t, "TEAM_UPDATED", design.ID)) > 0
				}, "TEAM_UPDATED should reach the admin feed")

				created := e.entries(t, "TEAM_CREATED", design.ID)
				require.Len(t, created, 1)
				assert.Equal(t, "Design", created[0]["team_name"])

				updated := e.entries(t, "TEAM_UPDATED", design.ID)
				require.Len(t, updated, 1, "the PATCH that changed nothing isn't logged")
				assert.Equal(t, "Design team", updated[0]["team_name"])
				assert.Equal(t, map[string]any{
					"name":        map[string]any{"from": "Design", "to": "Design team"},
					"description": map[string]any{"from": "", "to": "Product design"},
				}, updated[0]["changes"])
			})
		})
	}
}
