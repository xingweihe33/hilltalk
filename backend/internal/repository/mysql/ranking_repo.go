package mysql

import "context"

func (s *Store) Ranking(ctx context.Context, kind, period string) ([][]any, error) {
	countColumn := "reviews"
	if kind == "foodie" {
		countColumn = "food_reviews"
	}
	if period == "semester" {
		if kind == "foodie" {
			countColumn = "semester_food_reviews"
		} else {
			countColumn = "semester_reviews"
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.nickname,u.college,st.`+countColumn+`,st.quality_index FROM user_stats st JOIN users u ON u.id=st.user_id WHERE u.status='active' AND u.is_demo=FALSE AND st.`+countColumn+`>0 ORDER BY st.`+countColumn+` DESC,st.quality_index DESC,u.id LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := [][]any{}
	for rows.Next() {
		var nickname, college string
		var count, index int
		if err := rows.Scan(&nickname, &college, &count, &index); err != nil {
			return nil, err
		}
		items = append(items, []any{nickname, college, count, index})
	}
	return items, rows.Err()
}
