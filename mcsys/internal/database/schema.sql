-- =============================================
-- Club Management System - Database Schema
-- PostgreSQL DDL Script
-- =============================================

-- Roles table
CREATE TABLE IF NOT EXISTS roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255),
    school VARCHAR(255),
    leader_title VARCHAR(255),
    account VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    bank_account VARCHAR(255),
    role_id INTEGER REFERENCES roles(id) ON DELETE SET NULL
);

-- Permissions table
CREATE TABLE IF NOT EXISTS permissions (
    id SERIAL PRIMARY KEY,
    target VARCHAR(255) NOT NULL,
    action VARCHAR(255) NOT NULL,
    description VARCHAR(255),
    UNIQUE (target, action)
);

-- Permission_Roles junction table
CREATE TABLE IF NOT EXISTS permission_roles (
    role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id INTEGER NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- Events table
CREATE TABLE IF NOT EXISTS events (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    event_time TIMESTAMP WITH TIME ZONE
);

-- Teams table
CREATE TABLE IF NOT EXISTS teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    budget DECIMAL(15, 2) DEFAULT 0,
    event_id INTEGER REFERENCES events(id) ON DELETE CASCADE
);

-- Team_Users junction table
CREATE TABLE IF NOT EXISTS team_users (
    team_id INTEGER NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (team_id, user_id)
);

-- Transactions table
CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    trans_name VARCHAR(255),
    trans_type VARCHAR(255),
    amount DECIMAL(15, 2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    operator_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    event_id INTEGER REFERENCES events(id) ON DELETE SET NULL
);

-- Reimbursements table
CREATE TABLE IF NOT EXISTS reimbursements (
    id SERIAL PRIMARY KEY,
    content TEXT,
    amount DECIMAL(15, 2),
    status VARCHAR(50) DEFAULT 'Pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    adder_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    reim_type VARCHAR(255),
    purpose TEXT,
    team_id INTEGER REFERENCES teams(id) ON DELETE SET NULL,
    event_id INTEGER REFERENCES events(id) ON DELETE SET NULL,
    is_archived BOOLEAN DEFAULT FALSE,
    archived_at TIMESTAMP WITH TIME ZONE
);

-- Receipts table
CREATE TABLE IF NOT EXISTS receipts (
    id SERIAL PRIMARY KEY,
    path VARCHAR(1024),
    uploaded TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    reim_id INTEGER REFERENCES reimbursements(id) ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_users_account ON users(account);
CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);
CREATE INDEX IF NOT EXISTS idx_teams_event_id ON teams(event_id);
CREATE INDEX IF NOT EXISTS idx_team_users_user_id ON team_users(user_id);
CREATE INDEX IF NOT EXISTS idx_reimbursements_team_id ON reimbursements(team_id);
CREATE INDEX IF NOT EXISTS idx_reimbursements_event_id ON reimbursements(event_id);
CREATE INDEX IF NOT EXISTS idx_reimbursements_adder_id ON reimbursements(adder_id);
CREATE INDEX IF NOT EXISTS idx_reimbursements_status ON reimbursements(status);
CREATE INDEX IF NOT EXISTS idx_receipts_reim_id ON receipts(reim_id);
CREATE INDEX IF NOT EXISTS idx_transactions_event_id ON transactions(event_id);
