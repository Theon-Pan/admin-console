package main

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestBindQuery(t *testing.T) {
	values := url.Values{
		"UserID": {"42"}, "DeptID": {"0"}, "Username": {""}, "IsAdmin": {"false"},
	}
	var filter UserQuery
	if err := bindQuery(values, &filter); err != nil {
		t.Fatal(err)
	}
	if filter.UserID == nil || *filter.UserID != 42 ||
		filter.DeptID == nil || *filter.DeptID != 0 ||
		filter.Username == nil || *filter.Username != "" ||
		filter.IsAdmin == nil || *filter.IsAdmin ||
		filter.Email != nil || filter.Status != nil {
		t.Fatalf("unexpected filter: %+v", filter)
	}
}

func TestBindQueryRejectsInvalidInput(t *testing.T) {
	for _, query := range []string{
		"user_id=42", "Username=a&Username=b", "DeptID=abc",
		"DeptID=9223372036854775808", "IsAdmin=maybe", "UserID=",
	} {
		t.Run(query, func(t *testing.T) {
			values, err := url.ParseQuery(query)
			if err != nil {
				t.Fatal(err)
			}
			var filter UserQuery
			if err := bindQuery(values, &filter); err == nil {
				t.Fatal("expected binding error")
			}
		})
	}
}

func TestBuildUserQuery(t *testing.T) {
	username, admin, deptID := "' OR true --", false, int64(0)
	query, args := buildUserQuery(UserQuery{Username: &username, IsAdmin: &admin, DeptID: &deptID})
	want := `SELECT user_id, dept_id, username, email, is_admin, status FROM sys_users WHERE "dept_id" = $1 AND "username" = $2 AND "is_admin" = $3 ORDER BY user_id LIMIT 100`
	if query != want || !reflect.DeepEqual(args, []any{deptID, username, admin}) {
		t.Fatalf("unexpected query %q with args %#v", query, args)
	}
}

func TestBuildUserQueryMapsAllTaggedFields(t *testing.T) {
	var filter UserQuery
	if err := bindQuery(url.Values{
		"UserID": {"42"}, "DeptID": {"7"}, "Username": {"Alice"},
		"Email": {"alice@example.com"}, "IsAdmin": {"true"}, "Status": {"0"},
	}, &filter); err != nil {
		t.Fatal(err)
	}
	query, args := buildUserQuery(filter)
	want := `SELECT user_id, dept_id, username, email, is_admin, status FROM sys_users WHERE "user_id" = $1 AND "dept_id" = $2 AND "username" = $3 AND "email" = $4 AND "is_admin" = $5 AND "status" = $6 ORDER BY user_id LIMIT 100`
	wantArgs := []any{int64(42), int64(7), "Alice", "alice@example.com", true, "0"}
	if query != want || !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("unexpected query %q with args %#v", query, args)
	}
}

func TestBuildUserQueryWithoutFilters(t *testing.T) {
	query, args := buildUserQuery(UserQuery{})
	if strings.Contains(query, "WHERE") || len(args) != 0 || !strings.HasSuffix(query, "LIMIT 100") {
		t.Fatalf("unexpected query %q with args %#v", query, args)
	}
}
