package model

import (
	"encoding/json"
	"testing"
)

func TestRoleJSONProperties(t *testing.T) {
	properties := []string{
		"roleId", "roleName", "roleKey", "roleSort", "dataScope",
		"menuCheckStrictly", "deptCheckStrictly", "status", "delFlag",
		"createBy", "createTime", "updateBy", "updateTime", "remark",
	}
	for _, tt := range []struct {
		name  string
		value any
		hasID bool
	}{
		{"role", Role{}, true},
		{"creation", RoleCreationRequest{}, false},
		{"modification", RoleModificationRequest{}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			expectedCount := len(properties)
			if tt.hasID {
				expectedCount++
				if _, ok := fields["id"]; !ok {
					t.Error("missing id")
				}
			}
			if len(fields) != expectedCount {
				t.Errorf("got %d properties, want %d", len(fields), expectedCount)
			}
			for _, name := range properties {
				if _, ok := fields[name]; !ok {
					t.Errorf("missing property %q", name)
				}
			}
		})
	}
}
