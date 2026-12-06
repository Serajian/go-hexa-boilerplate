-- Shared by every audited table: its BEFORE UPDATE trigger calls this to set
-- u_at. A type or table that one domain owns goes in that domain's migration.
CREATE OR REPLACE FUNCTION update_u_at_column()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.u_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
