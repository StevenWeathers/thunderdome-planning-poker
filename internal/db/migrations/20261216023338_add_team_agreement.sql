-- +goose Up
-- How a team agreed to work together. version is that of the agreement in force, 0 until there is one, and what it
-- says is in team_agreement_version. review_notified_for holds the next_review_on the team was last told had come.
CREATE TABLE thunderdome.team_agreement (
    team_id UUID PRIMARY KEY REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    version INTEGER NOT NULL DEFAULT 0,
    -- how many months there are between reviews, 0 for none
    review_months SMALLINT NOT NULL DEFAULT 0 CHECK (review_months BETWEEN 0 AND 12),
    next_review_on DATE,
    review_notified_for DATE,
    last_reviewed_at TIMESTAMPTZ,
    last_reviewed_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    retro_prompt BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX team_agreement_next_review_idx ON thunderdome.team_agreement (next_review_on)
    WHERE next_review_on IS NOT NULL;

-- Every version is kept whole, with its agreements in order, numbered from 1 without gaps
CREATE TABLE thunderdome.team_agreement_version (
    team_id UUID NOT NULL REFERENCES thunderdome.team_agreement(team_id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    items JSONB NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (team_id, version)
);

-- The version each member last acknowledged and the one they were last asked to, 0 for none. It goes with the
-- membership, so that someone who joins again is asked again.
CREATE TABLE thunderdome.team_agreement_member (
    team_id UUID NOT NULL REFERENCES thunderdome.team_agreement(team_id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    acknowledged_version INTEGER NOT NULL DEFAULT 0,
    acknowledged_at TIMESTAMPTZ,
    notified_version INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (team_id, user_id),
    FOREIGN KEY (team_id, user_id) REFERENCES thunderdome.team_user(team_id, user_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE thunderdome.team_agreement_member;
DROP TABLE thunderdome.team_agreement_version;
DROP TABLE thunderdome.team_agreement;
