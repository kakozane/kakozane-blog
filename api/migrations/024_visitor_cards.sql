CREATE TABLE IF NOT EXISTS visitor_card_templates (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    title_template VARCHAR(120) NOT NULL DEFAULT '欢迎，{{name}}',
    message VARCHAR(300) NOT NULL DEFAULT '',
    signature VARCHAR(100) NOT NULL DEFAULT '',
    theme VARCHAR(16) NOT NULL DEFAULT 'night',
    watermark_text VARCHAR(100) NOT NULL DEFAULT '冬日访客纪念 · {{name}}',
    background_url VARCHAR(255) NOT NULL DEFAULT '',
    version INT NOT NULL DEFAULT 1,
    updated_by BIGINT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO visitor_card_templates (id, title_template, message, signature, theme, watermark_text, background_url, version)
VALUES (
    1,
    '欢迎，{{name}}',
    '愿这个冬天有热茶、好书和刚刚好的雪。感谢你来到这里，留下一段温暖的足迹。',
    'Kakozane Blog',
    'night',
    '冬日访客纪念 · {{name}}',
    '',
    1
);

CREATE TABLE IF NOT EXISTS visitor_cards (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    template_version INT NOT NULL DEFAULT 1,
    card_no VARCHAR(32) NOT NULL UNIQUE,
    display_name_snapshot VARCHAR(100) NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'pending',
    png_path VARCHAR(255) NOT NULL DEFAULT '',
    pdf_path VARCHAR(255) NOT NULL DEFAULT '',
    error_message VARCHAR(255) NOT NULL DEFAULT '',
    generated_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_visitor_cards_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
