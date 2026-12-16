-- +goose Up
-- +goose StatementBegin

CREATE TABLE teams
    (
        id uuid
            PRIMARY KEY DEFAULT gen_random_uuid(),
        name TEXT NOT NULL,
        description TEXT NOT NULL DEFAULT '',
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

        CONSTRAINT idx_teams_name
            UNIQUE (name)
    );

CREATE TABLE team_members
    (
        user_id uuid NOT NULL,
        team_id uuid NOT NULL,
        source TEXT NOT NULL,
        provider_key TEXT NOT NULL DEFAULT '',
        role TEXT NOT NULL DEFAULT 'member',
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

        PRIMARY KEY (user_id, team_id, source),
        CONSTRAINT fk_team_members_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE,
        CONSTRAINT fk_team_members_team_id
            FOREIGN KEY (team_id) REFERENCES teams (id) ON UPDATE CASCADE ON DELETE CASCADE
    );

CREATE INDEX idx_team_members_team_id ON team_members (team_id);

CREATE TABLE team_buckets
    (
        team_id uuid NOT NULL,
        bucket_id uuid NOT NULL,
        "group" group_type NOT NULL,
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

        PRIMARY KEY (team_id, bucket_id),
        CONSTRAINT fk_team_buckets_team_id
            FOREIGN KEY (team_id) REFERENCES teams (id) ON UPDATE CASCADE ON DELETE CASCADE,
        CONSTRAINT fk_team_buckets_bucket_id
            FOREIGN KEY (bucket_id) REFERENCES buckets (id) ON UPDATE CASCADE ON DELETE CASCADE
    );

CREATE INDEX idx_team_buckets_bucket_id ON team_buckets (bucket_id);

CREATE TABLE team_mappings
    (
        id uuid
            PRIMARY KEY DEFAULT gen_random_uuid(),
        team_id uuid NOT NULL,
        provider_key TEXT NOT NULL,
        external_group TEXT NOT NULL,
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

        CONSTRAINT idx_team_mappings_unique
            UNIQUE (provider_key, external_group, team_id),
        CONSTRAINT fk_team_mappings_team_id
            FOREIGN KEY (team_id) REFERENCES teams (id) ON UPDATE CASCADE ON DELETE CASCADE
    );

CREATE INDEX idx_team_mappings_team_id ON team_mappings (team_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS team_mappings;
DROP TABLE IF EXISTS team_buckets;
DROP TABLE IF EXISTS team_members;
DROP TABLE IF EXISTS teams;

-- +goose StatementEnd
