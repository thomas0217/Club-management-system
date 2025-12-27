# Final Project - Club Management System

## Team Information
* **Team Number**: [Team Number]
* **Members**:
  * [Name] ([Student ID]) - [Department/Year]
  * [Name] ([Student ID]) - [Department/Year]
  * [Name] ([Student ID]) - [Department/Year]

## Introduction
The **Club Management System** is a comprehensive web-based application designed to streamline the administrative tasks of university clubs. It serves as a centralized platform for managing members, organizing events, coordinating teams, and handling financial reimbursements. The system replaces disparate spreadsheets and manual processes with a unified database-driven solution, ensuring data accuracy, security, and efficient collaboration among club members and administrators.

## Design Motivation

### Problem Addressed
Student clubs often rely on manual methods like Google Sheets or physical forms to track membership, event participation, and financial claims. This leads to:
1.  **Data Inconsistency**: Redundant or out-of-sync records across different files.
2.  **Lack of Access Control**: Difficult to restrict sensitive financial data to authorized personnel.
3.  **Inefficient Workflow**: Manual approval processes for reimbursements are slow and prone to errors.

### Suitability of Solution
Our system addresses these issues by:
*   **Centralization**: Storing all data in a single, relational database.
*   **Role-Based Access Control (RBAC)**: Ensuring users only access data relevant to their role (Admin, Superuser, Member).
*   **Automated Validation**: Enforcing business rules, such as preventing reimbursements from exceeding team budgets.

### Need for a Database
A database is essential for this application to:
*   **Handle Relationships**: diverse entities (Users, Events, Teams, Reimbursements) are deeply interconnected. A relational database efficiently manages these one-to-many and many-to-many relationships.
*   **Data Integrity**: Features like foreign keys and transactions prevent orphaned records (e.g., a reimbursement without a valid user) and ensure financial data reliability.
*   **Scalability**: As the club grows, the system can handle thousands of records without performance degradation compared to spreadsheet solutions.

## Database Design

### Database Schema
The system uses a **PostgreSQL** database with the following tables:

*   **Users**: Stores user credentials and profile info.
    *   `id` (PK), `account`, `password` (hashed), `role_id` (FK).
*   **Roles**: Defines user roles (e.g., Admin, Member).
    *   `id` (PK), `name`.
*   **Permissions**: Defines granular access rights (Target, Action).
    *   `id` (PK), `target`, `action`.
*   **PermissionRoles**: Join table for Role-Permission (Many-to-Many).
    *   `role_id` (FK, PK), `permission_id` (FK, PK).
*   **Events**: Clubs events.
    *   `id` (PK), `name`, `event_time`.
*   **Teams**: Sub-groups within events.
    *   `id` (PK), `name`, `budget`, `event_id` (FK).
*   **TeamUsers**: User membership in teams (Many-to-Many).
    *   `team_id` (FK, PK), `user_id` (FK, PK).
*   **Reimbursements**: Financial claims.
    *   `id` (PK), `content`, `amount`, `status`, `adder_id` (FK), `team_id` (FK), `event_id` (FK).
*   **Receipts**: Images/files linked to reimbursements.
    *   `id` (PK), `path`, `reim_id` (FK).
*   **Transactions**: Records of processed payments.
    *   `id` (PK), `amount`, `operator_id` (FK).

### Schema Changes from Milestone 2

**Table:** Reimbursement
**Change Type:** Modified
**Specific Change:** Added `is_archived` (Boolean) and `archived_at` (Timestamp) columns.
**Rationale:** Implemented a "soft delete" feature. Instead of permanently removing reimbursement records, which messes up historical financial reports, we now mark them as archived. This requires schema support to filter active records.

### Design Choices
*   **Foreign Keys**: Used extensively (e.g., `role_id` in Users, `event_id` in Teams) to strictly enforce referential integrity. Use of `ON DELETE CASCADE` (managed via application logic or DB constraints) ensures cleanup.
*   **Indexes**: Primary keys are automatically indexed for fast lookups. Foreign keys are indexed to optimize potential JOIN operations, which are frequent (e.g., fetching all Teams for an Event).
*   **Normalization**: The schema is largely in **BCNF**. Each table represents a single entity. Data redundancy is minimized (e.g., User details are not repeated in Reimbursements, only `user_id` is stored).
    *   *Trade-off*: We prioritized normalization to avoid update anomalies. The performance cost of JOINs is mitigated by the moderate dataset size typical for a club usage (thousands of records, not millions).

## Data Sources

### Data Origin and Format
*   **Source**: Data is primarily **user-generated** within the application context.
    *   *Initial Setup*: An admin user creates Roles and Permissions via a seeder script.
    *   *Operation*: Users create Events, join Teams, and submit Reimbursements.
*   **Format**: Structured relational data (strings, integers, timestamps, decimals for money).

### Data Collection Challenges
Since the system relies on user input, the main challenge is **input validation**.
*   *Challenge*: Users might input negative budgets or invalid dates.
*   *Solution*: Implemented strict validation in the Go backend (Service layer) before data reaches the database.

### 100 Tuple Demonstration
*[Please insert a screenshot or copy-paste of a SQL query result here showing 100+ rows, e.g., from the User or Transaction table]*

## Data Import and Strategies
*   **Import Method**: We use a `Seeder` (Go script) to check for the existence of critical data (Roles: Admin, Member) and insert them if missing on startup. `db.FirstOrCreate` is used to prevent duplicates.
*   **Creation Strategy**: The database schema is automatically synchronized using **GORM AutoMigrate**. This ensures the DB structure always matches the Go code definitions without manual DDL execution.

## Application with Database

### Target Users
1.  **Administrators**: Full access to manage Users, Roles, and system settings.
2.  **Team Leaders (Superusers)**: Can create Events and Teams, and manage budgets.
3.  **Members**: Can join teams and submit/view their own Reimbursements.

### Functionalities
*   **User Management**: Create, Update, Delete users (Admin).
*   **Event & Team Planning**: Define events and allocate team budgets.
*   **Reimbursement Workflow**:
    1.  Member submits request (Create).
    2.  System validates against Team budget (Read/Logic).
    3.  Leader approves/rejects (Update).
    4.  Transaction recorded (Create).

### Relevant SQL Queries (Raw SQL Equivalents)
Although the application uses GORM, the underlying operations performed are standard SQL. Here are the core queries for the main functions:

**1. Create a Reimbursement**
```sql
INSERT INTO reimbursements (content, amount, status, adder_id, team_id, event_id, created_at)
VALUES ('Office Supplies', 150.00, 'Pending', 1, 5, 2, '2025-12-27 10:00:00');
```

**2. Retrieve Reimbursements for a User (with Joins)**
```sql
SELECT r.*, u.name as adder_name, t.name as team_name, e.name as event_name
FROM reimbursements r
JOIN users u ON r.adder_id = u.id
JOIN teams t ON r.team_id = t.id
JOIN events e ON r.event_id = e.id
WHERE r.adder_id = 1 AND r.is_archived = false;
```

**3. Update Reimbursement Status**
```sql
UPDATE reimbursements 
SET status = 'Approved', amount = 200.00 
WHERE id = 42;
```

**4. Check Team Budget (Aggregation)**
```sql
SELECT SUM(amount) 
FROM reimbursements 
WHERE team_id = 5 AND status IN ('Approved', 'Paid');
```

### Database Connection
The application connects to PostgreSQL using the `pgx` driver wrapped by GORM.
*   **Connection String**: Constructed dynamically from environment variables (`DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`).
*   **Pooling**: The `sql.DB` object manages a pool of idle and active connections to handle concurrent requests efficiently.
