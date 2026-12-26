CREATE TABLE users
(
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    uid              INTEGER UNIQUE NOT NULL,
    display_name     TEXT NOT NULL,
    user_role        INTEGER NOT NULL DEFAULT 0,
    user_status      INTEGER NOT NULL DEFAULT 1,
    user_group       TEXT NOT NULL DEFAULT 'default',
    avatar_url       TEXT NOT NULL DEFAULT '',
    user_settings    TEXT,
    user_permissions TEXT,
    email            TEXT NOT NULL DEFAULT '',
    phone            TEXT NOT NULL DEFAULT '',
    is_verified      INTEGER NOT NULL DEFAULT 0,
    login_count      INTEGER NOT NULL DEFAULT 0,
    last_login_at    DATETIME,
    extra            TEXT,
    deleted_at       INTEGER NOT NULL DEFAULT 0,
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_updated_at ON users(updated_at);
CREATE INDEX idx_users_display_name ON users(display_name);

CREATE TRIGGER update_users_updated_at AFTER UPDATE ON users
FOR EACH ROW
BEGIN
    UPDATE users SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;
