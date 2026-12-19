CREATE TYPE game_status_type AS ENUM ('ACTIVE', 'INACTIVE');

CREATE TABLE games
(
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name              TEXT             NOT NULL,
    default_league_id BIGINT           NOT NULL,
    start_date        TIMESTAMPTZ      NOT NULL,
    end_date          TIMESTAMPTZ      NOT NULL,
    game_status       game_status_type NOT NULL,
    c_at              TIMESTAMPTZ      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    u_at              TIMESTAMPTZ      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    d_at              TIMESTAMPTZ
);

-- a deleted game never blocks a new one with the same name and dates
CREATE UNIQUE INDEX games_name_dates_live_key
    ON games (name, start_date, end_date)
    WHERE d_at IS NULL;

CREATE TRIGGER trigger_update_u_at
    BEFORE UPDATE ON games
    FOR EACH ROW
    EXECUTE FUNCTION update_u_at_column();
