-- +goose Up
CREATE TABLE thunderdome.risk_rating (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    risk_id uuid NOT NULL REFERENCES thunderdome.risk (id) ON DELETE CASCADE,
    likelihood smallint NOT NULL,
    impact smallint NOT NULL,
    user_id uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX risk_rating_risk_id_idx ON thunderdome.risk_rating (risk_id, created_at);
-- history starts from the current rating of the risks there are, which no one is named for
INSERT INTO thunderdome.risk_rating (risk_id, likelihood, impact)
SELECT id, likelihood, impact FROM thunderdome.risk;

-- +goose Down
DROP TABLE thunderdome.risk_rating;
