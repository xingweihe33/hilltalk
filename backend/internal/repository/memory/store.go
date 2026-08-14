package memory

import (
	"context"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/repository"
	"sort"
	"strings"
	"sync"
	"time"
)

type session struct {
	userID    int64
	expiresAt time.Time
}

type Store struct {
	mu             sync.RWMutex
	posts          map[int64]model.Post
	comments       map[int64][]model.Comment
	reviewObjects  map[int64]model.ReviewObject
	reviews        map[int64][]model.Review
	news           map[int64]model.News
	users          map[int64]model.User
	privacy        map[int64]model.Privacy
	sessions       map[string]session
	likedPosts     map[int64]map[int64]bool
	nominations    map[int64]model.Nomination
	reports        []model.Report
	actions        []model.ModerationAction
	nextPost       int64
	nextComment    int64
	nextReview     int64
	nextNomination int64
	nextUser       int64
}

func New() *Store {
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.Local)
	s := &Store{
		posts: map[int64]model.Post{}, comments: map[int64][]model.Comment{},
		reviewObjects: map[int64]model.ReviewObject{}, reviews: map[int64][]model.Review{},
		news: map[int64]model.News{}, users: map[int64]model.User{}, privacy: map[int64]model.Privacy{},
		sessions: map[string]session{}, likedPosts: map[int64]map[int64]bool{}, nominations: map[int64]model.Nomination{},
		nextPost: 5, nextComment: 1, nextReview: 1, nextNomination: 1, nextUser: 2,
	}
	s.users[1] = model.User{ID: 1, Username: "demo", Nickname: "泉边听风", Avatar: "泉", College: "计算机科学与技术学院", Major: "计算机科学与技术", Grade: "2023级", Bio: "在山大，认真生活，也认真表达。", CreatedAt: now}
	s.privacy[1] = model.Privacy{College: true, Major: false, Grade: true}
	s.posts[1] = model.Post{ID: 1, Official: true, Channel: "官方通知", Title: "关于2026年暑期图书馆开放安排的通知", Excerpt: "中心校区图书馆暑期将调整开放时间，请同学们合理安排自习与借阅。", Content: "中心校区图书馆暑期将调整开放时间，请同学们合理安排自习与借阅。", Author: "校园资讯助手", Time: "2小时前", Tags: []string{"校园通知", "图书馆"}, Likes: 86, Comments: 24, CreatedAt: now.Add(-2 * time.Hour)}
	s.posts[2] = model.Post{ID: 2, Channel: "校园生活", Title: "趵突泉校区的晚霞，今天也太浪漫了", Excerpt: "下课路上随手拍到，红墙和晚霞真的很搭。分享给今天没有抬头看天空的你。", Content: "下课路上随手拍到，红墙和晚霞真的很搭。分享给今天没有抬头看天空的你。", Author: "一颗山楂球", Time: "36分钟前", Tags: []string{"随手拍", "校园日常"}, Likes: 132, Comments: 31, Image: "/campus-hero.png", CreatedAt: now.Add(-36 * time.Minute)}
	s.posts[3] = model.Post{ID: 3, Channel: "学习互助", Title: "求推荐一门有收获、考核友好的通识课", Excerpt: "偏向人文社科方向，希望老师讲课有趣，作业量适中，欢迎学长学姐分享体验。", Content: "偏向人文社科方向，希望老师讲课有趣，作业量适中，欢迎学长学姐分享体验。", Author: "努力早八中", Time: "1小时前", Tags: []string{"选课", "求助"}, Likes: 45, Comments: 67, CreatedAt: now.Add(-time.Hour)}
	s.posts[4] = model.Post{ID: 4, Channel: "失物招领", Title: "在体育馆南门捡到一串钥匙", Excerpt: "有一个红色校园卡套和三把钥匙，已交到体育馆前台。", Content: "有一个红色校园卡套和三把钥匙，已交到体育馆前台。", Author: "小树林散步者", Time: "3小时前", Tags: []string{"失物招领"}, Likes: 28, Comments: 8, CreatedAt: now.Add(-3 * time.Hour)}
	s.likedPosts[2] = map[int64]bool{1: true}
	objects := []model.ReviewObject{
		{ID: 1, Type: "course", Name: "中国传统文化概论", Sub: "通识核心 · 李老师", Score: 4.8, Count: 328, Badges: []string{"收获满满", "考核友好"}, Metrics: map[string]float64{"课程收获": 4.9, "给分体验": 4.7, "作业适量": 4.5}},
		{ID: 2, Type: "course", Name: "数据可视化", Sub: "专业选修 · 王老师", Score: 4.7, Count: 186, Badges: []string{"案例丰富", "实用性强"}, Metrics: map[string]float64{"课程收获": 4.8, "给分体验": 4.5, "作业适量": 4.2}},
		{ID: 3, Type: "course", Name: "电影艺术赏析", Sub: "通识选修 · 陈老师", Score: 4.6, Count: 412, Badges: []string{"课堂有趣", "氛围轻松"}, Metrics: map[string]float64{"课程收获": 4.6, "给分体验": 4.6, "作业适量": 4.8}},
		{ID: 4, Type: "food", Name: "山大把子肉", Sub: "中心校区 · 齐园餐厅一层", Score: 4.9, Count: 521, Badges: []string{"招牌必吃", "很下饭"}, Metrics: map[string]float64{"口味": 4.9, "性价比": 4.7, "分量": 4.8}},
		{ID: 5, Type: "food", Name: "麻酱拌面", Sub: "兴隆山校区 · 欣园餐厅", Score: 4.7, Count: 267, Badges: []string{"酱香浓郁", "性价比高"}, Metrics: map[string]float64{"口味": 4.8, "性价比": 4.9, "分量": 4.6}},
		{ID: 6, Type: "food", Name: "海鲜疙瘩汤", Sub: "青岛校区 · 曦园餐厅", Score: 4.6, Count: 198, Badges: []string{"暖胃", "料足"}, Metrics: map[string]float64{"口味": 4.7, "性价比": 4.5, "分量": 4.7}},
	}
	for _, object := range objects {
		s.reviewObjects[object.ID] = object
	}
	items := []model.News{
		{ID: 1, Type: "学术", Title: "人工智能赋能高等教育创新论坛即将举行", Source: "学术研究部", Date: "07-17", Hot: true, Summary: "多位专家学者将围绕智能时代的教育模式创新展开交流。"},
		{ID: 2, Type: "教务", Title: "2026—2027学年第一学期本科生选课提示", Source: "本科生院", Date: "07-16", Hot: true, Summary: "请同学们按培养方案及时间安排完成预选、正选与退补选。"},
		{ID: 3, Type: "活动", Title: "“青春山大”校园歌手大赛报名开启", Source: "校团委", Date: "07-15", Summary: "用声音记录青春，个人与组合均可报名参加。"},
		{ID: 4, Type: "后勤", Title: "暑期校车运行时刻调整说明", Source: "后勤保障部", Date: "07-14", Summary: "自7月20日起，跨校区班车执行暑期运行时刻表。"},
		{ID: 5, Type: "就业", Title: "重点行业暑期实习双选会岗位汇总", Source: "学生就业创业指导中心", Date: "07-12", Summary: "本期收录信息技术、先进制造、公共服务等领域岗位。"},
	}
	for _, item := range items {
		s.news[item.ID] = item
	}
	return s
}

