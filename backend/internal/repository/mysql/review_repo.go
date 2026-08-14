package mysql

import (
	"context"
	"encoding/json"
	"hilltalk/backend/internal/model"
	"strings"
)

func (s *Store) ListReviewObjects(ctx context.Context, kind, query string) ([]model.ReviewObject, error) {
	where := []string{"status='active'"}
	args := []any{}
	if kind != "" {
		where = append(where, "object_type=?")
		args = append(args, kind)
	}
	if strings.TrimSpace(query) != "" {
		term := "%" + strings.TrimSpace(query) + "%"
		where = append(where, "(canonical_name LIKE ? OR display_subtitle LIKE ?)")
		args = append(args, term, term)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,object_type,canonical_name,display_subtitle,score,review_count,is_demo FROM review_objects WHERE `+strings.Join(where, " AND ")+` ORDER BY id LIMIT 100`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.ReviewObject{}
	for rows.Next() {
		var item model.ReviewObject
		if err := rows.Scan(&item.ID, &item.Type, &item.Name, &item.Sub, &item.Score, &item.Count, &item.Demo); err != nil {
			return nil, err
		}
		item.Badges, err = s.reviewBadges(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		item.Metrics, err = s.reviewMetrics(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetReviewObject(ctx context.Context, id int64) (model.ReviewObject, error) {
	var item model.ReviewObject
	err := s.db.QueryRowContext(ctx, `SELECT id,object_type,canonical_name,display_subtitle,score,review_count,is_demo FROM review_objects WHERE id=? AND status='active'`, id).Scan(&item.ID, &item.Type, &item.Name, &item.Sub, &item.Score, &item.Count, &item.Demo)
	if err != nil {
		return model.ReviewObject{}, mapError(err)
	}
	item.Badges, err = s.reviewBadges(ctx, id)
	if err != nil {
		return model.ReviewObject{}, err
	}
	item.Metrics, err = s.reviewMetrics(ctx, id)
	return item, err
}

func (s *Store) CreateReview(ctx context.Context, r model.Review) (model.Review, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Review{}, err
	}
	defer tx.Rollback()
	var exists int
	if err = tx.QueryRowContext(ctx, `SELECT 1 FROM review_objects WHERE id=? AND status='active'`, r.ObjectID).Scan(&exists); err != nil {
		return model.Review{}, mapError(err)
	}
	images, _ := json.Marshal(r.Images)
	result, err := tx.ExecContext(ctx, `INSERT INTO reviews(object_id,author_id,score,content,image_urls,is_valid,status,semester,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, r.ObjectID, r.AuthorID, r.Score, r.Content, images, r.Valid, r.ReviewState, r.Semester, r.CreatedAt)
	if err != nil {
		return model.Review{}, mapError(err)
	}
	r.ID, err = result.LastInsertId()
	if err != nil {
		return model.Review{}, err
	}
	for name, score := range r.Metrics {
		if _, err = tx.ExecContext(ctx, `INSERT INTO review_metrics(review_id,metric_name,score) VALUES(?,?,?)`, r.ID, name, score); err != nil {
			return model.Review{}, mapError(err)
		}
	}
	if err = tx.Commit(); err != nil {
		return model.Review{}, err
	}
	return r, nil
}

func (s *Store) CreateNomination(ctx context.Context, n model.Nomination) (model.Nomination, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO nominations(nominator_id,object_type,proposed_name,details,normalized_name,status,created_at) VALUES(?,?,?,?,?,?,?)`, n.UserID, n.Type, n.Title, n.Content, strings.ToLower(strings.TrimSpace(n.Title)), n.Status, n.CreatedAt)
	if err != nil {
		return model.Nomination{}, mapError(err)
	}
	n.ID, err = result.LastInsertId()
	return n, err
}

func (s *Store) reviewBadges(ctx context.Context, id int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT badge FROM review_object_badges WHERE object_id=? ORDER BY badge`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		items = append(items, value)
	}
	return items, rows.Err()
}
func (s *Store) reviewMetrics(ctx context.Context, id int64) (map[string]float64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT metric_name,score FROM review_object_metrics WHERE object_id=? ORDER BY metric_name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := map[string]float64{}
	for rows.Next() {
		var name string
		var value float64
		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}
		items[name] = value
	}
	return items, rows.Err()
}
