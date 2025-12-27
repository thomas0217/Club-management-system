# SQL Statements Executed by the Application

This document lists the actual SQL queries executed by the application's repositories.

### Events Repository
*   **Create Event**
    ```sql
    INSERT INTO events (name, description, event_time)
    VALUES ($1, $2, $3)
    RETURNING id
    ```
*   **Get All Events** (Main Query)
    ```sql
    SELECT id, name, description, event_time FROM events ORDER BY id
    ```
*   **Get Teams for Events** (Batch Load)
    ```sql
    SELECT id, name, budget, event_id 
    FROM teams 
    WHERE event_id = ANY($1)
    ORDER BY id
    ```
*   **Get Team Users for Events** (Batch Load)
    ```sql
    SELECT tu.team_id, tu.user_id, u.id, u.name, u.school, u.leader_title, u.account, u.bank_account, u.role_id,
           t.event_id
    FROM team_users tu
    JOIN users u ON tu.user_id = u.id
    JOIN teams t ON tu.team_id = t.id
    WHERE tu.team_id = ANY($1)
    ORDER BY tu.team_id, tu.user_id
    ```
*   **Get Event By ID**
    ```sql
    SELECT id, name, description, event_time FROM events WHERE id = $1
    ```
*   **Get Teams for Specific Event**
    ```sql
    SELECT id, name, budget, event_id FROM teams WHERE event_id = $1 ORDER BY id
    ```
*   **Get Team Users for Specific Event Teams**
    ```sql
    SELECT tu.team_id, tu.user_id, u.id, u.name, u.school, u.leader_title, u.account, u.bank_account, u.role_id
    FROM team_users tu
    JOIN users u ON tu.user_id = u.id
    WHERE tu.team_id = ANY($1)
    ORDER BY tu.team_id, tu.user_id
    ```
*   **Update Event**
    ```sql
    UPDATE events SET name = $1, description = $2, event_time = $3 WHERE id = $4
    ```
*   **Delete Event (Cascading Transaction)**
    *   Get Teams: `SELECT id FROM teams WHERE event_id = $1`
    *   Delete Team Users: `DELETE FROM team_users WHERE team_id = $1`
    *   Delete Teams: `DELETE FROM teams WHERE event_id = $1`
    *   Get Reimbursements: `SELECT id FROM reimbursements WHERE event_id = $1`
    *   Delete Receipts: `DELETE FROM receipts WHERE reim_id = $1`
    *   Delete Reimbursements: `DELETE FROM reimbursements WHERE event_id = $1`
    *   Delete Transactions: `DELETE FROM transactions WHERE event_id = $1`
    *   Delete Event: `DELETE FROM events WHERE id = $1`

### Users Repository
*   **Create User**
    ```sql
    INSERT INTO users (name, school, leader_title, account, password, bank_account, role_id)
    VALUES ($1, $2, $3, $4, $5, $6, $7)
    RETURNING id
    ```
*   **Get All Users**
    ```sql
    SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
           r.id, r.name
    FROM users u
    LEFT JOIN roles r ON u.role_id = r.id
    ORDER BY u.id
    ```
*   **Get User By ID**
    ```sql
    SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
           r.id, r.name
    FROM users u
    LEFT JOIN roles r ON u.role_id = r.id
    WHERE u.id = $1
    ```
*   **Get User By Account**
    ```sql
    SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
           r.id, r.name
    FROM users u
    LEFT JOIN roles r ON u.role_id = r.id
    WHERE u.account = $1
    ```
*   **Update User**
    ```sql
    UPDATE users 
    SET name = $1, school = $2, leader_title = $3, account = $4, password = $5, bank_account = $6, role_id = $7
    WHERE id = $8
    ```
*   **Delete User**
    ```sql
    DELETE FROM users WHERE id = $1
    ```

### Reimbursements Repository
*   **Create Reimbursement**
    ```sql
    INSERT INTO reimbursements (content, amount, status, created_at, adder_id, reim_type, purpose, team_id, event_id, is_archived, archived_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    RETURNING id
    ```
*   **Get All Reimbursements**
    ```sql
    SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
           r.team_id, r.event_id, r.is_archived, r.archived_at,
           u.id, u.name, u.account,
           t.id, t.name, t.budget,
           e.id, e.name
    FROM reimbursements r
    LEFT JOIN users u ON r.adder_id = u.id
    LEFT JOIN teams t ON r.team_id = t.id
    LEFT JOIN events e ON r.event_id = e.id
    [WHERE r.is_archived = false] -- Optional based on flag
    ORDER BY r.id
    ```
