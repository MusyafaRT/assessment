// seed.go - CLI untuk membuat atau memperbarui akun pengguna (default: admin).
//
// Pemakaian:
//
//	go run ./cmd/seed -env local -email admin@example.com -password 'secret123' -name 'Admin'
//
// Flag -email, -password, -name juga dapat diisi lewat env:
// BE_ADMIN_EMAIL, BE_ADMIN_PASSWORD, BE_ADMIN_NAME.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"assessment/backend/internal/config"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	env := flag.String("env", "development", "Environment aplikasi (development, staging, production, atau local untuk .env)")
	dsnOverride := flag.String("dsn", "", "Override connection string (default: dibangun dari BE_DATABASE_*)")
	emailFlag := flag.String("email", "", "Email pengguna (fallback: BE_ADMIN_EMAIL)")
	passwordFlag := flag.String("password", "", "Password pengguna minimal 8 karakter (fallback: BE_ADMIN_PASSWORD)")
	nameFlag := flag.String("name", "", "Nama lengkap pengguna (fallback: BE_ADMIN_NAME, default: Admin)")
	roleFlag := flag.String("role", "admin", "Role pengguna: admin, instructor, atau student")
	flag.Parse()

	cfg, err := config.Load(*env)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	email := firstNonEmpty(*emailFlag, os.Getenv("BE_ADMIN_EMAIL"))
	password := firstNonEmpty(*passwordFlag, os.Getenv("BE_ADMIN_PASSWORD"))
	fullName := firstNonEmpty(*nameFlag, os.Getenv("BE_ADMIN_NAME"), "Admin")
	role := strings.TrimSpace(*roleFlag)

	if err := validateInput(email, password, fullName, role); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	dsn := cfg.DSN()
	if *dsnOverride != "" {
		dsn = *dsnOverride
	}

	if err := run(context.Background(), dsn, strings.TrimSpace(email), password, strings.TrimSpace(fullName), role); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func validateInput(email, password, fullName, role string) error {
	e := strings.TrimSpace(email)
	if e == "" || !strings.Contains(e, "@") {
		return fmt.Errorf("email tidak valid atau kosong (isi -email atau BE_ADMIN_EMAIL)")
	}
	if len(password) < 8 {
		return fmt.Errorf("password minimal 8 karakter (isi -password atau BE_ADMIN_PASSWORD)")
	}
	if strings.TrimSpace(fullName) == "" {
		return fmt.Errorf("nama lengkap tidak boleh kosong")
	}
	switch role {
	case "admin", "instructor", "student":
	default:
		return fmt.Errorf("role tidak valid %q (harus admin, instructor, atau student)", role)
	}
	return nil
}

func run(ctx context.Context, dsn, email, password, fullName, role string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer conn.Close(ctx)

	var id, resEmail, resName, resRole string
	var isActive bool

	err = conn.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, full_name, role, is_active)
		VALUES ($1, $2, $3, $4::user_role, TRUE)
		ON CONFLICT (email) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
			full_name     = EXCLUDED.full_name,
			role          = EXCLUDED.role,
			is_active     = TRUE,
			updated_at    = now()
		RETURNING id::text, email, full_name, role::text, is_active`,
		email, string(hash), fullName, role,
	).Scan(&id, &resEmail, &resName, &resRole, &isActive)
	if err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}

	fmt.Printf("Akun berhasil disimpan:\n  id:        %s\n  email:     %s\n  full_name: %s\n  role:      %s\n  is_active: %v\n",
		id, resEmail, resName, resRole, isActive)
	return nil
}
