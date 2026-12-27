-- +goose Up
CREATE TABLE thunderdome.initiative_risk (
    initiative_id uuid NOT NULL REFERENCES thunderdome.initiative (id) ON DELETE CASCADE,
    risk_id uuid NOT NULL REFERENCES thunderdome.risk (id) ON DELETE CASCADE,
    created_by uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (initiative_id, risk_id)
);
CREATE INDEX initiative_risk_risk_id_idx ON thunderdome.initiative_risk (risk_id);

-- +goose Down
DROP TABLE thunderdome.initiative_risk;
