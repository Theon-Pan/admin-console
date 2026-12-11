package storage // import "admin-console/internal/storage"
import (
	"admin-console/internal/model"
	"context"
	"log/slog"
	"time"
)

type PostQueryCriterion struct {
	PostCode  *string    `QSP_name:"postCode" db_name:"post_code ~~*"`
	PostName  *string    `QSP_name:"postName" db_name:"post_name ~~*"`
	Status    *string    `QSP_name:"status" db_name:"status"`
	BeginDate *time.Time `QSP_name:"beginDate" db_name:"create_time >="`
	EndDate   *time.Time `QSP_name:"endDate" db_name:"create_time <="`
}

func (s *Storage) PostsByCriterionsContext(ctx context.Context, queryCriterion *PostQueryCriterion, page, pageSize uint) (model.Posts, error) {
	postList := make(model.Posts, 0)

	selectClause := `
		SELECT
			id,
			post_id,
			post_code,
			post_name,
			post_sort,
			status,
			create_by,
			create_time,
			update_by,
			update_time,
			remark
		FROM
			sys_posts
	`

	orderClause := ` ORDER BY post_id `
	criterion := any(queryCriterion)
	query, args, err := BuildQuery(selectClause, &criterion, &page, &pageSize, orderClause)
	if err != nil {
		return postList, nil
	}

	rows, err := s.db.QueryContext(ctx, *query, args...)
	if err != nil {
		slog.Error("store: unable to query posts",
			slog.String("sql statement", *query),
			slog.Any("error", err),
		)
		return postList, nil
	}
	slog.Debug("Query post list",
		slog.String("sql statement", *query),
	)

	defer rows.Close()

	for rows.Next() {
		var post model.Post

		err = rows.Scan(
			&post.ID,
			&post.PostID,
			&post.PostCode,
			&post.PostName,
			&post.PostSort,
			&post.Status,
			&post.CreateBy,
			&post.CreateTime,
			&post.UpdateBy,
			&post.UpdateTime,
			&post.Remark,
		)

		if err != nil {
			return model.Posts{}, err
		}

		postList = append(postList, &post)
	}

	if err = rows.Err(); err != nil {
		return model.Posts{}, err
	}

	return postList, nil
}
