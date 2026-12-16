//go:build integration

package bucket_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests/integration/bootstrap"
	"github.com/stretchr/testify/require"
)

func TestBucketMember_Invariants(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			t.Run("sharing.allowed=false", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				userB := app.CreateUser(t, "userb@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: userB.Email, Group: models.GroupViewer},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 403, status)

				members := app.GetMembers(t, ownerAToken, bucketA.ID.String())
				for _, m := range members {
					require.NotEqual(t, userB.Email, m.Email, "userB should not be a member after rejected PUT")
				}
			})

			t.Run("sharing.allowed=true, no domains", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				userB := app.CreateUser(t, "userb@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: userB.Email, Group: models.GroupViewer},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 204, status)

				members := app.GetMembers(t, ownerAToken, bucketA.ID.String())
				found := false
				for _, m := range members {
					if m.Email == userB.Email {
						found = true
						break
					}
				}
				require.True(t, found, "userB should be a member after successful PUT")

				app.Eventually(t, func() bool {
					nots := app.ReadNotifications(t)
					for _, n := range nots {
						if n.To == userB.Email && n.TemplateName == "bucket_shared_with" {
							return true
						}
					}
					return false
				}, "should emit BucketSharedWith notification")
			})

			t.Run("sharing.allowed=true, domains restricted", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true, "allowed.example")
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				foo := app.CreateUser(t, "foo@allowed.example")
				bar := app.CreateUser(t, "bar@other.example")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: foo.Email, Group: models.GroupViewer},
						{Email: bar.Email, Group: models.GroupViewer},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 204, status)

				members := app.GetMembers(t, ownerAToken, bucketA.ID.String())
				var fooFound, barFound bool
				for _, m := range members {
					switch m.Email {
					case foo.Email:
						fooFound = true
					case bar.Email:
						barFound = true
					}
				}
				require.True(t, fooFound, "foo (allowed domain) should be a member")
				require.False(t, barFound, "bar (restricted domain) should not be a member")
			})

			t.Run("Unknown email + sharing.allowed=true", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: "nobody@example.com", Group: models.GroupViewer},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 204, status)

				app.Eventually(t, func() bool {
					nots := app.ReadNotifications(t)
					for _, n := range nots {
						if n.To == "nobody@example.com" && n.TemplateName == "user_invitation" {
							return true
						}
					}
					return false
				}, "should emit UserInvitation notification")
			})

			t.Run("Owner preservation when self is omitted from body", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				userB := app.CreateUser(t, "userb@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: userB.Email, Group: models.GroupOwner},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 204, status)

				members := app.GetMembers(t, ownerAToken, bucketA.ID.String())
				for _, m := range members {
					switch m.Email {
					case ownerA.Email:
						require.Equal(t, models.GroupOwner, m.Group, "ownerA should remain owner")
					case userB.Email:
						require.Equal(t, models.GroupOwner, m.Group, "userB should be owner")
					}
				}
			})

			t.Run("self-demotion silently ignored when other members exist", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				ownerB := app.CreateUser(t, "ownerb@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")
				app.AddMembers(t, ownerAToken, bucketA.ID.String(), []models.BucketMemberBody{
					{Email: ownerB.Email, Group: models.GroupOwner},
				})

				body := models.UpdateMembersBody{
					Members: []models.BucketMemberBody{
						{Email: ownerA.Email, Group: models.GroupViewer},
						{Email: ownerB.Email, Group: models.GroupOwner},
					},
				}
				status := app.DoStatus(t, http.MethodPut, fmt.Sprintf("/api/v1/buckets/%s/members", bucketA.ID), ownerAToken, body)
				require.Equal(t, 204, status)

				members := app.GetMembers(t, ownerAToken, bucketA.ID.String())
				for _, m := range members {
					switch m.Email {
					case ownerA.Email:
						require.Equal(t, models.GroupOwner, m.Group, "A should remain owner because they are filtered out of the update request")
					case ownerB.Email:
						require.Equal(t, models.GroupOwner, m.Group)
					}
				}
			})

			t.Run("shared email selects the oldest non-guest account", func(t *testing.T) {
				cfg := bootstrap.LoadScenario(t, scenario)
				cfg = bootstrap.WithLocalSharing(cfg, true)
				app := bootstrap.BootTestApp(t, cfg)
				ownerA := app.CreateUser(t, "ownera@example.com")
				ownerAToken := app.LoginAs(t, ownerA.Email)
				bucketA := app.CreateBucket(t, ownerAToken, "bucketA")

				now := time.Now().UTC()
				createUser := func(email, provider string, role models.Role, age time.Duration) models.User {
					user := models.User{
						Email:        email,
						ProviderType: models.OIDCProviderType,
						ProviderKey:  provider,
						Role:         role,
						CreatedAt:    now.Add(-age),
					}
					require.NoError(t, app.DB().Create(&user).Error)
					return user
				}
				createUser("mixed@example.com", "guest", models.RoleGuest, 3*time.Hour)
				createUser("mixed@example.com", "newer", models.RoleUser, time.Hour)
				expectedUser := createUser("mixed@example.com", "older", models.RoleUser, 2*time.Hour)
				createUser("guests@example.com", "newer", models.RoleGuest, time.Hour)
				expectedGuest := createUser("guests@example.com", "older", models.RoleGuest, 2*time.Hour)

				app.AddMembers(t, ownerAToken, bucketA.ID.String(), []models.BucketMemberBody{
					{Email: "mixed@example.com", Group: models.GroupViewer},
					{Email: "guests@example.com", Group: models.GroupViewer},
				})

				var ids []uuid.UUID
				for _, m := range app.GetMembers(t, ownerAToken, bucketA.ID.String()) {
					ids = append(ids, m.UserID)
				}
				require.ElementsMatch(t, []uuid.UUID{ownerA.ID, expectedUser.ID, expectedGuest.ID}, ids)
			})
		})
	}
}
