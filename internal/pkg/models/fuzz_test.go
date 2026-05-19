package models

import "testing"

func FuzzValidateRole(f *testing.F) {
	for _, seed := range []string{"admin", "operator", "driver", "", "root", "ADMIN"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, role string) {
		err := ValidateRole(role)
		n := NormalizeRole(role)
		if n == RoleAdmin || n == RoleOperator || n == RoleDriver {
			if err != nil {
				t.Fatalf("valid role rejected: %q", role)
			}
		}
	})
}
