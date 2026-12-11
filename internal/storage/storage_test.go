package storage

import (
	"reflect"
	"testing"
	"time"
)

func TestBuildQueryPagination(t *testing.T) {
	deptID := int64(100)
	criterion := any(&struct {
		DeptID *int64 `db_column:"dept_id"`
	}{DeptID: &deptID})
	pageOne, pageThree, pageSize, zero := uint(1), uint(3), uint(20), uint(0)

	for _, tt := range []struct {
		name      string
		criterion *any
		page      *uint
		pageSize  *uint
		wantQuery string
		wantArgs  []any
	}{
		{
			name:      "first page with criterion",
			criterion: &criterion,
			page:      &pageOne,
			pageSize:  &pageSize,
			wantQuery: `SELECT * FROM sys_users WHERE "dept_id" = $1 ORDER BY user_id LIMIT $2 OFFSET $3 `,
			wantArgs:  []any{deptID, int64(20), int64(0)},
		},
		{
			name:      "later page without criterion",
			page:      &pageThree,
			pageSize:  &pageSize,
			wantQuery: `SELECT * FROM sys_users ORDER BY user_id LIMIT $1 OFFSET $2 `,
			wantArgs:  []any{int64(20), int64(40)},
		},
		{
			name:      "zero page disables pagination",
			criterion: &criterion,
			page:      &zero,
			pageSize:  &pageSize,
			wantQuery: `SELECT * FROM sys_users WHERE "dept_id" = $1 ORDER BY user_id`,
			wantArgs:  []any{deptID},
		},
		{
			name:      "missing page size disables pagination",
			page:      &pageOne,
			wantQuery: `SELECT * FROM sys_users ORDER BY user_id`,
			wantArgs:  []any{},
		},
		{
			name:      "zero page size disables pagination",
			page:      &pageOne,
			pageSize:  &zero,
			wantQuery: `SELECT * FROM sys_users ORDER BY user_id`,
			wantArgs:  []any{},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := BuildQuery("SELECT * FROM sys_users", tt.criterion, tt.page, tt.pageSize, " ORDER BY user_id")
			if err != nil {
				t.Fatal(err)
			}
			if query == nil || *query != tt.wantQuery {
				t.Errorf("query = %v, want %q", query, tt.wantQuery)
			}
			if !reflect.DeepEqual(args, tt.wantArgs) {
				t.Errorf("args = %#v, want %#v", args, tt.wantArgs)
			}
		})
	}
}

func TestBuildQueryPaginationOverflow(t *testing.T) {
	max := ^uint(0)
	if uint64(max) <= uint64(^uint64(0)>>1) {
		t.Skip("uint is too small to overflow PostgreSQL bigint")
	}
	for _, tt := range []struct {
		name     string
		page     uint
		pageSize uint
	}{
		{name: "limit", page: 1, pageSize: max},
		{name: "offset", page: max, pageSize: 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := BuildQuery("SELECT * FROM sys_users", nil, &tt.page, &tt.pageSize, "")
			if err == nil || query != nil || args != nil {
				t.Fatalf("got query %v, args %#v, error %v; want pagination overflow error", query, args, err)
			}
		})
	}
}

func TestBuildWHEREClause(t *testing.T) {
	type filter struct {
		Ignored string
		Skipped *string `db_column:"-"`
		UserID  *int64  `db_column:"user_id"`
		Name    *string `db_column:"username"`
		Active  *bool   `db_column:"is_admin"`
	}
	id, zero := int64(42), int64(0)
	name, empty, active := "Alice", "", false

	for _, tt := range []struct {
		name   string
		filter any
		want   string
		args   []any
	}{
		{
			name:   "empty struct",
			filter: &struct{}{},
		},
		{
			name:   "nil fields",
			filter: &filter{},
		},
		{
			name:   "ignored fields",
			filter: &filter{Ignored: "ignored", Skipped: &name},
		},
		{
			name: "legacy postgres tag is ignored",
			filter: &struct {
				Name *string `postgres:"username"`
			}{Name: &name},
		},
		{
			name:   "single field",
			filter: &filter{UserID: &id},
			want:   ` WHERE "user_id" = $1`,
			args:   []any{id},
		},
		{
			name:   "consecutive placeholders skip nil fields",
			filter: &filter{Name: &name, Active: &active},
			want:   ` WHERE "username" = $1 AND "is_admin" = $2`,
			args:   []any{name, false},
		},
		{
			name:   "explicit zero values",
			filter: &filter{UserID: &zero, Name: &empty, Active: &active},
			want:   ` WHERE "user_id" = $1 AND "username" = $2 AND "is_admin" = $3`,
			args:   []any{int64(0), "", false},
		},
		{
			name: "quoted identifier",
			filter: &struct {
				Name *string `db_column:"display\"name"`
			}{Name: &name},
			want: ` WHERE "display""name" = $1`,
			args: []any{name},
		},
		{
			name: "parameterized value",
			filter: func() *filter {
				input := "' OR true --"
				return &filter{Name: &input}
			}(),
			want: ` WHERE "username" = $1`,
			args: []any{"' OR true --"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, args, err := BuildWHEREClause(tt.filter, true)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("clause = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(args, tt.args) {
				t.Errorf("args = %#v, want %#v", args, tt.args)
			}
		})
	}
}