*   **Get Pending Reimbursements**
    ```sql
    SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
           r.team_id, r.event_id, r.is_archived, r.archived_at,
           u.id, u.name, u.account,
           t.id, t.name, t.budget,
           e.id, e.name
    FROM reimbursements r
    LEFT JOIN users u ON r.adder_id = u.id
    LEFT JOIN teams t ON r.team_id = t.id
    LEFT JOIN events e ON r.event_id = e.id
    WHERE r.status = 'Pending'
    ORDER BY r.id
    ```
*   **Get Reimbursement By ID**
    ```sql
    SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
           r.team_id, r.event_id, r.is_archived, r.archived_at,
           u.id, u.name, u.account,
           t.id, t.name, t.budget,
           e.id, e.name
    FROM reimbursements r
    LEFT JOIN users u ON r.adder_id = u.id
    LEFT JOIN teams t ON r.team_id = t.id
    LEFT JOIN events e ON r.event_id = e.id
    WHERE r.id = $1
    ```
*   **Get Receipts for Reimbursement**
    ```sql
    SELECT id, path, uploaded, reim_id FROM receipts WHERE reim_id = $1 ORDER BY id
    ```
*   **Update Reimbursement**
    ```sql
    UPDATE reimbursements 
    SET content = $1, amount = $2, status = $3, created_at = $4, adder_id = $5, 
        reim_type = $6, purpose = $7, team_id = $8, event_id = $9, is_archived = $10, archived_at = $11
    WHERE id = $12
    ```
*   **Set Archived Status**
    ```sql
    UPDATE reimbursements SET is_archived = $1, archived_at = $2 WHERE id = $3
    ```
*   **Get By Adder ID**
    ```sql
    SELECT ... FROM reimbursements r ... WHERE r.adder_id = $1 [AND r.is_archived = false] ORDER BY r.id
    ```
*   **Check Ownership**
    ```sql
    SELECT COUNT(*) FROM reimbursements WHERE id = $1 AND adder_id = $2
    ```
*   **Get Pending By Adder**
    ```sql
    SELECT ... FROM reimbursements r ... 
    WHERE r.adder_id = $1 AND r.status = 'Pending' AND r.is_archived = false 
    ORDER BY r.id
    ```
*   **Check Processed Records for Team Member**
    ```sql
    SELECT COUNT(*) FROM reimbursements 
    WHERE team_id = $1 AND adder_id = $2 AND status IN ('Approved', 'Paid')
    ```

### Teams Repository
*   **Create Team**
    ```sql
    INSERT INTO teams (name, budget, event_id)
    VALUES ($1, $2, $3)
    RETURNING id
    ```
*   **Get All Teams**
    ```sql
    SELECT id, name, budget, event_id FROM teams ORDER BY id
    ```
*   **Get Team By ID**
    ```sql
    SELECT id, name, budget, event_id FROM teams WHERE id = $1
    ```
*   **Update Team**
    ```sql
    UPDATE teams SET name = $1, budget = $2, event_id = $3 WHERE id = $4
    ```
*   **Delete Team**
    ```sql
    DELETE FROM teams WHERE id = $1
    ```
*   **Calculate Team Spending (Spent)**
    ```sql
    SELECT COALESCE(SUM(amount), 0) 
    FROM reimbursements 
    WHERE team_id = $1 AND (status = 'Paid' OR status = 'Approved') AND is_archived = false
    ```
*   **Calculate Team Spending (Pending)**
    ```sql
    SELECT COALESCE(SUM(amount), 0) 
    FROM reimbursements 
    WHERE team_id = $1 AND status = 'Pending' AND is_archived = false
    ```

### Team Users Repository
*   **Create Team User**
    ```sql
    INSERT INTO team_users (team_id, user_id) VALUES ($1, $2)
    ```
*   **Get All Team Users**
    ```sql
    SELECT team_id, user_id FROM team_users ORDER BY team_id, user_id
    ```
*   **Get Team User By ID**
    ```sql
    SELECT team_id, user_id FROM team_users WHERE team_id = $1 AND user_id = $2
    ```
*   **Delete Team User**
    ```sql
    DELETE FROM team_users WHERE team_id = $1 AND user_id = $2
    ```