func (s *Store) ListPosts(_ context.Context, query, channel string, userID int64) ([]model.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]model.Post, 0, len(s.posts))
	for _, post := range s.posts {
		if channel != "" && channel != "全部" && post.Channel != channel {
			continue
		}
		haystack := strings.ToLower(post.Title + post.Excerpt + post.Content + strings.Join(post.Tags, " "))
		if query != "" && !strings.Contains(haystack, query) {
			continue
		}
		post.Liked = s.likedPosts[post.ID][userID]
		result = append(result, post)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (s *Store) GetPost(_ context.Context, id, userID int64) (model.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	post, ok := s.posts[id]
	if !ok {
		return model.Post{}, repository.ErrNotFound
	}
	post.Liked = s.likedPosts[id][userID]
	return post, nil
}

func (s *Store) CreatePost(_ context.Context, post model.Post) (model.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	post.ID = s.nextPost
	s.nextPost++
	s.posts[post.ID] = post
	return post, nil
}

func (s *Store) TogglePostLike(_ context.Context, postID, userID int64) (model.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	post, ok := s.posts[postID]
	if !ok {
		return model.Post{}, repository.ErrNotFound
	}
	if s.likedPosts[postID] == nil {
		s.likedPosts[postID] = map[int64]bool{}
	}
	if s.likedPosts[postID][userID] {
		delete(s.likedPosts[postID], userID)
		if post.Likes > 0 {
			post.Likes--
		}
	} else {
		s.likedPosts[postID][userID] = true
		post.Likes++
	}
	post.Liked = s.likedPosts[postID][userID]
	s.posts[postID] = post
	return post, nil
}

func (s *Store) ListComments(_ context.Context, postID int64) ([]model.Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.posts[postID]; !ok {
		return nil, repository.ErrNotFound
	}
	return append([]model.Comment(nil), s.comments[postID]...), nil
}
func (s *Store) CreateComment(_ context.Context, comment model.Comment) (model.Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	post, ok := s.posts[comment.PostID]
	if !ok {
		return model.Comment{}, repository.ErrNotFound
	}
	comment.ID = s.nextComment
	s.nextComment++
	s.comments[comment.PostID] = append(s.comments[comment.PostID], comment)
	post.Comments++
	s.posts[comment.PostID] = post
	return comment, nil
}

func (s *Store) ListReviewObjects(_ context.Context, objectType, query string) ([]model.ReviewObject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	query = strings.ToLower(strings.TrimSpace(query))
	result := []model.ReviewObject{}
	for _, object := range s.reviewObjects {
		if objectType != "" && object.Type != objectType {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(object.Name+object.Sub), query) {
			continue
		}
		result = append(result, object)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func (s *Store) GetReviewObject(_ context.Context, id int64) (model.ReviewObject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.reviewObjects[id]
	if !ok {
		return model.ReviewObject{}, repository.ErrNotFound
	}
	return item, nil
}
func (s *Store) CreateReview(_ context.Context, review model.Review) (model.Review, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	object, ok := s.reviewObjects[review.ObjectID]
	if !ok {
		return model.Review{}, repository.ErrNotFound
	}
	review.ID = s.nextReview
	s.nextReview++
	s.reviews[review.ObjectID] = append(s.reviews[review.ObjectID], review)
	if review.ReviewState == "approved" {
		object.Score = float64(int(((object.Score*float64(object.Count)+review.Score)/float64(object.Count+1))*10+0.5)) / 10
		object.Count++
		s.reviewObjects[object.ID] = object
	}
	return review, nil
}
func (s *Store) CreateNomination(_ context.Context, n model.Nomination) (model.Nomination, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n.ID = s.nextNomination
	s.nextNomination++
	s.nominations[n.ID] = n
	return n, nil
}

func (s *Store) ListNews(_ context.Context, category, query string) ([]model.News, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	query = strings.ToLower(strings.TrimSpace(query))
	result := []model.News{}
	for _, item := range s.news {
		if category != "" && category != "全部" && item.Type != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Title+item.Summary), query) {
			continue
		}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func (s *Store) GetNews(_ context.Context, id int64) (model.News, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.news[id]
	if !ok {
		return model.News{}, repository.ErrNotFound
	}
	return item, nil
}
func (s *Store) Ranking(_ context.Context, kind, period string) ([][]any, error) {
	critics := [][]any{{"知新楼观察员", "计算机学院", 186, 92}, {"齐园干饭王", "经济学院", 172, 88}, {"趵突泉边听雨", "医学院", 159, 84}, {"兴隆山夜行者", "控制学院", 143, 78}, {"青岛蓝鲸", "信息学院", 128, 73}, {"小树林邮差", "文学院", 116, 68}, {"图书馆守夜人", "法学院", 107, 62}}
	if kind == "foodie" {
		return [][]any{{"齐园干饭王", "经济学院", 126, 91}, {"快乐碳水脑袋", "管理学院", 112, 86}, {"青岛蓝鲸", "信息学院", 98, 80}, {"一勺辣椒油", "哲社学院", 86, 74}, {"欣园排队中", "控制学院", 79, 69}, {"把子肉研究员", "文学院", 71, 65}, {"今天喝粥吗", "公卫学院", 66, 58}}, nil
	}
	return critics, nil
}

func (s *Store) CreateUser(_ context.Context, user model.User, privacy model.Privacy) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.users {
		if strings.EqualFold(existing.Username, user.Username) {
			return model.User{}, repository.ErrConflict
		}
	}
	user.ID = s.nextUser
	s.nextUser++
	s.users[user.ID] = user
	s.privacy[user.ID] = privacy
	return user, nil
}
func (s *Store) FindUserByUsername(_ context.Context, username string) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, user := range s.users {
		if strings.EqualFold(user.Username, username) {
			return user, nil
		}
	}
	return model.User{}, repository.ErrNotFound
}
func (s *Store) GetUser(_ context.Context, id int64) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return user, nil
}
func (s *Store) UpdateUser(_ context.Context, user model.User) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[user.ID]; !ok {
		return model.User{}, repository.ErrNotFound
	}
	s.users[user.ID] = user
	return user, nil
}
func (s *Store) UpdatePassword(_ context.Context, id int64, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[id]
	if !ok {
		return repository.ErrNotFound
	}
	user.PasswordHash = hash
	s.users[id] = user
	return nil
}
func (s *Store) GetMe(_ context.Context, id int64) (model.Me, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return model.Me{}, repository.ErrNotFound
	}
	return model.Me{Profile: model.PublicProfile{Nickname: user.Nickname, Avatar: user.Avatar, College: user.College, Major: user.Major, Grade: user.Grade, Bio: user.Bio}, Privacy: s.privacy[id], Stats: model.UserStats{Posts: 18, Reviews: 36, Likes: 428, Following: 12}, Notifications: 3, Role: user.Role}, nil
}
func (s *Store) UpdatePrivacy(_ context.Context, id int64, privacy model.Privacy) (model.Privacy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return model.Privacy{}, repository.ErrNotFound
	}
	s.privacy[id] = privacy
	return privacy, nil
}
func (s *Store) CreateSession(_ context.Context, token string, userID int64, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = session{userID: userID, expiresAt: expiresAt}
	return nil
}
func (s *Store) ResolveSession(_ context.Context, token string, now time.Time) (int64, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.sessions[token]
	return value.userID, ok && now.Before(value.expiresAt), nil
}
func (s *Store) DeleteSession(_ context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return nil
}
func (s *Store) DeleteUserSessions(_ context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, value := range s.sessions {
		if value.userID == userID {
			delete(s.sessions, token)
		}
	}
	return nil
}

