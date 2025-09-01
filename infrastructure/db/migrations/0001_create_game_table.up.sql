CREATE TABLE games
(
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL ,
    default_league_id BIGINT NOT NULL ,
    start_date TIMESTAMP NOT NULL ,
    end_date TIMESTAMP NOT NULL ,
    game_status game_status_type NOT NULL ,
    i_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    u_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    d_at TIMESTAMP DEFAULT NULL,

    UNIQUE (name, start_date, end_date)
);

CREATE TRIGGER trigger_update_u_at
    BEFORE UPDATE ON games
    FOR EACH ROW
    EXECUTE FUNCTION update_u_at_column();