package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"hilltalk/backend/internal/model"
	"hilltalk/backend/internal/repository"
	"strings"
	"time"
)

func (s *Store) CreateReport(ctx context.Context, r model.Report) (model.Report, error) {
	var table string
	switch r.TargetType {
	case "post":
		table = "posts"
	case "comment":
		table = "comments"
	case "review":
		table = "reviews"
	case "user":
		table = "users"
	default:
		return model.Report{}, repository.ErrNotFound
	}
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM `+table+` WHERE id=?`, r.TargetID).Scan(&exists); err != nil {
		return model.Report{}, mapError(err)
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO reports(reporter_id,target_type,target_id,reason,details,status) VALUES(?,?,?,?,?,'pending')`, r.ReporterID, r.TargetType, r.TargetID, r.Reason, r.Details)
	if err != nil {
		return model.Report{}, mapError(err)
	}
	r.ID, err = result.LastInsertId()
	r.Status = "pending"
	r.CreatedAt = time.Now()
	return r, err
}

func (s *Store) ListReports(ctx context.Context, status string) ([]model.Report, error) {
	query := `SELECT r.id,r.reporter_id,u.nickname,r.target_type,r.target_id,r.reason,r.details,r.status,r.handled_by,r.created_at FROM reports r JOIN users u ON u.id=r.reporter_id`
	args := []any{}
	if status != "" {
		query += ` WHERE r.status=?`
		args = append(args, status)
	}
	query += ` ORDER BY r.created_at DESC LIMIT 200`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Report{}
	for rows.Next() {
		var r model.Report
		var handled sql.NullInt64
		if err = rows.Scan(&r.ID, &r.ReporterID, &r.Reporter, &r.TargetType, &r.TargetID, &r.Reason, &r.Details, &r.Status, &handled, &r.CreatedAt); err != nil {
			return nil, err
		}
		if handled.Valid {
			r.HandledBy = &handled.Int64
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListPendingReviews(ctx context.Context) ([]model.Review, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,r.object_id,u.nickname,r.author_id,r.score,r.content,r.image_urls,r.like_count,r.is_valid,r.status,r.created_at FROM reviews r JOIN users u ON u.id=r.author_id WHERE r.status='pending' ORDER BY r.created_at LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Review{}
	for rows.Next() {
		var r model.Review
		var images []byte
		if err = rows.Scan(&r.ID, &r.ObjectID, &r.Author, &r.AuthorID, &r.Score, &r.Content, &images, &r.Likes, &r.Valid, &r.ReviewState, &r.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(images, &r.Images)
		r.Metrics = map[string]float64{}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListPendingNominations(ctx context.Context) ([]model.Nomination, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,object_type,proposed_name,details,status,nominator_id,created_at FROM nominations WHERE status='pending' ORDER BY created_at LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Nomination{}
	for rows.Next() {
		var n model.Nomination
		if err = rows.Scan(&n.ID, &n.Type, &n.Title, &n.Content, &n.Status, &n.UserID, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) ModerateReview(ctx context.Context, adminID, reviewID int64, status, semester, reason string) error {
	if status != "approved" && status != "rejected" && status != "folded" && status != "deleted" {
		return repository.ErrConflict
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var objectID, authorID int64
	var previous string
	if err = tx.QueryRowContext(ctx, `SELECT object_id,author_id,status FROM reviews WHERE id=? FOR UPDATE`, reviewID).Scan(&objectID, &authorID, &previous); err != nil {
		return mapError(err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE reviews SET status=?,is_valid=(?='approved') WHERE id=?`, status, status, reviewID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE review_objects SET score=COALESCE((SELECT ROUND(AVG(score),1) FROM reviews WHERE object_id=? AND status='approved'),0),review_count=(SELECT COUNT(*) FROM reviews WHERE object_id=? AND status='approved') WHERE id=?`, objectID, objectID, objectID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM review_object_metrics WHERE object_id=? AND EXISTS(SELECT 1 FROM reviews WHERE object_id=? AND status='approved')`, objectID, objectID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO review_object_metrics(object_id,metric_name,score) SELECT ?,rm.metric_name,ROUND(AVG(rm.score),1) FROM review_metrics rm JOIN reviews r ON r.id=rm.review_id WHERE r.object_id=? AND r.status='approved' GROUP BY rm.metric_name ON DUPLICATE KEY UPDATE score=VALUES(score)`, objectID, objectID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_stats st SET reviews=(SELECT COUNT(*) FROM reviews r WHERE r.author_id=? AND r.status='approved'),food_reviews=(SELECT COUNT(*) FROM reviews r JOIN review_objects o ON o.id=r.object_id WHERE r.author_id=? AND r.status='approved' AND o.object_type='food'),semester_reviews=(SELECT COUNT(*) FROM reviews r WHERE r.author_id=? AND r.status='approved' AND r.semester=?),semester_food_reviews=(SELECT COUNT(*) FROM reviews r JOIN review_objects o ON o.id=r.object_id WHERE r.author_id=? AND r.status='approved' AND r.semester=? AND o.object_type='food') WHERE st.user_id=?`, authorID, authorID, authorID, semester, authorID, semester, authorID); err != nil {
		return err
	}
	if err = insertModerationAction(ctx, tx, adminID, "review", reviewID, status, reason); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ModerateNomination(ctx context.Context, adminID, id int64, status string, merged *int64, reason string) error {
	if status != "approved" && status != "rejected" && status != "duplicate" {
		return repository.ErrConflict
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var kind, title, current string
	if err = tx.QueryRowContext(ctx, `SELECT object_type,proposed_name,status FROM nominations WHERE id=? FOR UPDATE`, id).Scan(&kind, &title, &current); err != nil {
		return mapError(err)
	}
	var objectID any
	if status == "approved" {
		result, e := tx.ExecContext(ctx, `INSERT INTO review_objects(object_type,canonical_name,display_subtitle,status,source) VALUES(?,?,?,'active','nomination')`, kind, strings.TrimSpace(title), "用户提名")
		if e != nil {
			return mapError(e)
		}
		created, e := result.LastInsertId()
		if e != nil {
			return e
		}
		objectID = created
	} else if status == "duplicate" {
		if merged == nil {
			return repository.ErrConflict
		}
		objectID = *merged
	}
	if _, err = tx.ExecContext(ctx, `UPDATE nominations SET status=?,merged_object_id=? WHERE id=?`, status, objectID, id); err != nil {
		return err
	}
	if err = insertModerationAction(ctx, tx, adminID, "nomination", id, status, reason); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ModerateReport(ctx context.Context, adminID, id int64, status, reason string) error {
	if status != "resolved" && status != "dismissed" {
		return repository.ErrConflict
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE reports SET status=?,handled_by=? WHERE id=? AND status='pending'`, status, adminID, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return repository.ErrNotFound
	}
	if err = insertModerationAction(ctx, tx, adminID, "report", id, status, reason); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ModerateTarget(ctx context.Context, adminID int64, targetType string, targetID int64, action, reason string) error {
	var statement string
	switch targetType {
	case "post":
		if action != "published" && action != "folded" && action != "deleted" {
			return repository.ErrConflict
		}
		statement = `UPDATE posts SET status=? WHERE id=?`
	case "comment":
		if action != "published" && action != "folded" && action != "deleted" {
			return repository.ErrConflict
		}
		statement = `UPDATE comments SET status=? WHERE id=?`
	case "user":
		if action != "active" && action != "muted" && action != "banned" {
			return repository.ErrConflict
		}
		statement = `UPDATE users SET status=? WHERE id=?`
	default:
		return repository.ErrNotFound
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, statement, action, targetID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return repository.ErrNotFound
	}
	if err = insertModerationAction(ctx, tx, adminID, targetType, targetID, action, reason); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListModerationActions(ctx context.Context) ([]model.ModerationAction, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,admin_id,target_type,target_id,action,reason,created_at FROM moderation_actions ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ModerationAction{}
	for rows.Next() {
		var a model.ModerationAction
		if err = rows.Scan(&a.ID, &a.AdminID, &a.TargetType, &a.TargetID, &a.Action, &a.Reason, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func insertModerationAction(ctx context.Context, tx *sql.Tx, adminID int64, targetType string, targetID int64, action, reason string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO moderation_actions(admin_id,target_type,target_id,action,reason) VALUES(?,?,?,?,?)`, adminID, targetType, targetID, action, strings.TrimSpace(reason))
	return err
}
