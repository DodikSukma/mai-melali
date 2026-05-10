-- =============================================================================
-- Migration: 002_create_roles_table.sql
-- Description: Creates roles and user_roles tables.
--              Uses a many-to-many design so one user can hold multiple roles
--              (e.g., a guide who also registers a business).
-- =============================================================================

-- -----------------------------------------------------------------------------
-- TABLE: roles
-- Lookup table of all available roles. Seeded with the three platform roles.
-- Do NOT add application logic here — role semantics live in the service layer.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS roles (
    id          UUID            PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(50)     NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_name ON roles (name);

COMMENT ON TABLE  roles             IS 'Platform roles: guide, business_owner, admin';
COMMENT ON COLUMN roles.name        IS 'Lowercase snake_case role identifier';
COMMENT ON COLUMN roles.description IS 'Human-readable description for admin UI';

-- Seed the three platform roles
INSERT INTO roles (id, name, description) VALUES
    (uuid_generate_v4(), 'guide',          'Local tourism guide who earns loyalty points'),
    (uuid_generate_v4(), 'business_owner', 'Tourism business owner who manages rewards'),
    (uuid_generate_v4(), 'admin',          'MaiMelali platform administrator')
ON CONFLICT (name) DO NOTHING;

-- -----------------------------------------------------------------------------
-- TABLE: user_roles
-- Junction table linking users to their assigned roles.
-- A user can hold multiple roles simultaneously.
-- Roles are assigned at registration and can be added/removed by admin.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS user_roles (
    user_id     UUID        NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    role_id     UUID        NOT NULL REFERENCES roles(id)  ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_by UUID        REFERENCES users(id),  -- NULL = self-assigned at registration

    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles (user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles (role_id);

COMMENT ON TABLE  user_roles              IS 'Many-to-many mapping of users to roles';
COMMENT ON COLUMN user_roles.user_id     IS 'FK to users table';
COMMENT ON COLUMN user_roles.role_id     IS 'FK to roles table';
COMMENT ON COLUMN user_roles.assigned_by IS 'NULL = self-registration; UUID = admin who granted role';
