package rbac

import (
	"testing"

	"github.com/safebucket/safebucket/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTeamRole(t *testing.T) {
	f := newTeamsFixture(t)
	team := models.Team{Name: "Design"}
	require.NoError(t, f.db.Create(&team).Error)

	role, err := GetTeamRole(f.db, f.user, team.ID)
	require.NoError(t, err)
	assert.Empty(t, role)

	idpRow := models.TeamMember{
		UserID: f.user,
		TeamID: team.ID,
		Source: models.TeamSourceIDP,
		Role:   models.TeamRoleMember,
	}
	require.NoError(t, f.db.Create(&idpRow).Error)
	role, err = GetTeamRole(f.db, f.user, team.ID)
	require.NoError(t, err)
	assert.Equal(t, models.TeamRoleMember, role)

	manualRow := models.TeamMember{
		UserID: f.user, TeamID: team.ID, Source: models.TeamSourceManual, Role: models.TeamRoleOwner,
	}
	require.NoError(t, f.db.Create(&manualRow).Error)
	role, err = GetTeamRole(f.db, f.user, team.ID)
	require.NoError(t, err)
	assert.Equal(t, models.TeamRoleOwner, role)

	assert.True(t, HasTeamRole(models.TeamRoleOwner, models.TeamRoleMember))
	assert.False(t, HasTeamRole(models.TeamRoleMember, models.TeamRoleOwner))
	assert.False(t, HasTeamRole("", models.TeamRoleMember))
}
