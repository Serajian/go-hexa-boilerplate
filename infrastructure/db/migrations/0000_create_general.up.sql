CREATE TYPE status_type AS ENUM ('ACTIVE', 'INACTIVE','PENDING','PROCESSING','PROCESSED');

CREATE TYPE game_status_type AS ENUM ('ACTIVE', 'INACTIVE');

-- func for updating u_at for each row on UPDATE
CREATE OR REPLACE FUNCTION update_u_at_column()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.u_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ LANGUAGE plpgsql;