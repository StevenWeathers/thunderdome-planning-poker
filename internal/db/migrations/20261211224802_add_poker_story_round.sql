-- +goose Up
-- Earlier rounds of a story, kept when voting restarts. The round being voted on stays on poker_story,
-- so existing stories and games read as a single round without any backfill.
CREATE TABLE IF NOT EXISTS thunderdome.poker_story_round (
    story_id uuid NOT NULL REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    round integer NOT NULL,
    votes jsonb NOT NULL DEFAULT '[]'::jsonb,
    votestart_time timestamp with time zone,
    voteend_time timestamp with time zone,
    PRIMARY KEY (story_id, round)
);

-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE thunderdome.poker_story_activate(IN pokerid uuid, IN storyid uuid)
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- keep the round being replaced, but only if anyone voted in it
    INSERT INTO thunderdome.poker_story_round (story_id, round, votes, votestart_time, voteend_time)
    SELECT s.id,
        (SELECT COUNT(*) FROM thunderdome.poker_story_round r WHERE r.story_id = s.id) + 1,
        s.votes, s.votestart_time,
        CASE WHEN s.active THEN NOW() ELSE s.voteend_time END
    FROM thunderdome.poker_story s
    WHERE s.id = storyid AND s.poker_id = pokerid AND jsonb_array_length(COALESCE(s.votes, '[]'::jsonb)) > 0;
    -- set current active to false
    UPDATE thunderdome.poker_story SET updated_date = NOW(), active = false WHERE poker_id = pokerid AND active = true;
    -- set id active to true
    UPDATE thunderdome.poker_story SET updated_date = NOW(), active = true, skipped = false, points = '', votestart_time = NOW(), votes = '[]'::jsonb WHERE id = storyid;
    -- set battle voting_locked and active_story_id
    UPDATE thunderdome.poker SET last_active = NOW(), updated_date = NOW(), voting_locked = false, active_story_id = storyid WHERE id = pokerid;
    COMMIT;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE thunderdome.poker_story_activate(IN pokerid uuid, IN storyid uuid)
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- set current active to false
    UPDATE thunderdome.poker_story SET updated_date = NOW(), active = false WHERE poker_id = pokerid AND active = true;
    -- set id active to true
    UPDATE thunderdome.poker_story SET updated_date = NOW(), active = true, skipped = false, points = '', votestart_time = NOW(), votes = '[]'::jsonb WHERE id = storyid;
    -- set battle voting_locked and active_story_id
    UPDATE thunderdome.poker SET last_active = NOW(), updated_date = NOW(), voting_locked = false, active_story_id = storyid WHERE id = pokerid;
    COMMIT;
END;
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS thunderdome.poker_story_round;
