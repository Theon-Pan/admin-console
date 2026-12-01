package api

import (
	"admin-console/internal/model"
	"admin-console/internal/storage"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"testing"
)

type departmentConnector struct {
	rows [][]driver.Value
}

func (c departmentConnector) Connect(context.Context) (driver.Conn, error) {
	return &departmentConn{rows: c.rows}, nil
}

func (c departmentConnector) Driver() driver.Driver { return departmentDriver{} }

type departmentDriver struct{}

func (departmentDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("use connector")
}

type departmentConn struct {
	rows [][]driver.Value
}

func (*departmentConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported")
}
func (*departmentConn) Close() error { return nil }
func (*departmentConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions not supported")
}
func (c *departmentConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &departmentRows{rows: c.rows}, nil
}

type departmentRows struct {
	rows [][]driver.Value
}

func (*departmentRows) Columns() []string {
	return []string{"id", "dept_id", "parent_id", "ancestors", "dept_name", "order_num", "leader", "phone", "email", "status", "del_flag", "create_by", "create_time", "update_by", "update_time"}
}
func (*departmentRows) Close() error { return nil }
func (r *departmentRows) Next(dest []driver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	copy(dest, r.rows[0])
	r.rows = r.rows[1:]
	return nil
}

func TestGetDepartmentsTreeReturnsArray(t *testing.T) {
	row := func(id, parentID int64) []driver.Value {
		return []driver.Value{id, id, parentID, nil, "Department", int64(0), nil, nil, nil, "0", false, "admin", nil, nil, nil}
	}
	for _, tt := range []struct {
		name     string
		rows     [][]driver.Value
		rootIDs  []int64
		childIDs []int64
	}{
		{name: "one root with child", rows: [][]driver.Value{row(1, 0), row(2, 1)}, rootIDs: []int64{1}, childIDs: []int64{2}},
		{name: "multiple roots", rows: [][]driver.Value{row(1, 0), row(2, 0)}, rootIDs: []int64{1, 2}},
		{name: "no matching roots", rows: [][]driver.Value{row(1, 99)}, rootIDs: []int64{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := sql.OpenDB(departmentConnector{rows: tt.rows})
			defer db.Close()
			h := handler{store: storage.NewStorage(db, nil)}
			recorder := httptest.NewRecorder()
			h.getDepartmentsTree(recorder, httptest.NewRequest("GET", "/api/system/user/deptTree", nil))

			var result struct {
				Code int                            `json:"code"`
				Data model.DepartmentTreeSelectList `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatalf("expected data array, got %s: %v", recorder.Body.String(), err)
			}
			if result.Code != 200 || result.Data == nil || len(result.Data) != len(tt.rootIDs) {
				t.Fatalf("unexpected response: %s", recorder.Body.String())
			}
			for i, id := range tt.rootIDs {
				if result.Data[i].ID != id {
					t.Fatalf("unexpected root %d: %s", i, recorder.Body.String())
				}
			}
			if tt.childIDs != nil {
				children := result.Data[0].Children
				if len(children) != len(tt.childIDs) || children[0].ID != tt.childIDs[0] {
					t.Fatalf("unexpected children: %s", recorder.Body.String())
				}
			}
		})
	}
}
