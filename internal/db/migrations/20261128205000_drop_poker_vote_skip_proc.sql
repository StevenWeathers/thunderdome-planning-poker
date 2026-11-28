-- +goose Up
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS thunderdome.poker_vote_skip(uuid, uuid);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE thunderdome.poker_vote_skip(IN battleid uuid, IN planid uuid)
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- set current active to false
    UPDATE thunderdome.poker_story SET updated_date = NOW(), active = false, skipped = true, voteend_time = NOW() WHERE poker_id = battleid;
    -- set battle voting_locked and active_story_id to null
    UPDATE thunderdome.poker SET updated_date = NOW(), last_active = NOW(), voting_locked = true, active_story_id = null WHERE id = battleid;
    COMMIT;
END;
$$;
-- +goose StatementEnd
