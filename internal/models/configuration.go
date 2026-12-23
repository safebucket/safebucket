package models

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"
)

type Configuration struct {
	App       AppConfiguration       `mapstructure:"app"       validate:"required"`
	Database  DatabaseConfiguration  `mapstructure:"database"  validate:"required"`
	Auth      AuthConfiguration      `mapstructure:"auth"      validate:"required"`
	Cache     CacheConfiguration     `mapstructure:"cache"     validate:"required"`
	Storage   StorageConfiguration   `mapstructure:"storage"   validate:"required"`
	Events    EventsConfiguration    `mapstructure:"events"    validate:"required"`
	Notifier  NotifierConfiguration  `mapstructure:"notifier"  validate:"required"`
	Activity  ActivityConfiguration  `mapstructure:"activity"  validate:"required"`
	Profiling ProfilingConfiguration `mapstructure:"profiling"`
	Tracing   TracingConfiguration   `mapstructure:"tracing"`
}

type AppConfiguration struct {
	Profile                          string                 `mapstructure:"profile"                             validate:"oneof=default api worker"`
	AdminEmail                       string                 `mapstructure:"admin_email"                         validate:"required,email"`
	AdminPassword                    string                 `mapstructure:"admin_password"                      validate:"required"`
	APIURL                           string                 `mapstructure:"api_url"                             validate:"required"`
	AllowedOrigins                   []string               `mapstructure:"allowed_origins"                     validate:"required"`
	TokenSecret                      string                 `mapstructure:"token_secret"                        validate:"required"`
	MFAEncryptionKey                 string                 `mapstructure:"mfa_encryption_key"                  validate:"len=32"`
	AccessTokenExpiry                int                    `mapstructure:"access_token_expiry"                 validate:"gte=1,lte=1440"`
	RefreshTokenExpiry               int                    `mapstructure:"refresh_token_expiry"                validate:"gte=1,lte=720"`
	MFATokenExpiry                   int                    `mapstructure:"mfa_token_expiry"                    validate:"gte=1,lte=30"`
	LogLevel                         string                 `mapstructure:"log_level"                           validate:"oneof=debug info warn error fatal panic"`
	Port                             int                    `mapstructure:"port"                                validate:"gte=80,lte=65535"`
	StaticFiles                      StaticConfiguration    `mapstructure:"static_files"`
	TrustedProxies                   []string               `mapstructure:"trusted_proxies"                     validate:"omitempty,dive,cidr"`
	WebURL                           string                 `mapstructure:"web_url"                             validate:"required"`
	TrashRetentionDays               int                    `mapstructure:"trash_retention_days"                validate:"gte=1,lte=365"`
	MaxFileVersions                  int                    `mapstructure:"max_file_versions"                   validate:"gte=1,lte=100"`
	MaxUploadSize                    int64                  `mapstructure:"max_upload_size"                     validate:"gte=1"`
	AuthenticatedRequestsPerMinute   int                    `mapstructure:"authenticated_requests_per_minute"   validate:"gte=1"`
	UnauthenticatedRequestsPerMinute int                    `mapstructure:"unauthenticated_requests_per_minute" validate:"gte=1"`
	TLSCertFile                      string                 `mapstructure:"tls_cert_file"                       validate:"required_with=TLSKeyFile"`
	TLSKeyFile                       string                 `mapstructure:"tls_key_file"                        validate:"required_with=TLSCertFile"`
	CookieSecureForce                bool                   `mapstructure:"cookie_secure_force"`
	AllowRedirectDownload            bool                   `mapstructure:"allow_redirect_download"`
	AllowCustomShareIDs              bool                   `mapstructure:"allow_custom_share_ids"`
	AllowUserSearch                  bool                   `mapstructure:"allow_user_search"`
	RequestTimeoutSeconds            int                    `mapstructure:"request_timeout_seconds"             validate:"gte=1,lte=120"`
	Profiling                        ProfilingConfiguration `mapstructure:"profiling"`
}

type ProfilingConfiguration struct {
	Enabled   bool                    `mapstructure:"enabled"`
	Type      string                  `mapstructure:"type"      validate:"required_if=Enabled true,omitempty,oneof=pyroscope"`
	Pyroscope *PyroscopeConfiguration `mapstructure:"pyroscope" validate:"required_if=Type pyroscope"`
}

type PyroscopeConfiguration struct {
	ServerAddress   string            `mapstructure:"server_address"   validate:"required,http_url"`
	ApplicationName string            `mapstructure:"application_name" validate:"required"`
	UploadRate      int               `mapstructure:"upload_rate"      validate:"gte=1"`
	Tags            map[string]string `mapstructure:"tags"`
}

