package request

import (
	"net/url"
	"testing"
	"time"
)

func TestBindQueryBoolAndTime(t *testing.T) {
	for _, boolean := range []string{"true", "false"} {
		t.Run(boolean, func(t *testing.T) {
			var filter struct {
				Active *bool
				At     *time.Time
				Name   *string
				ID     *int64
				Absent *bool
			}
			timestamp := "2026-12-02T19:19:03.123+08:00"
			values := url.Values{
				"Active": {boolean}, "At": {timestamp}, "Name": {"Alice"}, "ID": {"42"},
			}
			// Encode and parse to verify that the timezone's '+' survives URL encoding.
			decoded, err := url.ParseQuery(values.Encode())
			if err != nil {
				t.Fatal(err)
			}
			if err := BindQuery(decoded, &filter); err != nil {
				t.Fatal(err)
			}
			if filter.Active == nil || *filter.Active != (boolean == "true") {
				t.Fatalf("unexpected boolean: %v", filter.Active)
			}
			want := time.Date(2026, 12, 2, 19, 19, 3, 123000000, time.FixedZone("", 8*60*60))
			if filter.At == nil || !filter.At.Equal(want) {
				t.Fatalf("unexpected time: %v", filter.At)
			}
			if filter.Name == nil || *filter.Name != "Alice" || filter.ID == nil || *filter.ID != 42 || filter.Absent != nil {
				t.Fatalf("unexpected filter: %+v", filter)
			}
		})
	}
}

func TestBindQueryRejectsInvalidBoolAndTime(t *testing.T) {
	for _, tt := range []struct {
		name, field, value string
	}{
		{name: "invalid boolean", field: "Active", value: "maybe"},
		{name: "empty boolean", field: "Active", value: ""},
		{name: "invalid timestamp", field: "At", value: "not-a-time"},
		{name: "missing timezone", field: "At", value: "2026-12-02T19:19:03"},
		{name: "unrelated struct", field: "Other", value: "anything"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			active := true
			filter := struct {
				Active *bool
				At     *time.Time
				Other  *struct{}
			}{Active: &active}
			err := BindQuery(url.Values{tt.field: {tt.value}}, &filter)
			if err == nil {
				t.Fatal("expected an error")
			}
			if filter.Active != &active || !*filter.Active || filter.At != nil || filter.Other != nil {
				t.Fatal("failed binding changed the destination")
			}
		})
	}
}
