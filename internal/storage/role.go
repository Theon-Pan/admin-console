package storage // import "admin-console/internal/storage"
import (
	"admin-console/internal/model"
	"context"
	"log/slog"
	"time"
)

type RoleQueryCriterion struct {
	RoleId    *int64     `QSP_name:"roleid" db_column:"role_id"`
	RoleName  *string    `QSP_name:"rolename" db_column:"role_name ~~*"`
	Status    *string    `QSP_name:"status" db_column:"status"`
	RoleKey   *string    `QSP_name:"rolekey" db_column:"role_key ~~*"`
	BeginDate *time.Time `QSP_name:"begindate" db_column:"create_time >="`
	EndDate   *time.Time `QSP_name:"enddate" db_column:"create_time <="`
}

func (s *Storage) RolesByCriterionsContext(ctx context.Context, queryCriterion *RoleQueryCriterion, page, pageSize uint) (model.Roles, error) {
	roleList := make(model.Roles, 0)

	selectClause := `
		SELECT
			id,
			role_id,
			role_name,
			role_key,
			role_sort,
			data_scope,
			menu_check_strictly,
			dept_check_strictly,
			status,
			del_flag,
			create_by,
			create_time,
			update_by,
			update_time,
			remark
		FROM
			sys_roles
		WHERE
			del_flag = false
	`

	criterion := any(queryCriterion)
	orderClause := " ORDER BY role_id "
	query, args, err := BuildQuery(selectClause, &criterion, &page, &pageSize, orderClause)
	if err != nil {
		return roleList, err
	}

	rows, err := s.db.QueryContext(ctx, *query, args...)
	if err != nil {
		slog.Error("store: unable to query users",
			slog.String("sql statement", *query),
			slog.Any("error", err),
		)
		return roleList, err
	}

	slog.Debug("Query role list",
		slog.String("sql statement", *query),
	)
	defer rows.Close()

	for rows.Next() {
		var role model.Role

		err = rows.Scan(
			&role.ID,
			&role.RoleID,
			&role.RoleName,
			&role.RoleKey,
			&role.RoleSort,
			&role.DataScope,
			&role.MenuCheckStrictly,
			&role.DeptCheckStrictly,
			&role.Status,
			&role.DelFlag,
			&role.CreateBy,
			&role.CreateTime,
			&role.UpdateBy,
			&role.UpdateTime,
			&role.Remark,
		)

		if err != nil {
			return roleList, err
		}

		roleList = append(roleList, &role)
	}

	if rows.Err(); err != nil {
		return roleList, nil
	}

	return roleList, nil
}