type TracingConfiguration struct {
	Enabled bool                `mapstructure:"enabled"`
	Type    string              `mapstructure:"type"    validate:"required_if=Enabled true,omitempty,oneof=tempo"`
	Tempo   *TempoConfiguration `mapstructure:"tempo"   validate:"required_if=Type tempo"`
}

type TempoConfiguration struct {
	Endpoint     string            `mapstructure:"endpoint"      validate:"required,http_url"`
	ServiceName  string            `mapstructure:"service_name"  validate:"required"`
	SamplingRate float64           `mapstructure:"sampling_rate" validate:"gte=0,lte=1"`
	Tags         map[string]string `mapstructure:"tags"`
}

type DatabaseConfiguration struct {
	Type     string                  `mapstructure:"type"     validate:"required,oneof=postgres sqlite"`
	Postgres *PostgresDatabaseConfig `mapstructure:"postgres" validate:"required_if=Type postgres"`
	SQLite   *SQLiteDatabaseConfig   `mapstructure:"sqlite"   validate:"required_if=Type sqlite"`
}

type PostgresDatabaseConfig struct {
	Host     string `mapstructure:"host"     validate:"required"`
	Port     int32  `mapstructure:"port"     validate:"gte=1,lte=65535"`
	User     string `mapstructure:"user"     validate:"required"`
	Password string `mapstructure:"password" validate:"required"`
	Name     string `mapstructure:"name"     validate:"required"`
	SSLMode  string `mapstructure:"sslmode"`
}

type SQLiteDatabaseConfig struct {
	Path string `mapstructure:"path" validate:"required"`
}

type AuthConfiguration struct {
	Providers map[string]ProviderConfiguration `mapstructure:"providers" validate:"omitempty,dive"`
}

type ProviderConfiguration struct {
	Name                 string               `mapstructure:"name"         validate:"required_if=Type oidc"`
	Type                 ProviderType         `mapstructure:"type"         validate:"required,oneof=local oidc ldap"`
	OIDC                 OIDCConfiguration    `mapstructure:"oidc"         validate:"required_if=Type oidc"`
	LDAP                 *LDAPConfiguration   `mapstructure:"ldap"         validate:"required_if=Type ldap"`
	Domains              []string             `mapstructure:"domains"`
	MFARequired          bool                 `mapstructure:"mfa_required"`
	SharingConfiguration SharingConfiguration `mapstructure:"sharing"`
}

type LDAPConfiguration struct {
	URL              string           `mapstructure:"url"                validate:"required"`
	BindDN           string           `mapstructure:"bind_dn"            validate:"required"`
	BindPassword     string           `mapstructure:"bind_password"      validate:"required"`
	BaseDN           string           `mapstructure:"base_dn"            validate:"required"`
	UserFilter       string           `mapstructure:"user_filter"        validate:"required"`
	AttributeMap     LDAPAttributeMap `mapstructure:"attribute_map"`
	StartTLS         bool             `mapstructure:"start_tls"`
	TLSInsecureSkip  bool             `mapstructure:"tls_insecure_skip"`
	ConnectTimeoutMS int              `mapstructure:"connect_timeout_ms"`
}

type LDAPAttributeMap struct {
	Email string `mapstructure:"email"`
}

const DefaultOIDCGroupsClaim = "groups"

var DefaultOIDCScopes = []string{"openid", "profile", "email"}

type OIDCConfiguration struct {
	ClientID             string   `mapstructure:"client_id"              validate:"required_if=Type oidc"`
	ClientSecret         string   `mapstructure:"client_secret"          validate:"required_if=Type oidc"`
	Issuer               string   `mapstructure:"issuer"                 validate:"required_if=Type oidc"`
	Scopes               []string `mapstructure:"scopes"                 validate:"omitempty,dive,required"`
	GroupsClaim          string   `mapstructure:"groups_claim"`
	AdminGroups          []string `mapstructure:"admin_groups"           validate:"omitempty,min=1,dive,required"`
	RequireEmailVerified bool     `mapstructure:"require_email_verified"`
}

type SharingConfiguration struct {
	Allowed bool     `mapstructure:"allowed"`
	Domains []string `mapstructure:"domains" validate:"dive"`
}

type CacheConfiguration struct {
	Type   string                    `mapstructure:"type"   validate:"required,oneof=redis valkey memory"`
	Redis  *RedisCacheConfiguration  `mapstructure:"redis"  validate:"required_if=Type redis"`
	Valkey *ValkeyCacheConfiguration `mapstructure:"valkey" validate:"required_if=Type valkey"`
}

type RedisCacheConfiguration struct {
	Hosts         []string `mapstructure:"hosts"`
	Username      string   `mapstructure:"username"`
	Password      string   `mapstructure:"password"`
	TLSEnabled    bool     `mapstructure:"tls_enabled"`
	TLSServerName string   `mapstructure:"tls_server_name"`
}

