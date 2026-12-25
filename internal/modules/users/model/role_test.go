package model

import "testing"

func TestRoleValid(t *testing.T) {
	cases := []struct {
		role  Role
		valid bool
	}{
		{RoleCustomer, true},
		{RoleDriver, true},
		{RoleOwner, true},
		{Role("admin"), false},
		{Role(""), false},
	}
	for _, tc := range cases {
		if got := tc.role.Valid(); got != tc.valid {
			t.Fatalf("role %q Valid()=%v want %v", tc.role, got, tc.valid)
		}
	}
}
