# 🗃️ Database Schema Documentation

## Overview
The File Vault system uses PostgreSQL 15 as its primary database. The schema is designed for efficiency, scalability, and data integrity with proper indexing and constraints.

## Tables Overview

| Table Name | Description | Primary Key |
|------------|-------------|-------------|
| users | User accounts and authentication | id (UUID) |
| file_contents | Deduplicated file content storage | id (UUID) |
| files | File metadata and references | id (UUID) |
| folders | Hierarchical folder structure | id (UUID) |
| shares | File sharing permissions | id (UUID) |
| file_tags | File tagging system | file_id, tag |
| user_sessions | Active user sessions | id (UUID) |
| audit_logs | Activity tracking | id (UUID) |
| rate_limits | API rate limiting | user_id, endpoint |

## Detailed Schema

### 1. users
Stores user account information and authentication details.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    storage_used BIGINT DEFAULT 0,
    storage_quota BIGINT DEFAULT 104857600, -- 100MB default
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP,
    CONSTRAINT chk_role CHECK (role IN ('user', 'admin', 'moderator')),
    CONSTRAINT chk_storage CHECK (storage_used >= 0 AND storage_used <= storage_quota)
);

-- Indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_created_at ON users(created_at);
```

### 2. file_contents
Stores deduplicated file content with hash-based identification.

```sql
CREATE TABLE file_contents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hash VARCHAR(64) NOT NULL UNIQUE, -- SHA-256 hash
    size BIGINT NOT NULL,
    mime_type VARCHAR(255) NOT NULL,
    storage_path VARCHAR(500) NOT NULL,
    reference_count INTEGER DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_accessed TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_size CHECK (size > 0),
    CONSTRAINT chk_ref_count CHECK (reference_count >= 0)
);

-- Indexes
CREATE UNIQUE INDEX idx_file_contents_hash ON file_contents(hash);
CREATE INDEX idx_file_contents_mime_type ON file_contents(mime_type);
CREATE INDEX idx_file_contents_reference_count ON file_contents(reference_count);
```

### 3. files
File metadata and user ownership information.

```sql
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content_id UUID NOT NULL REFERENCES file_contents(id),
    folder_id UUID REFERENCES folders(id) ON DELETE SET NULL,
    filename VARCHAR(255) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    is_public BOOLEAN DEFAULT false,
    public_token VARCHAR(100) UNIQUE,
    download_count INTEGER DEFAULT 0,
    uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP, -- Soft delete
    metadata JSONB, -- Additional metadata
    CONSTRAINT chk_download_count CHECK (download_count >= 0)
);

-- Indexes
CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_content_id ON files(content_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);
CREATE INDEX idx_files_filename ON files(filename);
CREATE INDEX idx_files_uploaded_at ON files(uploaded_at);
CREATE INDEX idx_files_deleted_at ON files(deleted_at);
CREATE INDEX idx_files_public_token ON files(public_token) WHERE public_token IS NOT NULL;

-- Full-text search
CREATE INDEX idx_files_fulltext ON files 
    USING gin(to_tsvector('english', filename || ' ' || original_name));
```

### 4. folders
Hierarchical folder structure for file organization.

```sql
CREATE TABLE folders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES folders(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    path TEXT NOT NULL, -- Materialized path for efficient queries
    depth INTEGER NOT NULL DEFAULT 0,
    is_public BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_depth CHECK (depth >= 0),
    CONSTRAINT unq_user_parent_name UNIQUE(user_id, parent_id, name)
);

-- Indexes
CREATE INDEX idx_folders_user_id ON folders(user_id);
CREATE INDEX idx_folders_parent_id ON folders(parent_id);
CREATE INDEX idx_folders_path ON folders(path);
CREATE INDEX idx_folders_depth ON folders(depth);
```

### 5. shares
File and folder sharing permissions.

```sql
CREATE TABLE shares (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID REFERENCES files(id) ON DELETE CASCADE,
    folder_id UUID REFERENCES folders(id) ON DELETE CASCADE,
    shared_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shared_with UUID REFERENCES users(id) ON DELETE CASCADE,
    permission VARCHAR(20) NOT NULL DEFAULT 'view',
    share_link VARCHAR(255) UNIQUE,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    accessed_at TIMESTAMP,
    access_count INTEGER DEFAULT 0,
    CONSTRAINT chk_share_target CHECK (
        (file_id IS NOT NULL AND folder_id IS NULL) OR 
        (file_id IS NULL AND folder_id IS NOT NULL)
    ),
    CONSTRAINT chk_permission CHECK (permission IN ('view', 'download', 'edit', 'admin')),
    CONSTRAINT chk_access_count CHECK (access_count >= 0)
);

