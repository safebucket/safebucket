package rbac

import (
	"testing"

	"github.com/safebucket/safebucket/internal/database"
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTeamsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:?_fk=on"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	database.RunMigrations(sqlDB, database.DialectSQLite)
	database.RegisterCallbacks(db)
	return db
}

type teamsFixture struct {
	db     *gorm.DB
	user   uuid.UUID
	bucket uuid.UUID
}

func newTeamsFixture(t *testing.T) teamsFixture {
	t.Helper()
	db := setupTeamsDB(t)
	user := models.User{Email: "alice@corp.example", ProviderType: models.LocalProviderType, ProviderKey: "local"}
	require.NoError(t, db.Create(&user).Error)
	bucket := models.Bucket{Name: "Q4 Campaign", CreatedBy: user.ID}
	require.NoError(t, db.Create(&bucket).Error)
	return teamsFixture{db: db, user: user.ID, bucket: bucket.ID}
}

func (f teamsFixture) direct(t *testing.T, group models.Group) {
	t.Helper()
	require.NoError(t, CreateMembership(f.db, f.user, f.bucket, group))
}

func (f teamsFixture) team(t *testing.T, bucketID uuid.UUID, group models.Group, sources ...models.TeamSource) {
	t.Helper()
	team := models.Team{Name: uuid.NewString()}
	require.NoError(t, f.db.Create(&team).Error)
	if group != "" {
		require.NoError(t, f.db.Create(&models.TeamBucket{TeamID: team.ID, BucketID: bucketID, Group: group}).Error)
	}
	for _, source := range sources {
		member := models.TeamMember{UserID: f.user, TeamID: team.ID, Source: source, Role: models.TeamRoleMember}
		require.NoError(t, f.db.Create(&member).Error)
	}
}

func TestGetEffectiveGroup(t *testing.T) {
	manual := models.TeamSourceManual
	idp := models.TeamSourceIDP

	cases := []struct {
		name     string
		setup    func(t *testing.T, f teamsFixture)
		expected models.Group
	}{
		{"no access", func(*testing.T, teamsFixture) {}, ""},
		{"direct viewer", func(t *testing.T, f teamsFixture) { f.direct(t, models.GroupViewer) }, models.GroupViewer},
		{"team owner only", func(t *testing.T, f teamsFixture) { f.team(t, f.bucket, models.GroupOwner, manual) },
			models.GroupOwner},
		{"direct owner and contributor team", func(t *testing.T, f teamsFixture) {
			f.direct(t, models.GroupOwner)
			f.team(t, f.bucket, models.GroupContributor, manual)
		}, models.GroupOwner},
		{"direct viewer and owner team", func(t *testing.T, f teamsFixture) {
			f.direct(t, models.GroupViewer)
			f.team(t, f.bucket, models.GroupOwner, idp)
		}, models.GroupOwner},
		{"owner team and contributor team", func(t *testing.T, f teamsFixture) {
			f.team(t, f.bucket, models.GroupContributor, manual)
			f.team(t, f.bucket, models.GroupOwner, idp)
		}, models.GroupOwner},
		{"viewer team and contributor team", func(t *testing.T, f teamsFixture) {
			f.team(t, f.bucket, models.GroupViewer, manual)
			f.team(t, f.bucket, models.GroupContributor, manual)
		}, models.GroupContributor},
		{"direct contributor and viewer team", func(t *testing.T, f teamsFixture) {
			f.direct(t, models.GroupContributor)
			f.team(t, f.bucket, models.GroupViewer, manual)
		}, models.GroupContributor},
		{"in the team both ways", func(t *testing.T, f teamsFixture) {
			f.team(t, f.bucket, models.GroupContributor, manual, idp)
		}, models.GroupContributor},
		{"team on another bucket", func(t *testing.T, f teamsFixture) {
			other := models.Bucket{Name: "Other", CreatedBy: f.user}
			require.NoError(t, f.db.Create(&other).Error)
			f.team(t, other.ID, models.GroupOwner, manual)
		}, ""},
		{"team without bucket access", func(t *testing.T, f teamsFixture) { f.team(t, f.bucket, "", manual) }, ""},
		{"removed direct membership", func(t *testing.T, f teamsFixture) {
			f.direct(t, models.GroupOwner)
			require.NoError(t, DeleteMembership(f.db, f.user, f.bucket))
		}, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newTeamsFixture(t)
			c.setup(t, f)

			group, err := GetEffectiveGroup(f.db, f.user, f.bucket)
			require.NoError(t, err)
			assert.Equal(t, c.expected, group)

			hasAccess, err := HasBucketAccess(f.db, f.user, f.bucket, models.GroupViewer)
			require.NoError(t, err)
			assert.Equal(t, c.expected != "", hasAccess)
		})
	}
}

func TestHasGroupWithEmptyGroup(t *testing.T) {
	assert.True(t, HasGroup("", ""), "both empty values rank 0, which is why HasBucketAccess checks for it first")
}

func TestGetAccessibleBucketIDs(t *testing.T) {
	f := newTeamsFixture(t)
	f.direct(t, models.GroupViewer)
	f.team(t, f.bucket, models.GroupOwner, models.TeamSourceManual)
	other := models.Bucket{Name: "Other", CreatedBy: f.user}
	require.NoError(t, f.db.Create(&other).Error)
	f.team(t, other.ID, models.GroupViewer, models.TeamSourceIDP)
	require.NoError(t, f.db.Delete(&other).Error)

	ids, err := GetAccessibleBucketIDs(f.db, f.user)
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{f.bucket, other.ID}, ids, "each bucket once, deleted ones included")
}
