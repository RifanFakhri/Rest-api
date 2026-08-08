CREATE TABLE IF NOT EXISTS roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_roles_deleted_at ON roles(deleted_at);

-- Insert default seed roles
INSERT INTO roles (name, description) 
VALUES ('admin', 'System Administrator'), ('user', 'Standard User')
ON CONFLICT (name) DO NOTHING;