-- Indexes
CREATE INDEX idx_shares_file_id ON shares(file_id);
CREATE INDEX idx_shares_folder_id ON shares(folder_id);
CREATE INDEX idx_shares_shared_by ON shares(shared_by);
CREATE INDEX idx_shares_shared_with ON shares(shared_with);
CREATE INDEX idx_shares_expires_at ON shares(expires_at);
CREATE INDEX idx_shares_share_link ON shares(share_link) WHERE share_link IS NOT NULL;
```

### 6. file_tags
Tagging system for files.

```sql
CREATE TABLE file_tags (
    file_id UUID NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    tag VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (file_id, tag)
);

-- Indexes
CREATE INDEX idx_file_tags_tag ON file_tags(tag);
CREATE INDEX idx_file_tags_file_id ON file_tags(file_id);
```

### 7. user_sessions
Active user session management.

```sql
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    refresh_token_hash VARCHAR(64) UNIQUE,
    ip_address INET,
    user_agent TEXT,
    expires_at TIMESTAMP NOT NULL,
    refresh_expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_activity TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    revoked_at TIMESTAMP
);

-- Indexes
CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_token_hash ON user_sessions(token_hash);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX idx_user_sessions_revoked_at ON user_sessions(revoked_at);
```

### 8. audit_logs
Comprehensive activity tracking for compliance and debugging.

```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50),
    entity_id UUID,
    details JSONB,
    ip_address INET,
    user_agent TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'success',
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_status CHECK (status IN ('success', 'failure', 'warning'))
);

-- Indexes
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_entity_type ON audit_logs(entity_type);
CREATE INDEX idx_audit_logs_entity_id ON audit_logs(entity_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX idx_audit_logs_status ON audit_logs(status);
```

### 9. rate_limits
API rate limiting per user and endpoint.

```sql
CREATE TABLE rate_limits (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint VARCHAR(255) NOT NULL,
    request_count INTEGER NOT NULL DEFAULT 0,
    window_start TIMESTAMP NOT NULL,
    window_end TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, endpoint, window_start),
    CONSTRAINT chk_request_count CHECK (request_count >= 0)
);

-- Indexes
CREATE INDEX idx_rate_limits_user_endpoint ON rate_limits(user_id, endpoint);
CREATE INDEX idx_rate_limits_window ON rate_limits(window_start, window_end);
```

## Views

### user_storage_summary
Provides a summary of user storage usage.

```sql
CREATE VIEW user_storage_summary AS
SELECT 
    u.id,
    u.email,
    u.storage_used,
    u.storage_quota,
    ROUND((u.storage_used::numeric / NULLIF(u.storage_quota, 0)) * 100, 2) as usage_percentage,
    COUNT(DISTINCT f.id) as file_count,
    COUNT(DISTINCT fo.id) as folder_count,
    SUM(fc.size) as actual_storage,
    (SUM(fc.size) - u.storage_used) as dedup_savings
FROM users u
LEFT JOIN files f ON f.user_id = u.id AND f.deleted_at IS NULL
LEFT JOIN folders fo ON fo.user_id = u.id
LEFT JOIN file_contents fc ON fc.id = f.content_id
GROUP BY u.id, u.email, u.storage_used, u.storage_quota;
```

### file_statistics
Aggregated file statistics by type.

```sql
CREATE VIEW file_statistics AS
SELECT 
    fc.mime_type,
    COUNT(DISTINCT f.id) as file_count,
    COUNT(DISTINCT f.user_id) as user_count,
    SUM(fc.size) as total_size,
    AVG(fc.size) as avg_size,
    MAX(fc.size) as max_size,
    MIN(fc.size) as min_size,
    SUM(f.download_count) as total_downloads,
    AVG(fc.reference_count) as avg_dedup_ratio
FROM file_contents fc
JOIN files f ON f.content_id = fc.id
WHERE f.deleted_at IS NULL
GROUP BY fc.mime_type;
```

## Functions and Triggers

### Update timestamp trigger
Automatically updates the `updated_at` column.

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply to tables
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_files_updated_at BEFORE UPDATE ON files
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_folders_updated_at BEFORE UPDATE ON folders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

### Update user storage
Updates user storage when files are added or removed.

```sql
CREATE OR REPLACE FUNCTION update_user_storage()
RETURNS TRIGGER AS $$
DECLARE
    content_size BIGINT;
BEGIN
    IF TG_OP = 'INSERT' THEN
        SELECT size INTO content_size FROM file_contents WHERE id = NEW.content_id;
        UPDATE users SET storage_used = storage_used + content_size 
        WHERE id = NEW.user_id;
    ELSIF TG_OP = 'DELETE' THEN
        SELECT size INTO content_size FROM file_contents WHERE id = OLD.content_id;
        UPDATE users SET storage_used = GREATEST(storage_used - content_size, 0) 
        WHERE id = OLD.user_id;
    END IF;
    RETURN NULL;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_user_storage_trigger
AFTER INSERT OR DELETE ON files
FOR EACH ROW EXECUTE FUNCTION update_user_storage();
```

### Update reference count
Maintains file content reference counting for deduplication.

```sql
CREATE OR REPLACE FUNCTION update_reference_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE file_contents 
        SET reference_count = reference_count + 1 
        WHERE id = NEW.content_id;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE file_contents 
        SET reference_count = GREATEST(reference_count - 1, 0) 
        WHERE id = OLD.content_id;
    END IF;
    RETURN NULL;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_reference_count_trigger
