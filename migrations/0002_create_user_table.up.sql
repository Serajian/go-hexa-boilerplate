CREATE TYPE user_role_type AS ENUM ('ADMIN', 'USER');

CREATE TABLE users
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      TEXT           NOT NULL,
    password_hash TEXT           NOT NULL,
    user_role     user_role_type NOT NULL,
    i_at          TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    u_at          TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    d_at          TIMESTAMPTZ
);

-- a deleted user never blocks a new one with the same username
CREATE UNIQUE INDEX users_username_live_key
    ON users (username)
    WHERE d_at IS NULL;

CREATE TRIGGER trigger_update_u_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_u_at_column();
