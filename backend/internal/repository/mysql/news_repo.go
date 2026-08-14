package mysql

import (
	"context"
	"hilltalk/backend/internal/model"
	"strings"
)

func (s *Store) ListNews(ctx context.Context, category, query string) ([]model.News, error) {
	where := []string{"1=1"}
	args := []any{}
	if category != "" && category != "全部" {
		where = append(where, "category=?")
		args = append(args, category)
	}
	if strings.TrimSpace(query) != "" {
		term := "%" + strings.TrimSpace(query) + "%"
		where = append(where, "(title LIKE ? OR summary LIKE ?)")
		args = append(args, term, term)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,category,title,source,DATE_FORMAT(published_at,'%m-%d'),is_hot,summary,source_url,published_at,is_demo FROM news WHERE `+strings.Join(where, " AND ")+` ORDER BY published_at DESC LIMIT 100`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.News{}
	for rows.Next() {
		var item model.News
		if err := rows.Scan(&item.ID, &item.Type, &item.Title, &item.Source, &item.Date, &item.Hot, &item.Summary, &item.URL, &item.CreatedAt, &item.Demo); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (s *Store) GetNews(ctx context.Context, id int64) (model.News, error) {
	var item model.News
	err := s.db.QueryRowContext(ctx, `SELECT id,category,title,source,DATE_FORMAT(published_at,'%m-%d'),is_hot,summary,source_url,published_at,is_demo FROM news WHERE id=?`, id).Scan(&item.ID, &item.Type, &item.Title, &item.Source, &item.Date, &item.Hot, &item.Summary, &item.URL, &item.CreatedAt, &item.Demo)
	return item, mapError(err)
}
