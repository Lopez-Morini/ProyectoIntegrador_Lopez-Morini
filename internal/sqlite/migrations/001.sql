CREATE TABLE users (
    id TEXT PRIMARY KEY CHECK (length(id)=36 AND id GLOB '????????-????-????-????-????????????'
        AND length(replace(id,'-',''))=32 AND replace(id,'-','') NOT GLOB '*[^0-9a-f]*'),
    role TEXT NOT NULL CHECK (role IN ('admin','monitor')),
    active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0,1)),
    created_at INTEGER NOT NULL CHECK (created_at >= 0)
) STRICT;

CREATE INDEX users_active_admin ON users(id) WHERE role='admin' AND active=1;

CREATE TABLE sessions (
    id TEXT PRIMARY KEY CHECK (length(id)=36 AND id GLOB '????????-????-????-????-????????????'
        AND length(replace(id,'-',''))=32 AND replace(id,'-','') NOT GLOB '*[^0-9a-f]*'),
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL CHECK (created_at >= 0),
    revoked_at INTEGER CHECK (revoked_at >= created_at)
) STRICT;

CREATE INDEX sessions_user ON sessions(user_id, revoked_at);

CREATE TABLE audit_logs (
    id TEXT PRIMARY KEY CHECK (length(id)=36 AND id GLOB '????????-????-????-????-????????????'
        AND length(replace(id,'-',''))=32 AND replace(id,'-','') NOT GLOB '*[^0-9a-f]*'),
    actor_id TEXT NOT NULL CHECK (length(actor_id)=36 AND actor_id GLOB '????????-????-????-????-????????????'
        AND length(replace(actor_id,'-',''))=32 AND replace(actor_id,'-','') NOT GLOB '*[^0-9a-f]*'),
    event TEXT NOT NULL CHECK (length(trim(event)) > 0),
    created_at INTEGER NOT NULL CHECK (created_at >= 0)
) STRICT;

CREATE INDEX audit_logs_actor_time ON audit_logs(actor_id, created_at);

CREATE TRIGGER users_last_admin_delete BEFORE DELETE ON users
WHEN OLD.role='admin' AND OLD.active=1 AND NOT EXISTS (
    SELECT 1 FROM users WHERE role='admin' AND active=1 AND id<>OLD.id
)
BEGIN
    SELECT RAISE(ABORT, 'last active admin');
END;

CREATE TRIGGER users_last_admin_update BEFORE UPDATE OF role,active ON users
WHEN OLD.role='admin' AND OLD.active=1 AND (NEW.role<>'admin' OR NEW.active=0)
AND NOT EXISTS (SELECT 1 FROM users WHERE role='admin' AND active=1 AND id<>OLD.id)
BEGIN
    SELECT RAISE(ABORT, 'last active admin');
END;

CREATE TRIGGER users_revoke AFTER UPDATE OF role,active ON users
WHEN OLD.role<>NEW.role OR (OLD.active=1 AND NEW.active=0)
BEGIN
    UPDATE sessions SET revoked_at=max(created_at,CAST(unixepoch('subsec')*1000 AS INTEGER))
    WHERE user_id=OLD.id AND revoked_at IS NULL;
END;
