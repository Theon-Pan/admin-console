package storage // import "admin-console/internal/storage"
import (
	"admin-console/internal/model"
	"context"
	"fmt"
)

const (
	DEPARTMENTS_LEVEL_MAX_DEPTHS = 10
)

// Tree indexing and traversal updated by Copilot Fusion on 2026-11-30.
func buildDepartmentTreeSelect(departments model.Departments, level int, parentID int64) (model.DepartmentTreeSelectList, error) {
	if len(departments) <= 0 {
		return make(model.DepartmentTreeSelectList, 0), fmt.Errorf("No departments defined.")
	}

	departmentsByParent := make(map[int64]model.Departments)
	for _, department := range departments {
		departmentsByParent[department.ParentID] = append(departmentsByParent[department.ParentID], department)
	}

	var build func(int, int64) (model.DepartmentTreeSelectList, error)
	build = func(level int, parentID int64) (model.DepartmentTreeSelectList, error) {
		departmentTreeSelectList := make(model.DepartmentTreeSelectList, 0, len(departmentsByParent[parentID]))
		for _, department := range departmentsByParent[parentID] {
			if level >= DEPARTMENTS_LEVEL_MAX_DEPTHS {
				return departmentTreeSelectList, fmt.Errorf("Exceeding the max department level depths %d, or there is cyclic references. ", DEPARTMENTS_LEVEL_MAX_DEPTHS)
			}
			departmentName := fmt.Sprintf("Department-[%d]", department.DeptID)
			if department.DeptName != nil && *department.DeptName != "" {
				departmentName = *department.DeptName
			}
			children, err := build(level+1, department.DeptID)
			if err != nil {
				return nil, err
			}
			departmentTreeSelect := &model.DepartmentTreeSelect{
				ID:       department.DeptID,
				Label:    departmentName,
				Children: children,
			}
			departmentTreeSelectList = append(departmentTreeSelectList, departmentTreeSelect)
		}

		return departmentTreeSelectList, nil
	}

	return build(level, parentID)
}

func (s *Storage) GetAllAvailableDepartmentsContext(ctx context.Context) (model.Departments, error) {
	departmentsList := make(model.Departments, 0)

	query := `
		SELECT
			id,
			dept_id,
			parent_id,
			ancestors,
			dept_name,
			order_num,
			leader,
			phone,
			email,
			status,
			del_flag,
			create_by,
			create_time,
			update_by,
			update_time
		FROM
			sys_departments
		WHERE
			status = '0' and del_flag = false
		ORDER BY
			parent_id, order_num
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return departmentsList, err
	}
	defer rows.Close()

	for rows.Next() {
		var department model.Department

		err = rows.Scan(
			&department.ID,
			&department.DeptID,
			&department.ParentID,
			&department.Ancestors,
			&department.DeptName,
			&department.OrderNum,
			&department.Leader,
			&department.Phone,
			&department.Email,
			&department.Status,
			&department.DelFlag,
			&department.CreateBy,
			&department.CreateTime,
			&department.UpdateBy,
			&department.UpdateTime,
		)

		if err != nil {
			return departmentsList, err
		}

		departmentsList = append(departmentsList, &department)
	}

	if err = rows.Err(); err != nil {
		return departmentsList, err
	}

	return departmentsList, nil
}

func (s *Storage) GetDepartmentTreeSelectContext(ctx context.Context) (model.DepartmentTreeSelectList, error) {
	departmentsList, err := s.GetAllAvailableDepartmentsContext(ctx)
	if err != nil {
		return nil, err
	}

	return buildDepartmentTreeSelect(departmentsList, 0, 0)
}
