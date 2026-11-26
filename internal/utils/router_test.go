package utils

import (
	"testing"

	"admin-console/internal/model"
)

func TestGetRouterName(t *testing.T) {
	parentID := int64(1)
	menuType := "C"
	isFrame := false
	path := "fallback"
	empty := ""
	tests := []struct {
		name      string
		routeName *string
		path      *string
		want      string
	}{
		{name: "route name", routeName: strPtr("hELLO"), path: &path, want: "HELLO"},
		{name: "fallback path", routeName: &empty, path: &path, want: "Fallback"},
		{name: "unicode title case", routeName: strPtr("ǳABC"), want: "ǲABC"},
		{name: "no name", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			menu := model.Menu{ParentID: &parentID, MenuType: &menuType, IsFrame: &isFrame, RouteName: tt.routeName, Path: tt.path}
			if got := getRouterName(menu); got != tt.want {
				t.Fatalf("getRouterName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func strPtr(value string) *string {
	return &value
}