func TestBuildWHEREClauseInvalidFilter(t *testing.T) {
	type filter struct{}
	var nilFilter *filter
	number := 1
	ptr := &filter{}
	for _, tt := range []struct {
		name   string
		filter any
	}{
		{"nil", nil},
		{"nil struct pointer", nilFilter},
		{"struct value", filter{}},
		{"non-struct value", number},
		{"pointer to non-struct", &number},
		{"pointer to pointer", &ptr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clause, args, err := BuildWHEREClause(tt.filter, true)
			if err == nil {
				t.Fatal("expected an error")
			}
			if clause != "" || args != nil {
				t.Errorf("got clause %q and args %#v, want empty results", clause, args)
			}
		})
	}
}

func TestBuildWHEREClauseWithoutKeyword(t *testing.T) {
	name := "Alice"
	active := false
	type filter struct {
		Name   *string `db_column:"username"`
		Active *bool   `db_column:"is_admin"`
	}
	for _, tt := range []struct {
		name   string
		filter *filter
		want   string
		args   []any
	}{
		{name: "empty", filter: &filter{}},
		{name: "single condition", filter: &filter{Name: &name}, want: ` AND"username" = $1`, args: []any{name}},
		{name: "multiple conditions", filter: &filter{Name: &name, Active: &active}, want: ` AND"username" = $1 AND "is_admin" = $2`, args: []any{name, false}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clause, args, err := BuildWHEREClause(tt.filter, false)
			if err != nil {
				t.Fatal(err)
			}
			if clause != tt.want {
				t.Errorf("clause = %q, want %q", clause, tt.want)
			}
			if !reflect.DeepEqual(args, tt.args) {
				t.Errorf("args = %#v, want %#v", args, tt.args)
			}
		})
	}
}

func TestBuildWHEREClauseLike(t *testing.T) {
	name, empty := "Alice", ""
	unsafe := "' OR true --"
	for _, tt := range []struct {
		name   string
		filter any
		want   string
		args   []any
	}{
		{
			name: "LIKE operator",
			filter: &struct {
				Name *string `db_column:"username ~~"`
			}{Name: &name},
			want: ` WHERE "username" ~~ $1`,
			args: []any{"%Alice%"},
		},
		{
			name: "ILIKE operator and whitespace",
			filter: &struct {
				Name *string `db_column:" username ~~* "`
			}{Name: &name},
			want: ` WHERE "username" ~~* $1`,
			args: []any{"%Alice%"},
		},
		{
			name: "LIKE with empty value",
			filter: &struct {
				Name *string `db_column:"username~~"`
			}{Name: &empty},
			want: ` WHERE "username" ~~ $1`,
			args: []any{"%%"},
		},
		{
			name: "omitted like filter",
			filter: &struct {
				Name *string `db_column:"username ~~*"`
			}{},
		},
		{
			name: "equality and parameterized pattern",
			filter: &struct {
				Status *string `db_column:"status"`
				Name   *string `db_column:"username ~~*"`
			}{Status: &name, Name: &unsafe},
			want: ` WHERE "status" = $1 AND "username" ~~* $2`,
			args: []any{"Alice", "%' OR true --%"},
		},
		{
			name: "column name ending in like",
			filter: &struct {
				Dislike *string `db_column:"dislike"`
			}{Dislike: &name},
			want: ` WHERE "dislike" = $1`,
			args: []any{"Alice"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, args, err := BuildWHEREClause(tt.filter, true)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("clause = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(args, tt.args) {
				t.Errorf("args = %#v, want %#v", args, tt.args)
			}
		})
	}
}

func TestBuildWHEREClauseTime(t *testing.T) {
	start := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)

	for _, tt := range []struct {
		name   string
		filter any
		want   string
		args   []any
	}{
		{
			name: "equality",
			filter: &struct {
				At *time.Time `db_column:"last_login_at"`
			}{At: &start},
			want: ` WHERE "last_login_at" = $1`,
			args: []any{start},
		},
		{
			name: "greater than or equal",
			filter: &struct {
				From *time.Time `db_column:"last_login_at>="`
			}{From: &start},
			want: ` WHERE "last_login_at" >= $1`,
			args: []any{start},
		},
		{
			name: "greater than",
			filter: &struct {
				From *time.Time `db_column:"last_login_at>"`
			}{From: &start},
			want: ` WHERE "last_login_at" > $1`,
			args: []any{start},
		},
		{
			name: "less than or equal",
			filter: &struct {
				Until *time.Time `db_column:"last_login_at<="`
			}{Until: &end},
			want: ` WHERE "last_login_at" <= $1`,
			args: []any{end},
		},
		{
			name: "less than",
			filter: &struct {
				Until *time.Time `db_column:"last_login_at<"`
			}{Until: &end},
			want: ` WHERE "last_login_at" < $1`,
			args: []any{end},
		},
		{
			name: "day range with whitespace",
			filter: &struct {
				From  *time.Time `db_column:" last_login_at >= "`
				Until *time.Time `db_column:" last_login_at < "`
			}{From: &start, Until: &end},
			want: ` WHERE "last_login_at" >= $1 AND "last_login_at" < $2`,
			args: []any{start, end},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, args, err := BuildWHEREClause(tt.filter, true)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("clause = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(args, tt.args) {
				t.Errorf("args = %#v, want %#v", args, tt.args)
			}
		})
	}
}
