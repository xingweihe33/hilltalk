package mysql

import (
	"context"
	"database/sql"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/repository"
)

const userColumns = `id,username,password_hash,nickname,avatar_url,college,major,grade,bio,student_no_encrypted,cas_subject,role,is_demo,created_at`

type scanner interface{ Scan(...any) error }

func scanUser(row scanner) (model.User, error) {
	var user model.User
	var studentNo []byte
	var casSubject sql.NullString
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Nickname, &user.Avatar, &user.College, &user.Major, &user.Grade, &user.Bio, &studentNo, &casSubject, &user.Role, &user.Demo, &user.CreatedAt)
	if casSubject.Valid {
		user.CASSubject = &casSubject.String
	}
	return user, mapError(err)
}

func (s *Store) CreateUser(ctx context.Context, user model.User, privacy model.Privacy) (model.User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO users(username,password_hash,nickname,avatar_url,college,major,grade,bio) VALUES(?,?,?,?,?,?,?,?)`, user.Username, user.PasswordHash, user.Nickname, user.Avatar, user.College, user.Major, user.Grade, user.Bio)
	if err != nil {
		return model.User{}, mapError(err)
	}
	user.ID, err = result.LastInsertId()
	if err != nil {
		return model.User{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO user_privacy(user_id,show_college,show_major,show_grade) VALUES(?,?,?,?)`, user.ID, privacy.College, privacy.Major, privacy.Grade)
	if err != nil {
		return model.User{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO user_stats(user_id) VALUES(?)`, user.ID)
	if err != nil {
		return model.User{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.User{}, err
	}
	return s.GetUser(ctx, user.ID)
}

func (s *Store) FindUserByUsername(ctx context.Context, username string) (model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE username=? AND status='active'`, username))
}
func (s *Store) GetUser(ctx context.Context, id int64) (model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id=? AND status='active'`, id))
}

func (s *Store) UpdateUser(ctx context.Context, user model.User) (model.User, error) {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET nickname=?,avatar_url=?,college=?,major=?,grade=?,bio=? WHERE id=? AND status='active'`, user.Nickname, user.Avatar, user.College, user.Major, user.Grade, user.Bio, user.ID)
	if err != nil {
		return model.User{}, mapError(err)
	}
	return s.GetUser(ctx, user.ID)
}

func (s *Store) UpdatePassword(ctx context.Context, id int64, hash string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash=?,password_changed_at=NOW(3) WHERE id=? AND status='active'`, hash, id)
	if err != nil {
		return mapError(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (s *Store) GetMe(ctx context.Context, id int64) (model.Me, error) {
	var me model.Me
	err := s.db.QueryRowContext(ctx, `SELECT u.nickname,u.avatar_url,u.college,u.major,u.grade,u.bio,p.show_college,p.show_major,p.show_grade,st.posts,st.reviews,st.likes_received,st.following,0,u.role FROM users u JOIN user_privacy p ON p.user_id=u.id JOIN user_stats st ON st.user_id=u.id WHERE u.id=? AND u.status='active'`, id).Scan(&me.Profile.Nickname, &me.Profile.Avatar, &me.Profile.College, &me.Profile.Major, &me.Profile.Grade, &me.Profile.Bio, &me.Privacy.College, &me.Privacy.Major, &me.Privacy.Grade, &me.Stats.Posts, &me.Stats.Reviews, &me.Stats.Likes, &me.Stats.Following, &me.Notifications, &me.Role)
	return me, mapError(err)
}

func (s *Store) UpdatePrivacy(ctx context.Context, id int64, p model.Privacy) (model.Privacy, error) {
	_, err := s.db.ExecContext(ctx, `UPDATE user_privacy SET show_college=?,show_major=?,show_grade=? WHERE user_id=?`, p.College, p.Major, p.Grade, id)
	if err != nil {
		return model.Privacy{}, mapError(err)
	}
	return p, nil
}
