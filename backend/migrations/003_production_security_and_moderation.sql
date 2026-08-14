ALTER TABLE users
  ADD COLUMN role ENUM('user','moderator','admin') NOT NULL DEFAULT 'user' AFTER status,
  ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE AFTER role,
  ADD COLUMN password_changed_at DATETIME(3) NULL AFTER password_hash;

UPDATE users SET is_demo = TRUE WHERE id BETWEEN 1 AND 21;
UPDATE users SET role = 'admin' WHERE username = '202300450154';

ALTER TABLE posts ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE AFTER is_official;
ALTER TABLE review_objects ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE AFTER source;
ALTER TABLE news ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE AFTER ingestion_mode;
UPDATE posts SET is_demo=TRUE WHERE id BETWEEN 1 AND 4;
UPDATE review_objects SET is_demo=TRUE WHERE id BETWEEN 1 AND 6;
UPDATE news SET is_demo=TRUE WHERE id BETWEEN 1 AND 5;

ALTER TABLE reviews
  MODIFY COLUMN status ENUM('pending','approved','rejected','folded','deleted') NOT NULL DEFAULT 'pending',
  ADD UNIQUE KEY uk_reviews_object_author (object_id, author_id);

CREATE TABLE moderation_actions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  admin_id BIGINT UNSIGNED NOT NULL,
  target_type ENUM('post','comment','review','nomination','report','user','setting') NOT NULL,
  target_id BIGINT UNSIGNED NOT NULL,
  action VARCHAR(32) NOT NULL,
  reason VARCHAR(255) NOT NULL DEFAULT '',
  metadata JSON NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_moderation_target (target_type,target_id),
  KEY idx_moderation_admin_created (admin_id,created_at),
  CONSTRAINT fk_moderation_admin FOREIGN KEY (admin_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE app_settings (
  setting_key VARCHAR(64) NOT NULL,
  setting_value VARCHAR(255) NOT NULL,
  updated_by BIGINT UNSIGNED NULL,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (setting_key),
  CONSTRAINT fk_settings_admin FOREIGN KEY (updated_by) REFERENCES users(id)
) ENGINE=InnoDB;

INSERT INTO app_settings(setting_key,setting_value) VALUES
  ('current_semester','2026-2027-1'),
  ('ugc_enabled','true')
ON DUPLICATE KEY UPDATE setting_value=VALUES(setting_value);
