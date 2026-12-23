-- +goose Up
-- +goose StatementBegin

CREATE TABLE user_identities
    (
        id TEXT PRIMARY KEY,
        user_id TEXT NOT NULL,
        provider_key TEXT NOT NULL,
        provider_type TEXT NOT NULL,
        issuer TEXT NOT NULL DEFAULT '',
        subject TEXT,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

        CONSTRAINT fk_user_identities_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
    );

CREATE INDEX idx_user_identities_user_id ON user_identities (user_id);
CREATE UNIQUE INDEX idx_user_identities_oidc ON user_identities (issuer, subject)
    WHERE provider_type = 'oidc';
CREATE UNIQUE INDEX idx_user_identities_ldap ON user_identities (provider_key, subject)
    WHERE provider_type = 'ldap';

-- OIDC subjects are unknown until the next login, LDAP accounts are identified by email.
-- Each user has a single provider before this migration, so the user ID is a valid unique identity ID.
INSERT INTO user_identities (id, user_id, provider_key, provider_type, subject, created_at)
SELECT id, id, provider_key, provider_type, CASE WHEN provider_type = 'ldap' THEN email END, created_at
FROM users
WHERE provider_type != 'local' AND deleted_at IS NULL;

DROP INDEX IF EXISTS idx_users_email_provider_key;
CREATE UNIQUE INDEX idx_users_local_email ON users (email)
    WHERE hashed_password IS NOT NULL AND deleted_at IS NULL;

ALTER TABLE users DROP COLUMN provider_type;
ALTER TABLE users DROP COLUMN provider_key;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE users ADD COLUMN provider_type TEXT NOT NULL DEFAULT 'local';
ALTER TABLE users ADD COLUMN provider_key TEXT NOT NULL DEFAULT 'local';

UPDATE users SET provider_type = i.provider_type, provider_key = i.provider_key
FROM user_identities i
WHERE i.user_id = users.id;

DROP INDEX IF EXISTS idx_users_local_email;
CREATE UNIQUE INDEX idx_users_email_provider_key ON users (email, provider_key) WHERE deleted_at IS NULL;

DROP TABLE IF EXISTS user_identities;

-- +goose StatementEnd
