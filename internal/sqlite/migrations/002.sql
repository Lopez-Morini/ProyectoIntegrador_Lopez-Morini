CREATE TABLE robots (
    id TEXT PRIMARY KEY CHECK (length(id)=36 AND id GLOB '????????-????-????-????-????????????'
        AND length(replace(id,'-',''))=32 AND replace(id,'-','') NOT GLOB '*[^0-9a-f]*'),
    model_id TEXT NOT NULL CHECK (length(trim(model_id)) > 0),
    created_at INTEGER NOT NULL CHECK (created_at >= 0)
) STRICT;

CREATE TABLE user_robots (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    robot_id TEXT NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL CHECK (created_at >= 0),
    PRIMARY KEY (user_id, robot_id)
) STRICT;

CREATE INDEX user_robots_robot ON user_robots(robot_id);

CREATE TRIGGER user_robots_insert BEFORE INSERT ON user_robots
WHEN (SELECT role FROM users WHERE id=NEW.user_id)<>'monitor'
BEGIN
    SELECT RAISE(ABORT, 'monitor required');
END;

CREATE TRIGGER user_robots_update BEFORE UPDATE OF user_id ON user_robots
WHEN (SELECT role FROM users WHERE id=NEW.user_id)<>'monitor'
BEGIN
    SELECT RAISE(ABORT, 'monitor required');
END;

CREATE TRIGGER users_promote AFTER UPDATE OF role ON users
WHEN OLD.role='monitor' AND NEW.role='admin'
BEGIN
    DELETE FROM user_robots WHERE user_id=OLD.id;
END;
