-- +goose Up
-- +goose StatementBegin

CREATE TABLE user_identities
    (
        id uuid
            PRIMARY KEY DEFAULT gen_random_uuid(),
        user_id uuid NOT NULL,
        provider_key TEXT NOT NULL,
        provider_type TEXT NOT NULL,
        issuer TEXT NOT NULL DEFAULT '',
        subject TEXT,
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

        CONSTRAINT fk_user_identities_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
    );

CREATE INDEX idx_user_identities_user_id ON user_identities (user_id);
CREATE UNIQUE INDEX idx_user_identities_oidc ON user_identities (issuer, subject)
    WHERE provider_type = 'oidc';
CREATE UNIQUE INDEX idx_user_identities_ldap ON user_identities (provider_key, subject)
    WHERE provider_type = 'ldap';

-- OIDC subjects are unknown until the next login, LDAP accounts are identified by email.
INSERT INTO user_identities (user_id, provider_key, provider_type, subject, created_at)
SELECT id, provider_key, provider_type::text, CASE WHEN provider_type = 'ldap' THEN email END, created_at
FROM users
WHERE provider_type != 'local' AND deleted_at IS NULL;

DROP INDEX IF EXISTS idx_users_email_provider_key;
CREATE UNIQUE INDEX idx_users_local_email ON users (email)
    WHERE hashed_password IS NOT NULL AND deleted_at IS NULL;

ALTER TABLE users DROP COLUMN provider_type;
ALTER TABLE users DROP COLUMN provider_key;
DROP TYPE IF EXISTS provider_type;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

CREATE TYPE provider_type AS ENUM ('local', 'oidc', 'ldap');
ALTER TABLE users ADD COLUMN provider_type provider_type NOT NULL DEFAULT 'local';
ALTER TABLE users ADD COLUMN provider_key TEXT NOT NULL DEFAULT 'local';
ALTER TABLE users ALTER COLUMN provider_type DROP DEFAULT;
ALTER TABLE users ALTER COLUMN provider_key DROP DEFAULT;

UPDATE users SET provider_type = i.provider_type::provider_type, provider_key = i.provider_key
FROM user_identities i
WHERE i.user_id = users.id;

DROP INDEX IF EXISTS idx_users_local_email;
CREATE UNIQUE INDEX idx_users_email_provider_key ON users (email, provider_key) WHERE deleted_at IS NULL;

DROP TABLE IF EXISTS user_identities;

-- +goose StatementEnd
