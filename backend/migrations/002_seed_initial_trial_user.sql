-- Initial trial account. Its content and interactions are retained as normal user data.
-- Password value is never stored directly; this is PBKDF2-SHA256 (120,000 iterations).
INSERT INTO users (
  username,
  password_hash,
  nickname,
  avatar_url,
  grade,
  bio,
  status
) VALUES (
  '202300450154',
  'pbkdf2_sha256$120000$Ih380PJSXehnoYEYbEtPWg$RsFoQrJkRTuYNeLrFDt6R4FaaiRmKKDTBeUDUi89zLI',
  '山大用户154',
  '山',
  '2023级',
  '小山有话说试运行账号',
  'active'
) ON DUPLICATE KEY UPDATE
  password_hash = VALUES(password_hash),
  status = 'active';

INSERT IGNORE INTO user_privacy (user_id, show_college, show_major, show_grade)
SELECT id, FALSE, FALSE, FALSE
FROM users
WHERE username = '202300450154';

INSERT IGNORE INTO user_stats (user_id)
SELECT id
FROM users
WHERE username = '202300450154';
