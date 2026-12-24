-- +goose Up
-- Registering may only turn a guest into an account, never change an account that already exists
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION thunderdome.user_register_existing(activeuserid uuid, username character varying, useremail character varying, hashedpassword text, usertype character varying, OUT userid uuid, OUT verifyid uuid)
 RETURNS record
 LANGUAGE plpgsql
AS $function$
BEGIN
    UPDATE thunderdome.users
    SET
        name = userName,
        email = userEmail,
        type = userType,
        last_active = NOW(),
        updated_date = NOW()
    WHERE id = activeUserId AND type = 'GUEST'
    RETURNING id INTO userId;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Nonexistent Guest User';
    END IF;

    INSERT INTO thunderdome.auth_credential (user_id, email, password) VALUES (userid, useremail, hashedpassword);

    INSERT INTO thunderdome.user_verify (user_id) VALUES (userId) RETURNING verify_id INTO verifyId;
END;
$function$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION thunderdome.user_register_existing(activeuserid uuid, username character varying, useremail character varying, hashedpassword text, usertype character varying, OUT userid uuid, OUT verifyid uuid)
 RETURNS record
 LANGUAGE plpgsql
AS $function$
BEGIN
    UPDATE thunderdome.users
    SET
        name = userName,
        email = userEmail,
        type = userType,
        last_active = NOW(),
        updated_date = NOW()
    WHERE id = activeUserId
    RETURNING id INTO userId;

    INSERT INTO thunderdome.auth_credential (user_id, email, password) VALUES (userid, useremail, hashedpassword);

    INSERT INTO thunderdome.user_verify (user_id) VALUES (userId) RETURNING verify_id INTO verifyId;
END;
$function$;
-- +goose StatementEnd
