-- +goose Up
-- +goose StatementBegin
-- more public formats, added once so a template an instance already has by the same name is left alone
INSERT INTO thunderdome.retro_template (id, name, description, format, is_public)
SELECT gen_random_uuid(), v.name, v.description, v.format::jsonb, true
FROM (VALUES
    (
        'Sailboat',
        'Sail toward the goal: what pushes the team on, what holds it back and what to watch out for',
        '{"columns": [
            {"name": "wind", "label": "Wind (what pushes us forward)", "color": "green", "icon": "smiley"},
            {"name": "anchor", "label": "Anchor (what holds us back)", "color": "red", "icon": "frown"},
            {"name": "rocks", "label": "Rocks (risks ahead)", "color": "orange", "icon": "angry"},
            {"name": "island", "label": "Island (our goal)", "color": "blue", "icon": "question"}
        ]}'
    ),
    (
        'Starfish',
        'Decide what to keep doing, do less of, do more of, stop doing and start doing',
        '{"columns": [
            {"name": "keepdoing", "label": "Keep doing", "color": "blue"},
            {"name": "lessof", "label": "Less of", "color": "yellow"},
            {"name": "moreof", "label": "More of", "color": "green"},
            {"name": "stopdoing", "label": "Stop doing", "color": "red"},
            {"name": "startdoing", "label": "Start doing", "color": "purple"}
        ]}'
    ),
    (
        'Rose/Bud/Thorn',
        'Share what went well (rose), what has potential (bud) and what is painful (thorn)',
        '{"columns": [
            {"name": "rose", "label": "Rose (what went well)", "color": "green", "icon": "smiley"},
            {"name": "bud", "label": "Bud (what has potential)", "color": "teal", "icon": "question"},
            {"name": "thorn", "label": "Thorn (what is painful)", "color": "red", "icon": "frown"}
        ]}'
    )
) AS v(name, description, format)
WHERE NOT EXISTS (
    SELECT 1 FROM thunderdome.retro_template t WHERE t.name = v.name AND t.is_public = true
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- a retro keeps the template it was made from, so one in use stays
DELETE FROM thunderdome.retro_template t
WHERE t.is_public = true AND t.name IN ('Sailboat', 'Starfish', 'Rose/Bud/Thorn')
  AND NOT EXISTS (SELECT 1 FROM thunderdome.retro r WHERE r.template_id = t.id)
  AND NOT EXISTS (SELECT 1 FROM thunderdome.retro_settings s WHERE s.template_id = t.id);
-- +goose StatementEnd
