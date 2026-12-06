package main

import "testing"

func TestValidateInput(t *testing.T) {
	if err := validateInput("admin@example.com", "secret123", "Admin", "admin"); err != nil {
		t.Fatalf("expected valid input, got %v", err)
	}
	if err := validateInput("inst@example.com", "secret123", "Dosen", "instructor"); err != nil {
		t.Fatalf("expected valid instructor input, got %v", err)
	}

	cases := []struct {
		name     string
		email    string
		password string
		fullName string
		role     string
	}{
		{"empty email", "", "secret123", "Admin", "admin"},
		{"invalid email", "not-an-email", "secret123", "Admin", "admin"},
		{"short password", "admin@example.com", "short", "Admin", "admin"},
		{"empty name", "admin@example.com", "secret123", "   ", "admin"},
		{"invalid role", "admin@example.com", "secret123", "Admin", "superadmin"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateInput(tc.email, tc.password, tc.fullName, tc.role); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