AFTER INSERT OR DELETE ON files
FOR EACH ROW EXECUTE FUNCTION update_reference_count();
```

## Migration Files

### 001_initial_schema.up.sql
```sql
-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm"; -- For fuzzy search

-- Create all tables in order...
-- (Include all CREATE TABLE statements from above)
```

### 001_initial_schema.down.sql
```sql
-- Drop all tables in reverse order
DROP TABLE IF EXISTS rate_limits CASCADE;
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS user_sessions CASCADE;
DROP TABLE IF EXISTS file_tags CASCADE;
DROP TABLE IF EXISTS shares CASCADE;
DROP TABLE IF EXISTS files CASCADE;
DROP TABLE IF EXISTS folders CASCADE;
DROP TABLE IF EXISTS file_contents CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- Drop extensions
DROP EXTENSION IF EXISTS "pg_trgm";
DROP EXTENSION IF EXISTS "uuid-ossp";
```

### 002_add_indexes.up.sql
```sql
-- Add performance indexes
-- (Include all CREATE INDEX statements from above)
```

### 003_add_functions.up.sql
```sql
-- Add functions and triggers
-- (Include all functions and triggers from above)
```

## Performance Considerations

### Indexing Strategy
- Primary keys use UUIDs for distributed systems compatibility
- Foreign keys are indexed for JOIN performance
- Composite indexes for common query patterns
- Partial indexes for nullable columns
- GIN indexes for full-text search

### Query Optimization Tips
1. Use prepared statements to prevent SQL injection
2. Implement connection pooling (recommended: 20-50 connections)
3. Use EXPLAIN ANALYZE for query optimization
4. Consider partitioning for audit_logs table at scale
5. Regular VACUUM and ANALYZE for statistics

### Scaling Recommendations
1. **Read Replicas**: For read-heavy workloads
2. **Partitioning**: For large tables (audit_logs, files)
3. **Archiving**: Move old audit logs to cold storage
4. **Caching**: Redis for frequently accessed data
5. **CDN**: For file content delivery

## Backup and Recovery

### Backup Strategy
```bash
# Daily full backup
pg_dump -h localhost -U filevault_user -d filevault_db -F custom -f backup_$(date +%Y%m%d).dump

# Point-in-time recovery with WAL archiving
archive_mode = on
archive_command = 'cp %p /backup/wal/%f'
```

### Recovery Procedure
```bash
# Restore from backup
pg_restore -h localhost -U filevault_user -d filevault_db -v backup_20240921.dump

# Point-in-time recovery
recovery_target_time = '2024-09-21 10:00:00'
```

## Monitoring Queries

### Storage Usage by User
```sql
SELECT 
    email,
    pg_size_pretty(storage_used::bigint) as used,
    pg_size_pretty(storage_quota::bigint) as quota,
    ROUND((storage_used::numeric / storage_quota) * 100, 2) as percentage
FROM users
ORDER BY storage_used DESC
LIMIT 10;
```

### Deduplication Efficiency
```sql
SELECT 
    COUNT(DISTINCT fc.id) as unique_files,
    SUM(fc.reference_count) as total_references,
    pg_size_pretty(SUM(fc.size)::bigint) as unique_size,
    pg_size_pretty(SUM(fc.size * fc.reference_count)::bigint) as without_dedup,
    ROUND(1 - (SUM(fc.size)::numeric / SUM(fc.size * fc.reference_count)), 2) as savings_ratio
FROM file_contents fc
WHERE fc.reference_count > 0;
```

### Active Sessions
```sql
SELECT 
    u.email,
    COUNT(s.id) as session_count,
    MAX(s.last_activity) as last_active
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.expires_at > CURRENT_TIMESTAMP
    AND s.revoked_at IS NULL
GROUP BY u.email
ORDER BY session_count DESC;
```

## Maintenance Tasks

### Daily Maintenance
```sql
-- Clean expired sessions
DELETE FROM user_sessions WHERE expires_at < CURRENT_TIMESTAMP;

-- Clean old rate limit records
DELETE FROM rate_limits WHERE window_end < CURRENT_TIMESTAMP - INTERVAL '1 day';

-- Update statistics
ANALYZE;
```

### Weekly Maintenance
```sql
-- Remove orphaned file contents
DELETE FROM file_contents 
WHERE reference_count = 0 
    AND created_at < CURRENT_TIMESTAMP - INTERVAL '7 days';

-- Archive old audit logs
INSERT INTO audit_logs_archive 
SELECT * FROM audit_logs 
WHERE created_at < CURRENT_TIMESTAMP - INTERVAL '30 days';

DELETE FROM audit_logs 
WHERE created_at < CURRENT_TIMESTAMP - INTERVAL '30 days';

-- Vacuum to reclaim space
VACUUM ANALYZE;
```