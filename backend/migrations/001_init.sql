-- hilltalk initial schema (MySQL 8.4+)
-- Passwords contain salted PBKDF2-SHA256 hashes only; media files contain OSS URLs/keys only.

CREATE TABLE users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  username VARCHAR(32) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  nickname VARCHAR(24) NOT NULL,
  avatar_url VARCHAR(512) NOT NULL DEFAULT '',
  college VARCHAR(100) NOT NULL DEFAULT '',
  major VARCHAR(100) NOT NULL DEFAULT '',
  grade VARCHAR(20) NOT NULL DEFAULT '',
  bio VARCHAR(160) NOT NULL DEFAULT '',
  student_no_encrypted VARBINARY(512) NULL,
  cas_subject VARCHAR(191) NULL,
  status ENUM('active','muted','banned') NOT NULL DEFAULT 'active',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), UNIQUE KEY uk_users_username (username), UNIQUE KEY uk_users_cas_subject (cas_subject)
) ENGINE=InnoDB;

CREATE TABLE user_privacy (
  user_id BIGINT UNSIGNED NOT NULL,
  show_college BOOLEAN NOT NULL DEFAULT FALSE,
  show_major BOOLEAN NOT NULL DEFAULT FALSE,
  show_grade BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (user_id), CONSTRAINT fk_privacy_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE user_stats (
  user_id BIGINT UNSIGNED NOT NULL,
  posts INT UNSIGNED NOT NULL DEFAULT 0,
  reviews INT UNSIGNED NOT NULL DEFAULT 0,
  food_reviews INT UNSIGNED NOT NULL DEFAULT 0,
  semester_posts INT UNSIGNED NOT NULL DEFAULT 0,
  semester_reviews INT UNSIGNED NOT NULL DEFAULT 0,
  semester_food_reviews INT UNSIGNED NOT NULL DEFAULT 0,
  likes_received INT UNSIGNED NOT NULL DEFAULT 0,
  following INT UNSIGNED NOT NULL DEFAULT 0,
  quality_index TINYINT UNSIGNED NOT NULL DEFAULT 0,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (user_id), CONSTRAINT fk_stats_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE posts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  author_id BIGINT UNSIGNED NOT NULL,
  channel ENUM('官方通知','校园生活','学习互助','失物招领') NOT NULL,
  title VARCHAR(50) NOT NULL,
  content VARCHAR(800) NOT NULL,
  image_url VARCHAR(512) NOT NULL DEFAULT '',
  is_official BOOLEAN NOT NULL DEFAULT FALSE,
  status ENUM('pending','published','folded','deleted') NOT NULL DEFAULT 'published',
  like_count INT UNSIGNED NOT NULL DEFAULT 0,
  comment_count INT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_posts_channel_created (channel,created_at), KEY idx_posts_author (author_id),
  FULLTEXT KEY ft_posts_title_content (title,content), CONSTRAINT fk_posts_author FOREIGN KEY (author_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE post_tags (
  post_id BIGINT UNSIGNED NOT NULL, tag VARCHAR(12) NOT NULL,
  PRIMARY KEY (post_id,tag), KEY idx_post_tags_tag (tag), CONSTRAINT fk_post_tags_post FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE post_likes (
  post_id BIGINT UNSIGNED NOT NULL, user_id BIGINT UNSIGNED NOT NULL, created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (post_id,user_id), KEY idx_post_likes_user (user_id),
  CONSTRAINT fk_post_likes_post FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
  CONSTRAINT fk_post_likes_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE comments (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, post_id BIGINT UNSIGNED NOT NULL, author_id BIGINT UNSIGNED NOT NULL,
  content VARCHAR(500) NOT NULL, like_count INT UNSIGNED NOT NULL DEFAULT 0,
  status ENUM('published','folded','deleted') NOT NULL DEFAULT 'published', created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_comments_post_created (post_id,created_at),
  CONSTRAINT fk_comments_post FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
  CONSTRAINT fk_comments_author FOREIGN KEY (author_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE review_objects (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, object_type ENUM('course','food') NOT NULL,
  canonical_name VARCHAR(100) NOT NULL, display_subtitle VARCHAR(191) NOT NULL DEFAULT '',
  score DECIMAL(2,1) NOT NULL DEFAULT 0.0, review_count INT UNSIGNED NOT NULL DEFAULT 0,
  status ENUM('active','archived') NOT NULL DEFAULT 'active', source VARCHAR(100) NOT NULL DEFAULT 'manual',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), UNIQUE KEY uk_review_object_name (object_type,canonical_name), FULLTEXT KEY ft_review_object_name_sub (canonical_name,display_subtitle)
) ENGINE=InnoDB;

CREATE TABLE review_object_badges (
  object_id BIGINT UNSIGNED NOT NULL, badge VARCHAR(24) NOT NULL, PRIMARY KEY (object_id,badge),
  CONSTRAINT fk_object_badges_object FOREIGN KEY (object_id) REFERENCES review_objects(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE review_object_metrics (
  object_id BIGINT UNSIGNED NOT NULL, metric_name VARCHAR(24) NOT NULL, score DECIMAL(2,1) NOT NULL,
  PRIMARY KEY (object_id,metric_name), CONSTRAINT fk_object_metrics_object FOREIGN KEY (object_id) REFERENCES review_objects(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE reviews (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, object_id BIGINT UNSIGNED NOT NULL, author_id BIGINT UNSIGNED NOT NULL,
  score DECIMAL(2,1) NOT NULL, content VARCHAR(500) NOT NULL, image_urls JSON NULL,
  like_count INT UNSIGNED NOT NULL DEFAULT 0, is_valid BOOLEAN NOT NULL DEFAULT FALSE,
  quality_score DECIMAL(5,2) NOT NULL DEFAULT 0, status ENUM('pending','approved','folded','deleted') NOT NULL DEFAULT 'pending',
  semester VARCHAR(20) NOT NULL DEFAULT '', created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_reviews_object_created (object_id,created_at), KEY idx_reviews_author_semester (author_id,semester),
  FULLTEXT KEY ft_reviews_content (content), CONSTRAINT fk_reviews_object FOREIGN KEY (object_id) REFERENCES review_objects(id),
  CONSTRAINT fk_reviews_author FOREIGN KEY (author_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE review_metrics (
  review_id BIGINT UNSIGNED NOT NULL, metric_name VARCHAR(24) NOT NULL, score DECIMAL(2,1) NOT NULL,
  PRIMARY KEY (review_id,metric_name), CONSTRAINT fk_review_metrics_review FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE nominations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, nominator_id BIGINT UNSIGNED NOT NULL, object_type ENUM('course','food') NOT NULL,
  proposed_name VARCHAR(100) NOT NULL, details VARCHAR(800) NOT NULL, normalized_name VARCHAR(100) NOT NULL DEFAULT '',
  status ENUM('pending','approved','rejected','duplicate') NOT NULL DEFAULT 'pending', merged_object_id BIGINT UNSIGNED NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), PRIMARY KEY (id), KEY idx_nominations_status (status,created_at),
  CONSTRAINT fk_nominations_user FOREIGN KEY (nominator_id) REFERENCES users(id),
  CONSTRAINT fk_nominations_object FOREIGN KEY (merged_object_id) REFERENCES review_objects(id)
) ENGINE=InnoDB;

CREATE TABLE news (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, category VARCHAR(20) NOT NULL, title VARCHAR(191) NOT NULL,
  source VARCHAR(100) NOT NULL, source_url VARCHAR(512) NOT NULL DEFAULT '', summary VARCHAR(500) NOT NULL,
  published_at DATETIME NOT NULL, is_hot BOOLEAN NOT NULL DEFAULT FALSE, ingestion_mode ENUM('manual','rss','authorized_crawler') NOT NULL DEFAULT 'manual',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), PRIMARY KEY (id), KEY idx_news_category_published (category,published_at),
  UNIQUE KEY uk_news_source_title (source,title), FULLTEXT KEY ft_news_title_summary (title,summary)
) ENGINE=InnoDB;

CREATE TABLE user_achievements (
  user_id BIGINT UNSIGNED NOT NULL, achievement_code VARCHAR(64) NOT NULL, awarded_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), metadata JSON NULL,
  PRIMARY KEY (user_id,achievement_code), CONSTRAINT fk_achievements_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE reports (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT, reporter_id BIGINT UNSIGNED NOT NULL, target_type ENUM('post','comment','review','user') NOT NULL,
  target_id BIGINT UNSIGNED NOT NULL, reason VARCHAR(100) NOT NULL, details VARCHAR(500) NOT NULL DEFAULT '',
  status ENUM('pending','resolved','dismissed') NOT NULL DEFAULT 'pending', handled_by BIGINT UNSIGNED NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), PRIMARY KEY (id), KEY idx_reports_status_created (status,created_at),
  CONSTRAINT fk_reports_reporter FOREIGN KEY (reporter_id) REFERENCES users(id), CONSTRAINT fk_reports_handler FOREIGN KEY (handled_by) REFERENCES users(id)
) ENGINE=InnoDB;

-- Frontend-compatible local seed data. Seed accounts are display identities only and cannot log in.
INSERT INTO users (id,username,password_hash,nickname,avatar_url,college,major,grade,bio,status,created_at) VALUES
  (1,'demo','disabled','泉边听风','泉','计算机科学与技术学院','计算机科学与技术','2023级','在山大，认真生活，也认真表达。','active','2026-07-17 09:00:00'),
  (2,'campus_news','disabled','校园资讯助手','校','党委宣传部','','','','active','2026-07-01 09:00:00'),
  (3,'sunset','disabled','一颗山楂球','一','艺术学院','','','','active','2026-07-01 09:00:00'),
  (4,'early_class','disabled','努力早八中','努','外国语学院','','','','active','2026-07-01 09:00:00'),
  (5,'walker','disabled','小树林散步者','小','文学院','','','','active','2026-07-01 09:00:00'),
  (6,'observer','disabled','知新楼观察员','知','计算机学院','','','','active','2026-07-01 09:00:00'),
  (7,'foodking','disabled','齐园干饭王','齐','经济学院','','','','active','2026-07-01 09:00:00'),
  (8,'listener','disabled','趵突泉边听雨','趵','医学院','','','','active','2026-07-01 09:00:00'),
  (9,'nightwalker','disabled','兴隆山夜行者','兴','控制学院','','','','active','2026-07-01 09:00:00'),
  (10,'bluewhale','disabled','青岛蓝鲸','青','信息学院','','','','active','2026-07-01 09:00:00'),
  (11,'postman','disabled','小树林邮差','邮','文学院','','','','active','2026-07-01 09:00:00'),
  (12,'library','disabled','图书馆守夜人','图','法学院','','','','active','2026-07-01 09:00:00'),
  (13,'carbs','disabled','快乐碳水脑袋','快','管理学院','','','','active','2026-07-01 09:00:00'),
  (14,'chili','disabled','一勺辣椒油','辣','哲社学院','','','','active','2026-07-01 09:00:00'),
  (15,'queueing','disabled','欣园排队中','欣','控制学院','','','','active','2026-07-01 09:00:00'),
  (16,'pork','disabled','把子肉研究员','把','文学院','','','','active','2026-07-01 09:00:00'),
  (17,'porridge','disabled','今天喝粥吗','粥','公卫学院','','','','active','2026-07-01 09:00:00');

INSERT INTO user_privacy(user_id,show_college,show_major,show_grade)
SELECT id, id=1, FALSE, id=1 FROM users;

INSERT INTO user_stats(user_id,reviews,food_reviews,semester_reviews,semester_food_reviews,likes_received,following,quality_index) VALUES
  (1,36,12,20,8,428,12,86),(2,0,0,0,0,0,0,0),(3,0,0,0,0,132,0,0),(4,0,0,0,0,45,0,0),(5,0,0,0,0,28,0,0),
  (6,260,70,186,60,900,20,92),(7,240,172,172,126,880,30,91),(8,220,40,159,32,700,18,84),(9,200,35,143,28,650,16,78),
  (10,190,128,128,98,620,22,80),(11,170,20,116,16,500,12,68),(12,150,18,107,14,460,11,62),(13,140,112,100,112,430,13,86),
  (14,110,86,82,86,380,10,74),(15,100,79,76,79,350,9,69),(16,90,71,70,71,320,8,65),(17,80,66,64,66,290,7,58);
UPDATE user_stats SET posts=18 WHERE user_id=1;

INSERT INTO posts(id,author_id,channel,title,content,image_url,is_official,status,like_count,comment_count,created_at) VALUES
  (1,2,'官方通知','关于2026年暑期图书馆开放安排的通知','中心校区图书馆暑期将调整开放时间，请同学们合理安排自习与借阅。','',TRUE,'published',86,24,'2026-07-17 10:00:00'),
  (2,3,'校园生活','趵突泉校区的晚霞，今天也太浪漫了','下课路上随手拍到，红墙和晚霞真的很搭。分享给今天没有抬头看天空的你。','/campus-hero.png',FALSE,'published',132,31,'2026-07-17 11:24:00'),
  (3,4,'学习互助','求推荐一门有收获、考核友好的通识课','偏向人文社科方向，希望老师讲课有趣，作业量适中，欢迎学长学姐分享体验。','',FALSE,'published',45,67,'2026-07-17 11:00:00'),
  (4,5,'失物招领','在体育馆南门捡到一串钥匙','有一个红色校园卡套和三把钥匙，已交到体育馆前台。','',FALSE,'published',28,8,'2026-07-17 09:00:00');
INSERT INTO post_tags(post_id,tag) VALUES (1,'校园通知'),(1,'图书馆'),(2,'随手拍'),(2,'校园日常'),(3,'选课'),(3,'求助'),(4,'失物招领');
INSERT INTO post_likes(post_id,user_id) VALUES(2,1);

INSERT INTO review_objects(id,object_type,canonical_name,display_subtitle,score,review_count,status,source) VALUES
  (1,'course','中国传统文化概论','通识核心 · 李老师',4.8,328,'active','manual'),
  (2,'course','数据可视化','专业选修 · 王老师',4.7,186,'active','manual'),
  (3,'course','电影艺术赏析','通识选修 · 陈老师',4.6,412,'active','manual'),
  (4,'food','山大把子肉','中心校区 · 齐园餐厅一层',4.9,521,'active','manual'),
  (5,'food','麻酱拌面','兴隆山校区 · 欣园餐厅',4.7,267,'active','manual'),
  (6,'food','海鲜疙瘩汤','青岛校区 · 曦园餐厅',4.6,198,'active','manual');
INSERT INTO review_object_badges(object_id,badge) VALUES
  (1,'收获满满'),(1,'考核友好'),(2,'案例丰富'),(2,'实用性强'),(3,'课堂有趣'),(3,'氛围轻松'),
  (4,'招牌必吃'),(4,'很下饭'),(5,'酱香浓郁'),(5,'性价比高'),(6,'暖胃'),(6,'料足');
INSERT INTO review_object_metrics(object_id,metric_name,score) VALUES
  (1,'课程收获',4.9),(1,'给分体验',4.7),(1,'作业适量',4.5),(2,'课程收获',4.8),(2,'给分体验',4.5),(2,'作业适量',4.2),
  (3,'课程收获',4.6),(3,'给分体验',4.6),(3,'作业适量',4.8),(4,'口味',4.9),(4,'性价比',4.7),(4,'分量',4.8),
  (5,'口味',4.8),(5,'性价比',4.9),(5,'分量',4.6),(6,'口味',4.7),(6,'性价比',4.5),(6,'分量',4.7);

INSERT INTO news(id,category,title,source,source_url,summary,published_at,is_hot,ingestion_mode) VALUES
  (1,'学术','人工智能赋能高等教育创新论坛即将举行','学术研究部','','多位专家学者将围绕智能时代的教育模式创新展开交流。','2026-07-17 09:00:00',TRUE,'manual'),
  (2,'教务','2026—2027学年第一学期本科生选课提示','本科生院','','请同学们按培养方案及时间安排完成预选、正选与退补选。','2026-07-16 09:00:00',TRUE,'manual'),
  (3,'活动','“青春山大”校园歌手大赛报名开启','校团委','','用声音记录青春，个人与组合均可报名参加。','2026-07-15 09:00:00',FALSE,'manual'),
  (4,'后勤','暑期校车运行时刻调整说明','后勤保障部','','自7月20日起，跨校区班车执行暑期运行时刻表。','2026-07-14 09:00:00',FALSE,'manual'),
  (5,'就业','重点行业暑期实习双选会岗位汇总','学生就业创业指导中心','','本期收录信息技术、先进制造、公共服务等领域岗位。','2026-07-12 09:00:00',FALSE,'manual');
