package mysql

import (
	"context"
	"database/sql"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/repository"
	"strings"
)

func (s *Store) ListPosts(ctx context.Context, query, channel string, userID int64) ([]model.Post, error) {
	where := []string{"p.status='published'"}
	args := []any{userID}
	if channel != "" && channel != "全部" {
		where = append(where, "p.channel=?")
		args = append(args, channel)
	}
	if strings.TrimSpace(query) != "" {
		term := "%" + strings.TrimSpace(query) + "%"
		where = append(where, "(p.title LIKE ? OR p.content LIKE ? OR EXISTS(SELECT 1 FROM post_tags pt WHERE pt.post_id=p.id AND pt.tag LIKE ?))")
		args = append(args, term, term, term)
	}
	statement := `SELECT p.id,p.is_official,p.is_demo,p.channel,p.title,p.content,u.nickname,p.like_count,p.comment_count,EXISTS(SELECT 1 FROM post_likes pl WHERE pl.post_id=p.id AND pl.user_id=?),p.image_url,p.created_at FROM posts p JOIN users u ON u.id=p.author_id WHERE ` + strings.Join(where, " AND ") + ` ORDER BY p.is_official DESC,p.created_at DESC LIMIT 100`
	rows, err := s.db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []model.Post{}
	for rows.Next() {
		var p model.Post
		if err := rows.Scan(&p.ID, &p.Official, &p.Demo, &p.Channel, &p.Title, &p.Content, &p.Author, &p.Likes, &p.Comments, &p.Liked, &p.Image, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Excerpt = excerpt(p.Content)
		p.Time = relativeTime(p.CreatedAt)
		p.Tags, err = s.postTags(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) GetPost(ctx context.Context, id, userID int64) (model.Post, error) {
	var p model.Post
	err := s.db.QueryRowContext(ctx, `SELECT p.id,p.is_official,p.is_demo,p.channel,p.title,p.content,u.nickname,p.like_count,p.comment_count,EXISTS(SELECT 1 FROM post_likes pl WHERE pl.post_id=p.id AND pl.user_id=?),p.image_url,p.created_at FROM posts p JOIN users u ON u.id=p.author_id WHERE p.id=? AND p.status='published'`, userID, id).Scan(&p.ID, &p.Official, &p.Demo, &p.Channel, &p.Title, &p.Content, &p.Author, &p.Likes, &p.Comments, &p.Liked, &p.Image, &p.CreatedAt)
	if err != nil {
		return model.Post{}, mapError(err)
	}
	p.Excerpt = excerpt(p.Content)
	p.Time = relativeTime(p.CreatedAt)
	p.Tags, err = s.postTags(ctx, id)
	return p, err
}

func (s *Store) CreatePost(ctx context.Context, p model.Post) (model.Post, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Post{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO posts(author_id,channel,title,content,image_url,is_official,status,created_at) VALUES(?,?,?,?,?,?, 'published',?)`, p.AuthorID, p.Channel, p.Title, p.Content, p.Image, p.Official, p.CreatedAt)
	if err != nil {
		return model.Post{}, mapError(err)
	}
	p.ID, err = result.LastInsertId()
	if err != nil {
		return model.Post{}, err
	}
	for _, tag := range p.Tags {
		if _, err = tx.ExecContext(ctx, `INSERT INTO post_tags(post_id,tag) VALUES(?,?)`, p.ID, tag); err != nil {
			return model.Post{}, mapError(err)
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_stats SET posts=posts+1,semester_posts=semester_posts+1 WHERE user_id=?`, p.AuthorID); err != nil {
		return model.Post{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.Post{}, err
	}
	return s.GetPost(ctx, p.ID, p.AuthorID)
}

func (s *Store) TogglePostLike(ctx context.Context, postID, userID int64) (model.Post, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Post{}, err
	}
	defer tx.Rollback()
	var authorID int64
	if err = tx.QueryRowContext(ctx, `SELECT author_id FROM posts WHERE id=? AND status='published' FOR UPDATE`, postID).Scan(&authorID); err != nil {
		return model.Post{}, mapError(err)
	}
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM post_likes WHERE post_id=? AND user_id=?`, postID, userID).Scan(&exists)
	liked := false
	delta := -1
	if err == sql.ErrNoRows {
		liked = true
		delta = 1
		_, err = tx.ExecContext(ctx, `INSERT INTO post_likes(post_id,user_id) VALUES(?,?)`, postID, userID)
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `DELETE FROM post_likes WHERE post_id=? AND user_id=?`, postID, userID)
	}
	if err != nil {
		return model.Post{}, mapError(err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE posts SET like_count=GREATEST(0,like_count+?) WHERE id=?`, delta, postID); err != nil {
		return model.Post{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_stats SET likes_received=GREATEST(0,likes_received+?) WHERE user_id=?`, delta, authorID); err != nil {
		return model.Post{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.Post{}, err
	}
	p, err := s.GetPost(ctx, postID, userID)
	p.Liked = liked
	return p, err
}

func (s *Store) ListComments(ctx context.Context, postID int64) ([]model.Comment, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM posts WHERE id=? AND status='published'`, postID).Scan(&exists); err != nil {
		return nil, mapError(err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.post_id,u.nickname,c.content,c.like_count,c.created_at FROM comments c JOIN users u ON u.id=c.author_id WHERE c.post_id=? AND c.status='published' ORDER BY c.created_at`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Comment{}
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.Author, &c.Content, &c.Likes, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) CreateComment(ctx context.Context, c model.Comment) (model.Comment, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Comment{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO comments(post_id,author_id,content,status,created_at) SELECT ?,?,?, 'published',? FROM posts WHERE id=? AND status='published'`, c.PostID, c.AuthorID, c.Content, c.CreatedAt, c.PostID)
	if err != nil {
		return model.Comment{}, mapError(err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return model.Comment{}, repository.ErrNotFound
	}
	c.ID, err = result.LastInsertId()
	if err != nil {
		return model.Comment{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE posts SET comment_count=comment_count+1 WHERE id=?`, c.PostID); err != nil {
		return model.Comment{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.Comment{}, err
	}
	return c, nil
}

func (s *Store) postTags(ctx context.Context, id int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tag FROM post_tags WHERE post_id=? ORDER BY tag`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := []string{}
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}
func excerpt(content string) string {
	r := []rune(content)
	if len(r) > 100 {
		return string(r[:100])
	}
	return content
}
