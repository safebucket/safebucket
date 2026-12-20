//go:build integration

package rbac_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests/integration/bootstrap"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedTeam writes the team straight to the database, because these tests only cover the access it gives.
func seedTeam(t *testing.T, app *bootstrap.TestApp, members ...uuid.UUID) uuid.UUID {
	t.Helper()
	team := models.Team{Name: uuid.NewString()}
	require.NoError(t, app.DB().Create(&team).Error)
	for _, member := range members {
		row := models.TeamMember{
			UserID: member,
			TeamID: team.ID,
			Source: models.TeamSourceManual,
			Role:   models.TeamRoleMember,
		}
		require.NoError(t, app.DB().Create(&row).Error)
	}
	return team.ID
}

func grantTeam(t *testing.T, app *bootstrap.TestApp, teamID, bucketID uuid.UUID, group models.Group) {
	t.Helper()
	require.NoError(t, app.DB().Create(&models.TeamBucket{TeamID: teamID, BucketID: bucketID, Group: group}).Error)
}

func TestRBAC_TeamReadPaths(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			app := bootstrap.BootTestApp(t, bootstrap.WithLocalSharing(bootstrap.LoadScenario(t, scenario), true))

			alice := app.CreateUser(t, "alice@example.com")
			bob := app.CreateUser(t, "bob@example.com")
			aliceToken := app.LoginAs(t, alice.Email)
			bobToken := app.LoginAs(t, bob.Email)
			adminToken := app.LoginAdmin(t)

			// Bob opens campaign through two teams only, and archive both directly and through a team.
			campaign := app.CreateBucket(t, aliceToken, "campaign")
			archive := app.CreateBucket(t, aliceToken, "archive")
			app.AddMembers(t, aliceToken, archive.ID.String(), []models.BucketMemberBody{
				{Email: bob.Email, Group: models.GroupViewer},
			})
			app.UploadTestFile(t, aliceToken, campaign.ID.String(), "brief.txt")
			app.UploadTestFile(t, aliceToken, archive.ID.String(), "old.txt")

			design := seedTeam(t, app, bob.ID)
			ops := seedTeam(t, app, bob.ID)
			grantTeam(t, app, design, campaign.ID, models.GroupViewer)
			grantTeam(t, app, ops, campaign.ID, models.GroupContributor)
			grantTeam(t, app, design, archive.ID, models.GroupViewer)

			bucketIDs := func(token string) []uuid.UUID {
				var page models.Page[models.Bucket]
				require.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, "/api/v1/buckets", token, nil, &page))
				ids := make([]uuid.UUID, 0, len(page.Data))
				for _, bucket := range page.Data {
					ids = append(ids, bucket.ID)
				}
				return ids
			}
			group := func(token string, bucketID uuid.UUID) models.Group {
				var bucket models.Bucket
				require.Equal(t, http.StatusOK,
					app.Do(t, http.MethodGet, fmt.Sprintf("/api/v1/buckets/%s", bucketID), token, nil, &bucket))
				return bucket.CurrentUserGroup
			}
			stats := func() models.UserStatsResponse {
				var response models.UserStatsResponse
				require.Equal(t, http.StatusOK,
					app.Do(t, http.MethodGet, fmt.Sprintf("/api/v1/users/%s/stats", bob.ID), bobToken, nil, &response))
				return response
			}

			t.Run("bucket list, role and stats", func(t *testing.T) {
				assert.ElementsMatch(t, []uuid.UUID{campaign.ID, archive.ID}, bucketIDs(bobToken))
				assert.Equal(t, models.GroupContributor, group(bobToken, campaign.ID))
				assert.Equal(t, models.GroupViewer, group(bobToken, archive.ID))
				assert.Equal(t, models.GroupOwner, group(aliceToken, campaign.ID))
				assert.Equal(t, models.UserStatsResponse{TotalFiles: 2, TotalBuckets: 2}, stats())
			})

			t.Run("admin bucket list counts teams apart from members", func(t *testing.T) {
				var page models.Page[models.AdminBucketListItem]
				require.Equal(t, http.StatusOK,
					app.Do(t, http.MethodGet, "/api/v1/admin/buckets", adminToken, nil, &page))
				counts := map[uuid.UUID][2]int64{}
				for _, item := range page.Data {
					counts[item.ID] = [2]int64{item.MemberCount, item.TeamCount}
				}
				assert.Equal(t, [2]int64{1, 2}, counts[campaign.ID])
				assert.Equal(t, [2]int64{2, 1}, counts[archive.ID])
			})

			t.Run("a deleted bucket stays in the feed", func(t *testing.T) {
				require.Equal(t, http.StatusNoContent,
					app.DoStatus(t, http.MethodDelete, fmt.Sprintf("/api/v1/buckets/%s", campaign.ID), aliceToken, nil))

				assert.Equal(t, []uuid.UUID{archive.ID}, bucketIDs(bobToken))
				assert.Equal(t, models.UserStatsResponse{TotalFiles: 1, TotalBuckets: 1}, stats())
				app.Eventually(t, func() bool {
					var page models.Page[map[string]any]
					if app.Do(t, http.MethodGet, "/api/v1/buckets/activity", bobToken, nil, &page) != http.StatusOK {
						return false
					}
					for _, entry := range page.Data {
						bucket, _ := entry["bucket"].(map[string]any)
						if entry["message"] == "BUCKET_DELETED" && bucket["id"] == campaign.ID.String() {
							return true
						}
					}
					return false
				}, "the team member should see BUCKET_DELETED for campaign")
			})

			t.Run("deleting the user removes their team memberships", func(t *testing.T) {
				require.Equal(t, http.StatusNoContent,
					app.DoStatus(t, http.MethodDelete, fmt.Sprintf("/api/v1/admin/users/%s", bob.ID), adminToken, nil))

				var rows int64
				require.NoError(t, app.DB().Model(&models.TeamMember{}).Where("user_id = ?", bob.ID).Count(&rows).Error)
				assert.Zero(t, rows)
			})
		})
	}
}
