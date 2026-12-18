-- +goose Up
-- What a member shares about themselves within one organization, apart from their account.

CREATE TABLE IF NOT EXISTS thunderdome.organization_member_profile (
    organization_id UUID NOT NULL,
    -- memberships aren't removed with their account, so the profile has to be
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    bio VARCHAR(1000) NOT NULL DEFAULT '',
    ask_me_about VARCHAR(200) NOT NULL DEFAULT '',
    start_date DATE,
    show_bio BOOLEAN NOT NULL DEFAULT TRUE,
    show_ask_me_about BOOLEAN NOT NULL DEFAULT TRUE,
    -- when the member last saved it, null until they have
    updated_at TIMESTAMPTZ,
    reminded_at TIMESTAMPTZ,
    PRIMARY KEY (organization_id, user_id),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES thunderdome.organization_user(organization_id, user_id) ON DELETE CASCADE
);

ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS profiles_enabled BOOLEAN NOT NULL DEFAULT TRUE;
-- how long a profile may go unchanged before its member is asked to review it, 0 never asks
ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS profile_review_months SMALLINT NOT NULL DEFAULT 0;

-- members keep what they had written on their account, shared or hidden as it was
INSERT INTO thunderdome.organization_member_profile
    (organization_id, user_id, ask_me_about, show_ask_me_about, updated_at)
SELECT ou.organization_id, ou.user_id, p.ask_me_about, p.show_ask_me_about, p.updated_at
FROM thunderdome.organization_user ou
JOIN thunderdome.user_directory_profile p ON p.user_id = ou.user_id
WHERE p.ask_me_about <> ''
ON CONFLICT DO NOTHING;

-- +goose Down
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS profile_review_months;
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS profiles_enabled;
DROP TABLE IF EXISTS thunderdome.organization_member_profile;
