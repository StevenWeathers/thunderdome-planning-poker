-- +goose Up
-- +goose StatementBegin
-- concealed and hidden now behave the same, the server holds back what others wrote during brainstorm
UPDATE thunderdome.retro SET brainstorm_visibility = 'hidden' WHERE brainstorm_visibility = 'concealed';
UPDATE thunderdome.retro_settings SET brainstorm_visibility = 'hidden' WHERE brainstorm_visibility = 'concealed';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- the retros that were concealed can't be told apart from hidden ones, so there is nothing to restore
SELECT 1;
-- +goose StatementEnd