type ValkeyCacheConfiguration struct {
	Hosts         []string `mapstructure:"hosts"`
	Username      string   `mapstructure:"username"`
	Password      string   `mapstructure:"password"`
	TLSEnabled    bool     `mapstructure:"tls_enabled"`
	TLSServerName string   `mapstructure:"tls_server_name"`
}

type StorageConfiguration struct {
	Type         string                      `mapstructure:"type"   validate:"required,oneof=minio gcp aws rustfs s3 azure"`
	Minio        *MinioStorageConfiguration  `mapstructure:"minio"  validate:"required_if=Type minio"`
	CloudStorage *CloudStorage               `mapstructure:"gcp"    validate:"required_if=Type gcp"`
	AWS          *AWSConfiguration           `mapstructure:"aws"    validate:"required_if=Type aws"`
	RustFS       *RustFSStorageConfiguration `mapstructure:"rustfs" validate:"required_if=Type rustfs"`
	S3           *S3Configuration            `mapstructure:"s3"     validate:"required_if=Type s3"`
	Azure        *AzureConfiguration         `mapstructure:"azure"  validate:"required_if=Type azure"`
}

type MinioStorageConfiguration struct {
	BucketName       string `mapstructure:"bucket_name"       validate:"required"`
	Endpoint         string `mapstructure:"endpoint"          validate:"required"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
	ClientID         string `mapstructure:"client_id"         validate:"required"`
	ClientSecret     string `mapstructure:"client_secret"     validate:"required"`
	Region           string `mapstructure:"region"`
}

type CloudStorage struct {
	BucketName       string `mapstructure:"bucket_name"       validate:"required"`
	ProjectID        string `mapstructure:"project_id"        validate:"required"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
}

type AWSConfiguration struct {
	BucketName       string `mapstructure:"bucket_name"       validate:"required"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
}

type S3Configuration struct {
	BucketName       string `mapstructure:"bucket_name"       validate:"required"`
	Endpoint         string `mapstructure:"endpoint"          validate:"required"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
	AccessKey        string `mapstructure:"access_key"        validate:"required"`
	SecretKey        string `mapstructure:"secret_key"        validate:"required"`
	Region           string `mapstructure:"region"`
	// ForcePathStyle uses path-style URLs (endpoint/bucket/key); most S3-compatible providers require this.
	ForcePathStyle bool `mapstructure:"force_path_style"`
	UseTLS         bool `mapstructure:"use_tls"`
}

