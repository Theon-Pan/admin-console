package storage

import (
	"reflect"
	"testing"
	"time"
)

func TestBuildWHEREClause(t *testing.T) {
	type filter struct {
		Ignored string
		Skipped *string `postgres:"-"`
		UserID  *int64  `postgres:"user_id"`
		Name    *string `postgres:"username"`
		Active  *bool   `postgres:"is_admin"`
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
			filter: struct{}{},
		},
		{
			name:   "nil fields",
			filter: filter{},
		},
		{
			name:   "ignored fields",
			filter: filter{Ignored: "ignored", Skipped: &name},
		},
		{
			name:   "single field",
			filter: filter{UserID: &id},
			want:   ` WHERE "user_id" = $1`,
			args:   []any{id},
		},
		{
			name:   "consecutive placeholders skip nil fields",
			filter: filter{Name: &name, Active: &active},
			want:   ` WHERE "username" = $1 AND "is_admin" = $2`,
			args:   []any{name, false},
		},
		{
			name:   "explicit zero values",
			filter: filter{UserID: &zero, Name: &empty, Active: &active},
			want:   ` WHERE "user_id" = $1 AND "username" = $2 AND "is_admin" = $3`,
			args:   []any{int64(0), "", false},
		},
		{
			name: "quoted identifier",
			filter: struct {
				Name *string `postgres:"display\"name"`
			}{Name: &name},
			want: ` WHERE "display""name" = $1`,
			args: []any{name},
		},
		{
			name: "parameterized value",
			filter: func() filter {
				input := "' OR true --"
				return filter{Name: &input}
			}(),
			want: ` WHERE "username" = $1`,
			args: []any{"' OR true --"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, args, err := BuildWHEREClause(tt.filter)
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
			filter: struct {
				At *time.Time `postgres:"last_login_at"`
			}{At: &start},
			want: ` WHERE "last_login_at" = $1`,
			args: []any{start},
		},
		{
			name: "greater than or equal",
			filter: struct {
				From *time.Time `postgres:"last_login_at>="`
			}{From: &start},
			want: ` WHERE "last_login_at" >= $1`,
			args: []any{start},
		},
		{
			name: "greater than",
			filter: struct {
				From *time.Time `postgres:"last_login_at>"`
			}{From: &start},
			want: ` WHERE "last_login_at" > $1`,
			args: []any{start},
		},
		{
			name: "less than or equal",
			filter: struct {
				Until *time.Time `postgres:"last_login_at<="`
			}{Until: &end},
			want: ` WHERE "last_login_at" <= $1`,
			args: []any{end},
		},
		{
			name: "less than",
			filter: struct {
				Until *time.Time `postgres:"last_login_at<"`
			}{Until: &end},
			want: ` WHERE "last_login_at" < $1`,
			args: []any{end},
		},
		{
			name: "day range with whitespace",
			filter: struct {
				From  *time.Time `postgres:" last_login_at >= "`
				Until *time.Time `postgres:" last_login_at < "`
			}{From: &start, Until: &end},
			want: ` WHERE "last_login_at" >= $1 AND "last_login_at" < $2`,
			args: []any{start, end},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, args, err := BuildWHEREClause(tt.filter)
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
