CREATE TABLE credentials (
    user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    username TEXT NOT NULL UNIQUE CHECK (
        length(username) BETWEEN 3 AND 64 AND username GLOB '[a-z0-9]*'
        AND username NOT GLOB '*[^a-z0-9._-]*'
    ),
    name TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 100),
    password_hash TEXT NOT NULL CHECK (length(password_hash)=68),
    password_copy TEXT CHECK (length(password_copy) BETWEEN 1 AND 2048),
    setup_until INTEGER NOT NULL CHECK (setup_until >= -1)
) STRICT;

CREATE TRIGGER credentials_insert BEFORE INSERT ON credentials
WHEN (NEW.password_copy IS NOT NULL) <> (SELECT role='monitor' FROM users WHERE id=NEW.user_id)
BEGIN
    SELECT RAISE(ABORT, 'invalid credential role');
END;

CREATE TRIGGER credentials_update BEFORE UPDATE ON credentials
WHEN OLD.user_id<>NEW.user_id OR (NEW.password_copy IS NOT NULL) <> (SELECT role='monitor' FROM users WHERE id=NEW.user_id)
BEGIN
    SELECT RAISE(ABORT, 'invalid credential role');
END;

CREATE TRIGGER credentials_role_change BEFORE UPDATE OF role ON users
WHEN NEW.role<>OLD.role AND EXISTS (SELECT 1 FROM credentials WHERE user_id=OLD.id)
BEGIN
    SELECT RAISE(ABORT, 'replace credentials before role change');
END;
