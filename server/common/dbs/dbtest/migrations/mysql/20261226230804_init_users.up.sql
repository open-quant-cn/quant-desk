CREATE TABLE users
(
    id               BIGINT AUTO_INCREMENT PRIMARY KEY,
    uid              BIGINT UNIQUE NOT NULL,
    display_name     VARCHAR(191)  NOT NULL,
    user_role        BIGINT        NOT NULL DEFAULT 0,
    user_status      BIGINT        NOT NULL DEFAULT 1,
    user_group       VARCHAR(191)  NOT NULL DEFAULT 'default',
    avatar_url       VARCHAR(1024) NOT NULL DEFAULT '',
    user_settings    JSON,
    user_permissions JSON,
    email            VARCHAR(255)  NOT NULL DEFAULT '',
    phone            VARCHAR(32)   NOT NULL DEFAULT '',
    is_verified      BOOLEAN       NOT NULL DEFAULT FALSE,
    login_count      BIGINT        NOT NULL DEFAULT 0,
    last_login_at    TIMESTAMP     NULL,
    extra            JSON,
    deleted_at       BIGINT        NOT NULL DEFAULT 0,
    created_at       TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_users_updated_at (updated_at),
    INDEX idx_users_display_name (display_name)
);
