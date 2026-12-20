-- +goose Up
-- +goose StatementBegin

-- support ticket text was stored HTML escaped, but is only ever displayed as plain text
CREATE FUNCTION pg_temp.unescape_html(value TEXT) RETURNS TEXT AS $$
    -- &amp; is last so that an escaped entity the user typed stays as they typed it
    SELECT replace(replace(replace(replace(replace(replace(
        value, '&#39;', ''''), '&#34;', '"'), '&lt;', '<'), '&gt;', '>'), '&#13;', chr(13)), '&amp;', '&')
$$ LANGUAGE sql IMMUTABLE;

UPDATE thunderdome.support_ticket SET
    full_name = pg_temp.unescape_html(full_name),
    email = pg_temp.unescape_html(email),
    inquiry = pg_temp.unescape_html(inquiry)
WHERE position('&' IN full_name || email || inquiry) > 0;

UPDATE thunderdome.notification SET data = jsonb_set(data, '{name}', to_jsonb(pg_temp.unescape_html(data->>'name')))
WHERE type IN ('SUPPORT_TICKET_NEW', 'SUPPORT_TICKET_ASSIGNED') AND position('&' IN data->>'name') > 0;

DROP FUNCTION pg_temp.unescape_html(TEXT);

-- +goose StatementEnd

-- +goose Down
-- the unescaped text is valid for the earlier version too
SELECT 1;
