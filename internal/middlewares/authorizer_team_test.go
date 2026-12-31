package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/safebucket/safebucket/internal/database"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAuthorizeTeam(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:?_fk=on"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	database.RunMigrations(sqlDB, database.DialectSQLite)
	database.RegisterCallbacks(db)

	team := models.Team{Name: "Design"}
	require.NoError(t, db.Create(&team).Error)
	newUser := func(email string, rows ...models.TeamMember) uuid.UUID {
		user := models.User{Email: email, ProviderType: models.LocalProviderType, ProviderKey: "local"}
		require.NoError(t, db.Create(&user).Error)
		for _, row := range rows {
			row.UserID, row.TeamID = user.ID, team.ID
			require.NoError(t, db.Create(&row).Error)
		}
		return user.ID
	}
	owner := newUser("owner@corp.example",
		models.TeamMember{Source: models.TeamSourceManual, Role: models.TeamRoleOwner})
	member := newUser("member@corp.example",
		models.TeamMember{Source: models.TeamSourceManual, Role: models.TeamRoleMember})
	synced := newUser("synced@corp.example",
		models.TeamMember{Source: models.TeamSourceIDP, ProviderKey: "entra", Role: models.TeamRoleMember})
	outsider := newUser("outsider@corp.example")

	teamID := team.ID.String()
	cases := []struct {
		name     string
		userID   uuid.UUID
		role     models.Role
		required models.TeamRole
		teamID   string
		status   int
		errors   []string
	}{
		{"platform admin outside the team", uuid.New(), models.RoleAdmin, models.TeamRoleOwner, teamID, 200, nil},
		{"team owner on an owner route", owner, models.RoleUser, models.TeamRoleOwner, teamID, 200, nil},
		{"team owner on a member route", owner, models.RoleUser, models.TeamRoleMember, teamID, 200, nil},
		{"member on a member route", member, models.RoleUser, models.TeamRoleMember, teamID, 200, nil},
		{"member on an owner route", member, models.RoleUser, models.TeamRoleOwner, teamID, 403, []string{"FORBIDDEN"}},
		{"only an idp row on a member route", synced, models.RoleUser, models.TeamRoleMember, teamID, 200, nil},
		{"only an idp row on an owner route", synced, models.RoleUser, models.TeamRoleOwner, teamID, 403,
			[]string{"FORBIDDEN"}},
		{"outsider", outsider, models.RoleUser, models.TeamRoleMember, teamID, 403, []string{"FORBIDDEN"}},
		{"outsider on a team that doesn't exist", outsider, models.RoleUser, models.TeamRoleMember,
			uuid.NewString(), 403, []string{"FORBIDDEN"}},
		{"malformed team id, answered once", outsider, models.RoleUser, models.TeamRoleMember, "not-a-uuid", 400,
			[]string{"INVALID_UUID"}},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/teams/"+tt.teamID, nil)
			claims := models.UserClaims{UserID: tt.userID, Role: tt.role}
			ctx := context.WithValue(req.Context(), models.UserClaimKey{}, claims)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id0", tt.teamID)
			req = req.WithContext(context.WithValue(ctx, chi.RouteCtxKey, rctx))
			recorder := httptest.NewRecorder()

			AuthorizeTeam(db, tt.required, 0)(http.HandlerFunc(mockAuthNextHandler)).ServeHTTP(recorder, req)

			assert.Equal(t, tt.status, recorder.Code)
			if tt.status != http.StatusOK {
				tests.AssertJSONResponse(t, recorder, tt.status, models.Error{Status: tt.status, Error: tt.errors})
			}
		})
	}
}