type RustFSStorageConfiguration struct {
	BucketName       string `mapstructure:"bucket_name"       validate:"required"`
	Endpoint         string `mapstructure:"endpoint"          validate:"required"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
	AccessKey        string `mapstructure:"access_key"        validate:"required"`
	SecretKey        string `mapstructure:"secret_key"        validate:"required"`
	Region           string `mapstructure:"region"`
}

type AzureConfiguration struct {
	AccountName      string `mapstructure:"account_name"      validate:"required"`
	ContainerName    string `mapstructure:"container_name"    validate:"required"`
	Endpoint         string `mapstructure:"endpoint"          validate:"omitempty,http_url"`
	ExternalEndpoint string `mapstructure:"external_endpoint" validate:"omitempty,http_url"`
	SubscriptionID   string `mapstructure:"subscription_id"   validate:"required"`
	ResourceGroup    string `mapstructure:"resource_group"    validate:"required"`
}

// GetExternalURL returns the storage provider's browser-accessible URL, used for CSP headers.
func (s *StorageConfiguration) GetExternalURL() string {
	switch s.Type {
	case "minio":
		if s.Minio != nil {
			if s.Minio.ExternalEndpoint != "" {
				return s.Minio.ExternalEndpoint
			}
			return s.Minio.Endpoint
		}
	case "rustfs":
		if s.RustFS != nil {
			if s.RustFS.ExternalEndpoint != "" {
				return s.RustFS.ExternalEndpoint
			}
			return s.RustFS.Endpoint
		}
	case "gcp":
		if s.CloudStorage != nil && s.CloudStorage.ExternalEndpoint != "" {
			return s.CloudStorage.ExternalEndpoint
		}
		return "https://storage.googleapis.com"
	case "aws":
		if s.AWS != nil {
			if s.AWS.ExternalEndpoint != "" {
				return s.AWS.ExternalEndpoint
			}
			cfg, err := awsConfig.LoadDefaultConfig(context.Background())
			if err != nil {
				zap.L().Fatal("Failed to load AWS configuration to resolve S3 endpoint", zap.Error(err))
			}

			params := s3.EndpointParameters{
				Region: aws.String(cfg.Region),
				Bucket: aws.String(s.AWS.BucketName),
			}
			resolver := s3.NewDefaultEndpointResolverV2()
			resolved, err := resolver.ResolveEndpoint(context.Background(), params)
			if err != nil {
				zap.L().Fatal("Failed to resolve AWS S3 endpoint", zap.Error(err))
			}
			return resolved.URI.String()
		}
		return ""
	case "s3":
		if s.S3 != nil {
			if s.S3.ExternalEndpoint != "" {
				return s.S3.ExternalEndpoint
			}
			return s.S3.Endpoint
		}
	case "azure":
		if s.Azure != nil {
			if s.Azure.ExternalEndpoint != "" {
				return s.Azure.ExternalEndpoint
			}
			return fmt.Sprintf("https://%s.blob.core.windows.net", s.Azure.AccountName)
		}
	}
	return ""
}

type QueueConfig struct {
	Name string `mapstructure:"name" validate:"required"`
}

type EventsConfiguration struct {
	Type      string                    `mapstructure:"type"      validate:"required,oneof=jetstream gcp aws memory azure"`
	Queues    map[string]QueueConfig    `mapstructure:"queues"    validate:"required,dive"`
	Jetstream *JetStreamEventsConfig    `mapstructure:"jetstream" validate:"required_if=Type jetstream"`
	PubSub    *PubSubConfiguration      `mapstructure:"gcp"       validate:"required_if=Type gcp"`
	Azure     *AzureEventsConfiguration `mapstructure:"azure"     validate:"required_if=Type azure"`
}

type AzureEventsConfiguration struct {
	AccountName string `mapstructure:"account_name" validate:"required"`
	Endpoint    string `mapstructure:"endpoint"     validate:"omitempty,http_url"`
}

type PubSubConfiguration struct {
	ProjectID          string `mapstructure:"project_id"          validate:"required"`
	SubscriptionSuffix string `mapstructure:"subscription_suffix"`
}

type JetStreamEventsConfig struct {
	Host string `mapstructure:"host" validate:"required"`
	Port string `mapstructure:"port" validate:"required"`
}

type TLSMode string

const (
	TLSModeSSL      TLSMode = "ssl"
	TLSModeStartTLS TLSMode = "starttls"
	TLSModeNone     TLSMode = "none"
)

type MailerConfiguration struct {
	Host          string  `mapstructure:"host"            validate:"required"`
	Port          int     `mapstructure:"port"            validate:"required"`
	Username      string  `mapstructure:"username"`
	Password      string  `mapstructure:"password"`
	Sender        string  `mapstructure:"sender"          validate:"required"`
	TLSMode       TLSMode `mapstructure:"tls_mode"        validate:"required,oneof=ssl starttls none"`
	SkipVerifyTLS bool    `mapstructure:"skip_verify_tls"`
}

type NotifierConfiguration struct {
	Type       string                           `mapstructure:"type"       validate:"required,oneof=smtp filesystem"`
	SMTP       *MailerConfiguration             `mapstructure:"smtp"       validate:"required_if=Type smtp"`
	Filesystem *FilesystemNotifierConfiguration `mapstructure:"filesystem" validate:"required_if=Type filesystem"`
}

type FilesystemNotifierConfiguration struct {
	Directory string `mapstructure:"directory" validate:"required"`
}

type ActivityConfiguration struct {
	Type       string                           `mapstructure:"type"       validate:"required,oneof=loki filesystem"`
	Loki       *LokiConfiguration               `mapstructure:"loki"       validate:"required_if=Type loki"`
	Filesystem *FilesystemActivityConfiguration `mapstructure:"filesystem" validate:"required_if=Type filesystem"`
}

type FilesystemActivityConfiguration struct {
	Directory string `mapstructure:"directory" validate:"required"`
}

type LokiConfiguration struct {
	Endpoint string `mapstructure:"endpoint" validate:"required,http_url"`
}

type StaticConfiguration struct {
	Enabled bool `mapstructure:"enabled"`
}

type AuthConfig struct {
	TokenSecret        string
	MFAEncryptionKey   string
	AccessTokenExpiry  int
	RefreshTokenExpiry int
	MFATokenExpiry     int
	WebURL             string
	CookieSecureForce  bool
}

func (c *AppConfiguration) GetAuthConfig() AuthConfig {
	return AuthConfig{
		TokenSecret:        c.TokenSecret,
		MFAEncryptionKey:   c.MFAEncryptionKey,
		AccessTokenExpiry:  c.AccessTokenExpiry,
		RefreshTokenExpiry: c.RefreshTokenExpiry,
		MFATokenExpiry:     c.MFATokenExpiry,
		WebURL:             c.WebURL,
		CookieSecureForce:  c.CookieSecureForce,
	}
}

func (c *AppConfiguration) RequestTimeout() time.Duration {
	return time.Duration(c.RequestTimeoutSeconds) * time.Second
}
