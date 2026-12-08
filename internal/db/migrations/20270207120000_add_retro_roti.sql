-- +goose Up
-- +goose StatementBegin
-- how worthwhile each person found the retro, from 1 to 5, one score each that they can change
CREATE TABLE IF NOT EXISTS thunderdome.retro_roti (
    retro_id UUID NOT NULL REFERENCES thunderdome.retro(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    score SMALLINT NOT NULL CHECK (score BETWEEN 1 AND 5),
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (retro_id, user_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.retro_roti;
-- +goose StatementEnd
