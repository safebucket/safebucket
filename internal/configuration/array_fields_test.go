package configuration

import (
	"testing"

	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseArrayFieldsProviderLists(t *testing.T) {
	t.Run("comma separated strings are split and trimmed", func(t *testing.T) {
		k := koanf.New(".")
		require.NoError(t, k.Set("auth.providers.myoidc.oidc.scopes", "openid, profile,email"))
		require.NoError(t, k.Set("auth.providers.myoidc.oidc.admin_groups", "admins,ops"))
		require.NoError(t, k.Set("auth.providers.myoidc.domains", "company.com,partner.org"))
		require.NoError(t, k.Set("auth.providers.myoidc.sharing.domains", "company.com"))

		parseArrayFields(k)

		assert.Equal(t, []string{"openid", "profile", "email"}, k.Strings("auth.providers.myoidc.oidc.scopes"))
		assert.Equal(t, []string{"admins", "ops"}, k.Strings("auth.providers.myoidc.oidc.admin_groups"))
		assert.Equal(t, []string{"company.com", "partner.org"}, k.Strings("auth.providers.myoidc.domains"))
		assert.Equal(t, []string{"company.com"}, k.Strings("auth.providers.myoidc.sharing.domains"))
	})

	t.Run("admin groups are only split on commas", func(t *testing.T) {
		tests := map[string][]string{
			"Safebucket Admins":      {"Safebucket Admins"},
			"Safebucket Admins, Ops": {"Safebucket Admins", "Ops"},
		}
		for value, expected := range tests {
			k := koanf.New(".")
			require.NoError(t, k.Set("auth.providers.myoidc.oidc.admin_groups", value))

			parseArrayFields(k)

			assert.Equal(t, expected, k.Strings("auth.providers.myoidc.oidc.admin_groups"))
		}
	})

	t.Run("lists are kept as is", func(t *testing.T) {
		k := koanf.New(".")
		groups := []string{"Safebucket Admins", "cn=admins,ou=groups,dc=example,dc=org"}
		require.NoError(t, k.Set("auth.providers.myoidc.oidc.admin_groups", groups))

		parseArrayFields(k)

		assert.Equal(t, groups, k.Strings("auth.providers.myoidc.oidc.admin_groups"))
	})
}

func TestLoadAppListsFromEnv(t *testing.T) {
	t.Setenv("APP__ALLOWED_ORIGINS", "http://a:1, http://b:2")
	t.Setenv("CACHE__REDIS__HOSTS", "redis-1:6379 redis-2:6379")

	cfg, err := Load(LoadOptions{ConfigBytes: []byte("app: {}\n")})
	require.NoError(t, err)

	assert.Equal(t, []string{"http://a:1", "http://b:2"}, cfg.App.AllowedOrigins)
	assert.Equal(t, []string{"redis-1:6379", "redis-2:6379"}, cfg.Cache.Redis.Hosts)
}

func TestLoadProviderListsFromEnv(t *testing.T) {
	t.Setenv("AUTH__PROVIDERS__KEYS", "myoidc")
	t.Setenv("AUTH__PROVIDERS__MYOIDC__TYPE", "oidc")
	t.Setenv("AUTH__PROVIDERS__MYOIDC__DOMAINS", "company.com,partner.org")
	t.Setenv("AUTH__PROVIDERS__MYOIDC__OIDC__SCOPES", "openid,profile,email,groups")
	t.Setenv("AUTH__PROVIDERS__MYOIDC__OIDC__ADMIN_GROUPS", "admins,ops")
	t.Setenv("AUTH__PROVIDERS__MYOIDC__SHARING__DOMAINS", "company.com,partner.org")

	cfg, err := Load(LoadOptions{ConfigBytes: []byte("app: {}\n")})
	require.NoError(t, err)

	provider := cfg.Auth.Providers["myoidc"]
	assert.Equal(t, []string{"company.com", "partner.org"}, provider.Domains)
	assert.Equal(t, []string{"openid", "profile", "email", "groups"}, provider.OIDC.Scopes)
	assert.Equal(t, []string{"admins", "ops"}, provider.OIDC.AdminGroups)
	assert.Equal(t, []string{"company.com", "partner.org"}, provider.SharingConfiguration.Domains)
}

func TestLoadProviderListsFromYAML(t *testing.T) {
	yaml := `
auth:
  providers:
    myoidc:
      type: oidc
      oidc:
        admin_groups: ["Safebucket Admins", "cn=admins,ou=groups,dc=example,dc=org"]
`
	cfg, err := Load(LoadOptions{ConfigBytes: []byte(yaml)})
	require.NoError(t, err)

	assert.Equal(t,
		[]string{"Safebucket Admins", "cn=admins,ou=groups,dc=example,dc=org"},
		cfg.Auth.Providers["myoidc"].OIDC.AdminGroups)
}