*   **Check User In Team**
    ```sql
    SELECT COUNT(*) FROM team_users WHERE team_id = $1 AND user_id = $2
    ```
*   **Get Teams By User ID**
    ```sql
    SELECT tu.team_id, tu.user_id, t.id, t.name, t.budget, t.event_id
    FROM team_users tu
    JOIN teams t ON tu.team_id = t.id
    WHERE tu.user_id = $1
    ORDER BY tu.team_id
    ```

### Transactions Repository
*   **Create Transaction**
    ```sql
    INSERT INTO transactions (trans_name, trans_type, amount, created_at, operator_id, event_id)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING id
    ```
*   **Get All Transactions**
    ```sql
    SELECT t.id, t.trans_name, t.trans_type, t.amount, t.created_at, t.operator_id, t.event_id,
           u.id, u.name, u.account,
           e.id, e.name
    FROM transactions t
    LEFT JOIN users u ON t.operator_id = u.id
    LEFT JOIN events e ON t.event_id = e.id
    ORDER BY t.id
    ```
*   **Get Transaction By ID**
    ```sql
    SELECT t.id, t.trans_name, t.trans_type, t.amount, t.created_at, t.operator_id, t.event_id,
           u.id, u.name, u.account,
           e.id, e.name
    FROM transactions t
    LEFT JOIN users u ON t.operator_id = u.id
    LEFT JOIN events e ON t.event_id = e.id
    WHERE t.id = $1
    ```
*   **Update Transaction**
    ```sql
    UPDATE transactions 
    SET trans_name = $1, trans_type = $2, amount = $3, created_at = $4, operator_id = $5, event_id = $6
    WHERE id = $7
    ```
*   **Delete Transaction**
    ```sql
    DELETE FROM transactions WHERE id = $1
    ```

### Receipts Repository
*   **Create Receipt**
    ```sql
    INSERT INTO receipts (path, uploaded, reim_id)
    VALUES ($1, $2, $3)
    RETURNING id
    ```
*   **Get All Receipts**
    ```sql
    SELECT id, path, uploaded, reim_id FROM receipts ORDER BY id
    ```
*   **Get Receipt By ID**
    ```sql
    SELECT id, path, uploaded, reim_id FROM receipts WHERE id = $1
    ```
*   **Update Receipt**
    ```sql
    UPDATE receipts SET path = $1, uploaded = $2, reim_id = $3 WHERE id = $4
    ```
*   **Delete Receipt**
    ```sql
    DELETE FROM receipts WHERE id = $1
    ```

### Roles Repository
*   **Create Role**
    ```sql
    INSERT INTO roles (name) VALUES ($1) RETURNING id
    ```
*   **Get All Roles**
    ```sql
    SELECT id, name FROM roles ORDER BY id
    ```
*   **Get Role By ID**
    ```sql
    SELECT id, name FROM roles WHERE id = $1
    ```
*   **Update Role**
    ```sql
    UPDATE roles SET name = $1 WHERE id = $2
    ```
*   **Delete Role**
    ```sql
    DELETE FROM roles WHERE id = $1
    ```

### Permissions Repository
*   **Create Permission**
    ```sql
    INSERT INTO permissions (target, action, description)
    VALUES ($1, $2, $3)
    RETURNING id
    ```
*   **Get All Permissions**
    ```sql
    SELECT id, target, action, description FROM permissions ORDER BY id
    ```
*   **Get Permission By ID**
    ```sql
    SELECT id, target, action, description FROM permissions WHERE id = $1
    ```
*   **Update Permission**
    ```sql
    UPDATE permissions SET target = $1, action = $2, description = $3 WHERE id = $4
    ```
*   **Delete Permission**
    ```sql
    DELETE FROM permissions WHERE id = $1
    ```

### Permission Roles Repository
*   **Create Permission Role**
    ```sql
    INSERT INTO permission_roles (role_id, permission_id) VALUES ($1, $2)
    ```
*   **Get All Permission Roles**
    ```sql
    SELECT role_id, permission_id FROM permission_roles ORDER BY role_id, permission_id
    ```
*   **Get Permission Role By ID**
    ```sql
    SELECT role_id, permission_id FROM permission_roles WHERE role_id = $1 AND permission_id = $2
    ```
*   **Delete Permission Role**
    ```sql
    DELETE FROM permission_roles WHERE role_id = $1 AND permission_id = $2
    ```