func (s *Store) CreateReport(_ context.Context, report model.Report) (model.Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	report.ID = int64(len(s.reports) + 1)
	report.CreatedAt = time.Now()
	s.reports = append(s.reports, report)
	return report, nil
}
func (s *Store) ListReports(_ context.Context, status string) ([]model.Report, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []model.Report{}
	for _, r := range s.reports {
		if status == "" || r.Status == status {
			out = append(out, r)
		}
	}
	return out, nil
}
func (s *Store) ListPendingReviews(_ context.Context) ([]model.Review, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []model.Review{}
	for _, list := range s.reviews {
		for _, r := range list {
			if r.ReviewState == "pending" {
				out = append(out, r)
			}
		}
	}
	return out, nil
}
func (s *Store) ListPendingNominations(_ context.Context) ([]model.Nomination, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []model.Nomination{}
	for _, n := range s.nominations {
		if n.Status == "pending" {
			out = append(out, n)
		}
	}
	return out, nil
}
func (s *Store) ModerateReview(_ context.Context, adminID, id int64, status, semester, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for objectID, list := range s.reviews {
		for i := range list {
			if list[i].ID == id {
				list[i].ReviewState = status
				s.reviews[objectID] = list
				s.actions = append(s.actions, model.ModerationAction{AdminID: adminID, TargetType: "review", TargetID: id, Action: status, Reason: reason, CreatedAt: time.Now()})
				return nil
			}
		}
	}
	return repository.ErrNotFound
}
func (s *Store) ModerateNomination(_ context.Context, adminID, id int64, status string, merged *int64, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.nominations[id]
	if !ok {
		return repository.ErrNotFound
	}
	n.Status = status
	s.nominations[id] = n
	s.actions = append(s.actions, model.ModerationAction{AdminID: adminID, TargetType: "nomination", TargetID: id, Action: status, Reason: reason, CreatedAt: time.Now()})
	return nil
}
func (s *Store) ModerateReport(_ context.Context, adminID, id int64, status, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.reports {
		if s.reports[i].ID == id {
			s.reports[i].Status = status
			s.actions = append(s.actions, model.ModerationAction{AdminID: adminID, TargetType: "report", TargetID: id, Action: status, Reason: reason, CreatedAt: time.Now()})
			return nil
		}
	}
	return repository.ErrNotFound
}
func (s *Store) ModerateTarget(_ context.Context, adminID int64, targetType string, targetID int64, action, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.actions = append(s.actions, model.ModerationAction{AdminID: adminID, TargetType: targetType, TargetID: targetID, Action: action, Reason: reason, CreatedAt: time.Now()})
	return nil
}
func (s *Store) ListModerationActions(_ context.Context) ([]model.ModerationAction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.ModerationAction(nil), s.actions...), nil
}
