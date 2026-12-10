package request

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBindQuery(t *testing.T) {
	type filter struct {
		Name     *string    `QSP_name:"userName"`
		Int8     *int8      `QSP_name:"int8"`
		Int16    *int16     `QSP_name:"int16"`
		Int32    *int32     `QSP_name:"int32"`
		Int64    *int64     `QSP_name:"userId"`
		Active   *bool      `QSP_name:"active"`
		At       *time.Time `QSP_name:"date"`
		Absent   *string    `QSP_name:"absent"`
		Empty    *string    `QSP_name:"empty"`
		Ignored  *string
		Disabled *string `QSP_name:"-"`
	}

	old := "old"
	got := filter{Absent: &old, Ignored: &old}
	values := url.Values{
		"userName": {"Alice", "Bob"},
		"int8":     {"-128"},
		"int16":    {"32767"},
		"int32":    {"-2147483648"},
		"userId":   {"9223372036854775807"},
		"active":   {"false"},
		"date":     {"2026-12-02"},
		"empty":    {""},
		"Ignored":  {"ignored"},
		"-":        {"ignored"},
		"unknown":  {"ignored"},
	}
	if err := BindQuery(values, &got); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	if got.Name == nil || *got.Name != "Alice" ||
		got.Int8 == nil || *got.Int8 != -128 ||
		got.Int16 == nil || *got.Int16 != 32767 ||
		got.Int32 == nil || *got.Int32 != -2147483648 ||
		got.Int64 == nil || *got.Int64 != 9223372036854775807 ||
		got.Active == nil || *got.Active ||
		got.At == nil || !got.At.Equal(date) ||
		got.Absent != nil || got.Empty != nil || got.Ignored != nil || got.Disabled != nil {
		t.Fatalf("unexpected filter: %+v", got)
	}

	var trueFilter filter
	if err := BindQuery(url.Values{"active": {"true"}}, &trueFilter); err != nil {
		t.Fatal(err)
	}
	if trueFilter.Active == nil || !*trueFilter.Active {
		t.Fatalf("unexpected boolean: %v", trueFilter.Active)
	}
}

func TestBindQueryInvalidDestination(t *testing.T) {
	var nilFilter *struct{}
	number := 1
	for _, tt := range []struct {
		name        string
		destination any
	}{
		{"nil", nil},
		{"nil pointer", nilFilter},
		{"struct value", struct{}{}},
		{"pointer to non-struct", &number},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := BindQuery(nil, tt.destination); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestBindQueryErrorsLeaveDestinationUnchanged(t *testing.T) {
	type filter struct {
		Name    *string    `QSP_name:"name"`
		Int8    *int8      `QSP_name:"int8"`
		Int16   *int16     `QSP_name:"int16"`
		Int32   *int32     `QSP_name:"int32"`
		Int64   *int64     `QSP_name:"int64"`
		Active  *bool      `QSP_name:"active"`
		At      *time.Time `QSP_name:"date"`
		Other   *struct{}  `QSP_name:"other"`
		Count   *int       `QSP_name:"count"`
		NonPtr  string     `QSP_name:"nonPtr"`
		private *string    `QSP_name:"private"`
	}
	for _, tt := range []struct {
		name, key, value, wantError string
	}{
		{"invalid int8", "int8", "128", "Int8"},
		{"invalid int16", "int16", "32768", "Int16"},
		{"invalid int32", "int32", "2147483648", "Int32"},
		{"invalid int64", "int64", "9223372036854775808", "Int64"},
		{"invalid boolean", "active", "maybe", "Active"},
		{"invalid date", "date", "2026-02-30", "At"},
		{"timestamp instead of date", "date", "2026-12-02T19:19:03Z", "At"},
		{"unsupported struct", "other", "value", "Other"},
		{"unsupported type", "count", "1", "Count"},
		{"non-pointer field", "nonPtr", "value", "NonPtr"},
		{"unexported field", "private", "value", "private"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			old := "old"
			got := filter{Name: &old}
			before := got
			err := BindQuery(url.Values{"name": {"new"}, tt.key: {tt.value}}, &got)
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, want an error mentioning %q", err, tt.wantError)
			}
			if !reflect.DeepEqual(got, before) {
				t.Fatalf("destination changed on error: got %+v, want %+v", got, before)
			}
		})
	}
}
