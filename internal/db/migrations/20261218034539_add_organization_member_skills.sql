-- +goose Up
-- +goose StatementBegin
-- an unlisted skill came from a hidden profile, the catalog shows it only once someone shows it
ALTER TABLE thunderdome.organization_skill ADD COLUMN unlisted BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE thunderdome.organization_member_profile ADD COLUMN show_skills BOOLEAN NOT NULL DEFAULT TRUE;

CREATE TABLE thunderdome.organization_member_skill (
    organization_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES thunderdome.organization_skill(id) ON DELETE CASCADE,
    learning BOOLEAN NOT NULL DEFAULT FALSE,
    -- 0 is not given, then beginner to expert
    level SMALLINT NOT NULL DEFAULT 0 CHECK (level BETWEEN 0 AND 4),
    mentor BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (organization_id, user_id, skill_id),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES thunderdome.organization_user(organization_id, user_id) ON DELETE CASCADE,
    CHECK (NOT learning OR (level = 0 AND NOT mentor))
);
CREATE INDEX organization_member_skill_skill_idx ON thunderdome.organization_member_skill (skill_id);

-- account skills are carried into each membership and its catalog, shown or hidden as they were
CREATE TEMPORARY TABLE carried_skill ON COMMIT DROP AS
SELECT ou.organization_id, ou.user_id, left(s.name, 64) AS name, a.show_skills
FROM thunderdome.organization_user ou
JOIN thunderdome.organization o ON o.id = ou.organization_id
JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
JOIN thunderdome.user_directory_profile a ON a.user_id = ou.user_id
CROSS JOIN LATERAL unnest(a.skills) AS s(name)
WHERE s.name <> '';

INSERT INTO thunderdome.organization_skill (organization_id, name, unlisted)
SELECT c.organization_id, min(c.name), NOT bool_or(c.show_skills)
FROM carried_skill c
WHERE NOT EXISTS (SELECT 1 FROM thunderdome.organization_skill s
    WHERE s.organization_id = c.organization_id AND lower(s.name) = lower(c.name) AND s.status <> 'pending')
GROUP BY c.organization_id, lower(c.name);

INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id)
SELECT c.organization_id, c.user_id, s.id
FROM carried_skill c
JOIN thunderdome.organization_skill s
    ON s.organization_id = c.organization_id AND lower(s.name) = lower(c.name) AND s.status <> 'pending'
ON CONFLICT DO NOTHING;

INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, show_skills)
SELECT DISTINCT c.organization_id, c.user_id, c.show_skills FROM carried_skill c
ON CONFLICT (organization_id, user_id) DO UPDATE SET show_skills = EXCLUDED.show_skills;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- without the unlisted flag, names only hidden profiles brought would show in the catalog
DELETE FROM thunderdome.organization_skill s WHERE s.unlisted AND NOT EXISTS (
    SELECT 1 FROM thunderdome.organization_member_skill m
    JOIN thunderdome.organization_member_profile p
        ON p.organization_id = m.organization_id AND p.user_id = m.user_id
    WHERE m.skill_id = s.id AND p.show_skills);
DROP TABLE thunderdome.organization_member_skill;
ALTER TABLE thunderdome.organization_member_profile DROP COLUMN show_skills;
ALTER TABLE thunderdome.organization_skill DROP COLUMN unlisted;
-- +goose StatementEnd
