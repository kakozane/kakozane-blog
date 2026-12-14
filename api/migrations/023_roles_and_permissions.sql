CREATE TABLE IF NOT EXISTS roles (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(64) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    can_access_admin TINYINT(1) NOT NULL DEFAULT 1,
    is_system TINYINT(1) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id BIGINT NOT NULL,
    permission VARCHAR(64) NOT NULL,
    PRIMARY KEY (role_id, permission),
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

ALTER TABLE users
    ADD COLUMN role_id BIGINT NULL,
    ADD KEY idx_users_role_id (role_id),
    ADD CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles(id);

INSERT IGNORE INTO roles (code, name, description, can_access_admin, is_system) VALUES
    ('super_admin', '超级管理员', '拥有后台全部菜单与角色权限管理能力', 1, 1),
    ('editor', '内容编辑', '负责文章、自定义页面、分类标签与媒体库管理', 1, 0),
    ('reader', '普通读者', '仅限前台阅读、点赞与评论，无后台访问权限', 0, 1);

INSERT IGNORE INTO role_permissions (role_id, permission)
SELECT r.id, p.permission
FROM roles r
JOIN (
    SELECT 'menu:posts' AS permission
    UNION ALL SELECT 'menu:pages'
    UNION ALL SELECT 'menu:trash'
    UNION ALL SELECT 'menu:categories'
    UNION ALL SELECT 'menu:tags'
    UNION ALL SELECT 'menu:comments'
    UNION ALL SELECT 'menu:users'
    UNION ALL SELECT 'menu:roles'
    UNION ALL SELECT 'menu:visitor_card'
    UNION ALL SELECT 'menu:media'
    UNION ALL SELECT 'menu:friends'
    UNION ALL SELECT 'menu:projects'
    UNION ALL SELECT 'menu:settings'
    UNION ALL SELECT 'menu:monitor'
    UNION ALL SELECT 'menu:monitor_login_logs'
    UNION ALL SELECT 'menu:monitor_operation_logs'
    UNION ALL SELECT 'menu:monitor_request_logs'
) p
WHERE r.code = 'super_admin';

INSERT IGNORE INTO role_permissions (role_id, permission)
SELECT r.id, p.permission
FROM roles r
JOIN (
    SELECT 'menu:posts' AS permission
    UNION ALL SELECT 'menu:pages'
    UNION ALL SELECT 'menu:trash'
    UNION ALL SELECT 'menu:categories'
    UNION ALL SELECT 'menu:tags'
    UNION ALL SELECT 'menu:media'
) p
WHERE r.code = 'editor';

UPDATE users
SET role_id = (SELECT id FROM roles WHERE code = 'super_admin' LIMIT 1)
WHERE role = 'admin' AND role_id IS NULL;

UPDATE users
SET role_id = (SELECT id FROM roles WHERE code = 'reader' LIMIT 1)
WHERE role <> 'admin' AND role_id IS NULL;
