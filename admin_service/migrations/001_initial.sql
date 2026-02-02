-- Admin Service Database Migration
-- Initial schema for RBAC, tenant management, and audit logging

-- Create tenants table
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    plan VARCHAR(50) DEFAULT 'free',
    status VARCHAR(50) DEFAULT 'active',
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create roles table
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
    status VARCHAR(50) DEFAULT 'active',
    permissions TEXT[] DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(code, tenant_id)
);

-- Create permissions table
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create audit_logs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID,
    tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
    action VARCHAR(50) NOT NULL,
    resource VARCHAR(100) NOT NULL,
    resource_id VARCHAR(255),
    old_value JSONB,
    new_value JSONB,
    ip_address VARCHAR(45),
    user_agent TEXT,
    metadata JSONB DEFAULT '{}',
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_roles_tenant ON roles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant ON audit_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp);
CREATE INDEX IF NOT EXISTS idx_permissions_resource ON permissions(resource);

-- Insert default permissions
INSERT INTO permissions (code, name, description, resource, action) VALUES
    ('users.read', 'Read Users', 'View user information', 'users', 'read'),
    ('users.write', 'Write Users', 'Create and update users', 'users', 'write'),
    ('users.delete', 'Delete Users', 'Delete users', 'users', 'delete'),
    ('roles.read', 'Read Roles', 'View role information', 'roles', 'read'),
    ('roles.write', 'Write Roles', 'Create and update roles', 'roles', 'write'),
    ('roles.delete', 'Delete Roles', 'Delete roles', 'roles', 'delete'),
    ('tenants.read', 'Read Tenants', 'View tenant information', 'tenants', 'read'),
    ('tenants.write', 'Write Tenants', 'Create and update tenants', 'tenants', 'write'),
    ('tenants.delete', 'Delete Tenants', 'Delete tenants', 'tenants', 'delete'),
    ('audit.read', 'Read Audit Logs', 'View audit logs', 'audit', 'read'),
    ('settings.read', 'Read Settings', 'View system settings', 'settings', 'read'),
    ('settings.write', 'Write Settings', 'Modify system settings', 'settings', 'write')
ON CONFLICT (code) DO NOTHING;

-- Insert default superadmin role for system-level operations
INSERT INTO tenants (id, name, plan, status) VALUES
    ('00000000-0000-0000-0000-000000000001', 'System', 'enterprise', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO roles (code, name, description, tenant_id, status, permissions) VALUES
    ('superadmin', 'Super Administrator', 'Full system access', '00000000-0000-0000-0000-000000000001', 'active', ARRAY['*:*'])
ON CONFLICT (code, tenant_id) DO NOTHING;
