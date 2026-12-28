-- +goose Up
CREATE TABLE thunderdome.objective_update_risk (
    update_id uuid NOT NULL REFERENCES thunderdome.objective_update (id) ON DELETE CASCADE,
    risk_id uuid NOT NULL REFERENCES thunderdome.risk (id) ON DELETE CASCADE,
    PRIMARY KEY (update_id, risk_id)
);
CREATE INDEX objective_update_risk_risk_id_idx ON thunderdome.objective_update_risk (risk_id);

CREATE TABLE thunderdome.roadmap_update_risk (
    update_id uuid NOT NULL REFERENCES thunderdome.roadmap_update (id) ON DELETE CASCADE,
    risk_id uuid NOT NULL REFERENCES thunderdome.risk (id) ON DELETE CASCADE,
    PRIMARY KEY (update_id, risk_id)
);
CREATE INDEX roadmap_update_risk_risk_id_idx ON thunderdome.roadmap_update_risk (risk_id);

-- +goose Down
DROP TABLE thunderdome.roadmap_update_risk;
DROP TABLE thunderdome.objective_update_risk;
