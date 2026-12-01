package storage // import "admin-console/internal/storage"
import (
	"admin-console/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"

	pg "github.com/lib/pq"
)

func (s *Storage) GetAllAvailableMenusContext(ctx context.Context) (model.Menus, error) {
	menuList := make(model.Menus, 0)

	query := `
		SELECT
			id,
			menu_id,
			menu_name,
			parent_id,
			order_num,
			path,
			component,
			query,
			route_name,
			is_frame,
			is_cache,
			menu_type,
			visible,
			status,
			perms,
			icon,
			create_by,
			create_at,
			update_by,
			update_at,
			remark
		FROM
			sys_menu
		WHERE menu_type in ('M', 'C') and status = '0'
		ORDER BY parent_id, order_num
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return menuList, err
	}
	defer rows.Close()

	for rows.Next() {
		var menu model.Menu

		err = rows.Scan(
			&menu.ID,
			&menu.MenuID,
			&menu.MenuName,
			&menu.ParentID,
			&menu.OrderNum,
			&menu.Path,
			&menu.Component,
			&menu.Query,
			&menu.RouteName,
			&menu.IsFrame,
			&menu.IsCache,
			&menu.MenuType,
			&menu.Visible,
			&menu.Status,
			&menu.Perms,
			&menu.Icon,
			&menu.CreateBy,
			&menu.CreateAt,
			&menu.UpdateBy,
			&menu.UpdateAt,
			&menu.Remark,
		)

		if err != nil {
			return model.Menus{}, err
		}

		menuList = append(menuList, &menu)
	}

	if err = rows.Err(); err != nil {
		return model.Menus{}, err
	}

	return menuList, nil
}

func (s *Storage) GetMenuListByMenuIDsContext(ctx context.Context, menuIDs []int64) (model.Menus, error) {
	menuList := make(model.Menus, 0)

	query := `
		SELECT
			id,
			menu_id,
			menu_name,
			parent_id,
			order_num,
			path,
			component,
			query,
			route_name,
			is_frame,
			is_cache,
			menu_type,
			visible,
			status,
			perms,
			icon,
			create_by,
			create_at,
			update_by,
			update_at,
			remark
		FROM
			sys_menu
		WHERE menu_type in ('M', 'C') and status = '0' and menu_id = ANY($1::bigint[])
		ORDER BY parent_id, order_num
	`
	rows, err := s.db.QueryContext(ctx, query, pg.Array(menuIDs))
	if err != nil {
		return menuList, err
	}
	defer rows.Close()

	for rows.Next() {
		var menu model.Menu

		err = rows.Scan(
			&menu.ID,
			&menu.MenuID,
			&menu.MenuName,
			&menu.ParentID,
			&menu.OrderNum,
			&menu.Path,
			&menu.Component,
			&menu.Query,
			&menu.RouteName,
			&menu.IsFrame,
			&menu.IsCache,
			&menu.MenuType,
			&menu.Visible,
			&menu.Status,
			&menu.Perms,
			&menu.Icon,
			&menu.CreateBy,
			&menu.CreateAt,
			&menu.UpdateBy,
			&menu.UpdateAt,
			&menu.Remark,
		)

		if err != nil {
			return model.Menus{}, err
		}

		menuList = append(menuList, &menu)
	}

	if err = rows.Err(); err != nil {
		return model.Menus{}, err
	}

	return menuList, nil
}

func (s *Storage) GetMenuByMenuIDContext(ctx context.Context, menuID int64) (*model.Menu, error) {
	query := `
		SELECT
			id,
			menu_id,
			menu_name,
			parent_id,
			order_num,
			path,
			component,
			query,
			route_name,
			is_frame,
			is_cache,
			menu_type,
			visible,
			status,
			perms,
			icon,
			create_by,
			create_at,
			update_by,
			update_at,
			remark
		FROM
			sys_menu
		WHERE menu_type in ('M', 'C') and status = '0' and menu_id = $1
	`
	return s.fetchMenuContext(ctx, query, menuID)
}

func (s *Storage) fetchMenuContext(ctx context.Context, query string, args ...any) (*model.Menu, error) {
	var menu model.Menu
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&menu.ID,
		&menu.MenuID,
		&menu.MenuName,
		&menu.ParentID,
		&menu.OrderNum,
		&menu.Path,
		&menu.Component,
		&menu.Query,
		&menu.RouteName,
		&menu.IsFrame,
		&menu.IsCache,
		&menu.MenuType,
		&menu.Visible,
		&menu.Status,
		&menu.Perms,
		&menu.Icon,
		&menu.CreateBy,
		&menu.CreateAt,
		&menu.UpdateBy,
		&menu.UpdateAt,
		&menu.Remark,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf(`store: unable to fetch menu: %v`, err)
	}

	return &menu, nil
}
