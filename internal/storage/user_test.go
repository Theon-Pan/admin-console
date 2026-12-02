package storage

import (
	"admin-console/internal/model"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"
)

type userConnector struct {
	values []driver.Value
}

func (c userConnector) Connect(context.Context) (driver.Conn, error) {
	return &userConn{values: c.values}, nil
}

func (userConnector) Driver() driver.Driver { return userDriver{} }

type userDriver struct{}

func (userDriver) Open(string) (driver.Conn, error) { return nil, errors.New("use connector") }

type userConn struct {
	values []driver.Value
}

func (*userConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported")
}
func (*userConn) Close() error              { return nil }
func (*userConn) Begin() (driver.Tx, error) { return userTx{}, nil }

func (c *userConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	upperQuery := strings.ToUpper(query)
	projection := strings.SplitN(upperQuery, "FROM", 2)[0]
	if strings.Contains(upperQuery, "RETURNING") {
		projection = strings.SplitN(upperQuery, "RETURNING", 2)[1]
	}
	for _, column := range []string{"DEPT_ID", "USER_TYPE", "SEX", "AVATAR", "STATUS", "DEL_FLAG"} {
		if !strings.Contains(projection, column) {
			return nil, errors.New("missing user column " + column)
		}
	}
	values := append([]driver.Value(nil), c.values...)
	if values[len(values)-6] == nil && strings.Contains(projection, "COALESCE(DEPT_ID, 0)") {
		values[len(values)-6] = int64(0)
	}
	if values[len(values)-1] == nil && strings.Contains(projection, "COALESCE(DEL_FLAG, FALSE)") {
		values[len(values)-1] = false
	}
	return &userRows{values: values}, nil
}

type userTx struct{}

func (userTx) Commit() error   { return nil }
func (userTx) Rollback() error { return nil }

type userRows struct {
	values []driver.Value
}

func (r *userRows) Columns() []string { return make([]string, len(r.values)) }
func (*userRows) Close() error        { return nil }
func (r *userRows) Next(dest []driver.Value) error {
	if r.values == nil {
		return io.EOF
	}
	copy(dest, r.values)
	r.values = nil
	return nil
}

func TestUserResultsIncludeNewFields(t *testing.T) {
	for _, tt := range []struct {
		name     string
		create   bool
		byName   bool
		nullable bool
	}{
		{name: "by ID"},
		{name: "by username", byName: true},
		{name: "create", create: true},
		{name: "nullable text fields", nullable: true},
		{name: "create with nullable fields", create: true, nullable: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := []driver.Value{int64(1), int64(42), "user", nil, nil, nil}
			if !tt.create {
				values = append(values, "hash")
			}
			values = append(values, false, nil, nil)
			if tt.nullable {
				values = append(values, nil, nil, nil, nil, nil, nil)
			} else {
				values = append(values, int64(7), "00", "1", "avatar.png", "0", true)
			}
			db := sql.OpenDB(userConnector{values: values})
			defer db.Close()
			store := &Storage{db: db}

			var user *model.User
			var err error
			switch {
			case tt.create:
				user, err = store.CreateUser(&model.UserCreationRequest{UserID: 42, Username: "user"})
			case tt.byName:
				user, err = store.UserByUsername("user")
			default:
				user, err = store.UserByID(42)
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.nullable {
				if user.DeptID != 0 || user.UserType != nil || user.Sex != nil || user.Avatar != nil || user.Status != nil || user.DelFlag {
					t.Fatalf("unexpected null fields: %+v", user)
				}
			} else if user.DeptID != 7 || user.UserType == nil || *user.UserType != "00" ||
				user.Sex == nil || *user.Sex != "1" || user.Avatar == nil || *user.Avatar != "avatar.png" ||
				user.Status == nil || *user.Status != "0" || !user.DelFlag {
				t.Fatalf("unexpected fields: %+v", user)
			}
		})
	}
}
