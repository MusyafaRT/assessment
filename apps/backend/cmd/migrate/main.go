// migrate.go - tool migrasi database sederhana (upgrade & downgrade).
//
// Format file di folder migrations/:
//
//	20261028120000_create_users.up.sql
//	20261028120000_create_users.down.sql
//
// Pemakaian:
//
//	# koneksi dibaca dari env BE_DATABASE_HOST/PORT/USER/PASSWORD/NAME
//	# (sama persis dengan yang dipakai app server), atau override lewat -dsn
//	go run ./cmd/migrate create create_users   # buat pasangan file up/down
//	go run ./cmd/migrate up                    # jalankan semua migrasi yang pending
//	go run ./cmd/migrate up 2                  # jalankan 2 migrasi saja
//	go run ./cmd/migrate down                  # rollback 1 migrasi terakhir
//	go run ./cmd/migrate down 3                # rollback 3 migrasi terakhir
//	go run ./cmd/migrate down all              # rollback semuanya
//	go run ./cmd/migrate status                # lihat status
//
// Flag opsional (harus sebelum command):
//
//	-dir  folder migrasi (default "migrations")
//	-dsn  override connection string (default: dibangun dari BE_DATABASE_*)
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"assessment/backend/internal/config"

	"github.com/jackc/pgx/v5"
)

// ID unik untuk advisory lock, supaya dua proses tidak migrasi bersamaan.
const advisoryLockID = 724871239

type migration struct {
	Version  int64
	Name     string
	UpFile   string
	DownFile string
}

var fileRe = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)

func main() {
	dir := flag.String("dir", "migrations", "folder file migrasi")
	dsnOverride := flag.String("dsn", "", "override connection string (default: dibangun dari BE_DATABASE_*)")
	flag.Usage = usage
	env := flag.String("env", "development", "Environment aplikasi (development, staging, production)")
	flag.Parse()


	args := flag.Args()
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}

	cfg, err := config.Load(*env)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	dsn := cfg.DSN()
	if *dsnOverride != "" {
		dsn = *dsnOverride
	}

	if err := run(*dir, dsn, args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/migrate [-dir DIR] [-dsn DSN] <command>")
	fmt.Fprintln(os.Stderr, "Commands: create <name> | up [n] | down [n|all] | status")
}

func run(dir, dsn string, args []string) error {
	cmd := args[0]

	// "create" tidak butuh koneksi database.
	if cmd == "create" {
		if len(args) < 2 {
			return fmt.Errorf("pakai: create <nama>")
		}
		return createFiles(dir, args[1])
	}

	migrations, err := loadMigrations(dir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	// Advisory lock berlaku per sesi, jadi pakai satu koneksi khusus.
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", advisoryLockID); err != nil {
		return fmt.Errorf("gagal ambil lock: %w", err)
	}
	defer conn.Exec(ctx, "SELECT pg_advisory_unlock($1)", advisoryLockID)

	if err := ensureTable(ctx, conn); err != nil {
		return err
	}

	switch cmd {
	case "up":
		limit := -1
		if len(args) > 1 {
			if limit, err = parseCount(args[1]); err != nil {
				return err
			}
		}
		return up(ctx, conn, migrations, limit)
	case "down":
		limit := 1
		if len(args) > 1 {
			if args[1] == "all" {
				limit = -1
			} else if limit, err = parseCount(args[1]); err != nil {
				return err
			}
		}
		return down(ctx, conn, migrations, limit)
	case "status":
		return status(ctx, conn, migrations)
	default:
		usage()
		return fmt.Errorf("command tidak dikenal: %q", cmd)
	}
}

func parseCount(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("jumlah harus angka >= 1, dapat %q", s)
	}
	return n, nil
}

// ---------- Memuat file migrasi ----------

func loadMigrations(dir string) ([]migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("baca folder %q: %w", dir, err)
	}

	byVersion := map[int64]*migration{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := fileRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		v, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("versi tidak valid di %s: %w", e.Name(), err)
		}
		mg, ok := byVersion[v]
		if !ok {
			mg = &migration{Version: v, Name: m[2]}
			byVersion[v] = mg
		} else if mg.Name != m[2] {
			return nil, fmt.Errorf("versi %d dipakai oleh dua nama berbeda: %q dan %q", v, mg.Name, m[2])
		}
		path := filepath.Join(dir, e.Name())
		if m[3] == "up" {
			mg.UpFile = path
		} else {
			mg.DownFile = path
		}
	}

	list := make([]migration, 0, len(byVersion))
	for _, mg := range byVersion {
		// Migrasi tanpa pasangan = bom waktu. Gagal lebih awal.
		if mg.UpFile == "" || mg.DownFile == "" {
			return nil, fmt.Errorf("migrasi %d_%s harus punya file .up.sql DAN .down.sql", mg.Version, mg.Name)
		}
		list = append(list, *mg)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Version < list[j].Version })
	return list, nil
}

// ---------- Tabel pencatat ----------

func ensureTable(ctx context.Context, conn *pgx.Conn) error {
	_, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    BIGINT PRIMARY KEY,
			name       TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	return err
}

// appliedVersions mengembalikan versi yang sudah dijalankan, urut naik.
func appliedVersions(ctx context.Context, conn *pgx.Conn) ([]int64, error) {
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []int64
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ---------- Upgrade ----------

func up(ctx context.Context, conn *pgx.Conn, all []migration, limit int) error {
	applied, err := appliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	done := toSet(applied)

	count := 0
	for _, m := range all {
		if done[m.Version] {
			continue
		}
		if limit > 0 && count >= limit {
			break
		}
		fmt.Printf("UP    %d_%s ... ", m.Version, m.Name)
		if err := apply(ctx, conn, m, true); err != nil {
			fmt.Println("GAGAL")
			return fmt.Errorf("%d_%s: %w", m.Version, m.Name, err)
		}
		fmt.Println("ok")
		count++
	}
	if count == 0 {
		fmt.Println("tidak ada migrasi pending")
	}
	return nil
}

// ---------- Downgrade ----------

func down(ctx context.Context, conn *pgx.Conn, all []migration, limit int) error {
	applied, err := appliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("tidak ada migrasi yang bisa di-rollback")
		return nil
	}

	byVersion := map[int64]migration{}
	for _, m := range all {
		byVersion[m.Version] = m
	}

	count := 0
	for _, v := range slices.Backward(applied) { // dari yang terbaru
		if limit > 0 && count >= limit {
			break
		}
		m, ok := byVersion[v]
		if !ok {
			return fmt.Errorf("versi %d tercatat di database tapi file-nya tidak ada", v)
		}
		fmt.Printf("DOWN  %d_%s ... ", m.Version, m.Name)
		if err := apply(ctx, conn, m, false); err != nil {
			fmt.Println("GAGAL")
			return fmt.Errorf("%d_%s: %w", m.Version, m.Name, err)
		}
		fmt.Println("ok")
		count++
	}
	return nil
}

// apply menjalankan satu migrasi + update schema_migrations dalam SATU transaksi.
// Kalau SQL gagal, tidak ada yang berubah (khusus Postgres, DDL bersifat transaksional).
func apply(ctx context.Context, conn *pgx.Conn, m migration, isUp bool) error {
	file := m.DownFile
	if isUp {
		file = m.UpFile
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	query := strings.TrimSpace(string(content))
	if query == "" {
		return fmt.Errorf("file %s kosong", file)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op kalau sudah commit

	if _, err := tx.Exec(ctx, query); err != nil {
		return err
	}

	if isUp {
		_, err = tx.Exec(ctx,
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", m.Version, m.Name)
	} else {
		_, err = tx.Exec(ctx,
			"DELETE FROM schema_migrations WHERE version = $1", m.Version)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---------- Status ----------

func status(ctx context.Context, conn *pgx.Conn, all []migration) error {
	rows, err := conn.Query(ctx, "SELECT version, applied_at FROM schema_migrations")
	if err != nil {
		return err
	}
	defer rows.Close()

	appliedAt := map[int64]time.Time{}
	for rows.Next() {
		var v int64
		var t time.Time
		if err := rows.Scan(&v, &t); err != nil {
			return err
		}
		appliedAt[v] = t
	}
	if err := rows.Err(); err != nil {
		return err
	}

	fmt.Printf("%-16s %-32s %s\n", "VERSION", "NAME", "STATUS")
	for _, m := range all {
		st := "pending"
		if t, ok := appliedAt[m.Version]; ok {
			st = "applied " + t.Local().Format("2006-01-02 15:04:05")
			delete(appliedAt, m.Version)
		}
		fmt.Printf("%-16d %-32s %s\n", m.Version, m.Name, st)
	}
	// Tercatat di DB tapi file hilang: tanda bahaya.
	for v := range appliedAt {
		fmt.Printf("%-16d %-32s %s\n", v, "?", "FILE HILANG")
	}
	return nil
}

// ---------- Create ----------

func createFiles(dir, name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	name = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(name, "_")
	name = strings.Trim(name, "_")
	if name == "" {
		return fmt.Errorf("nama migrasi tidak valid")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	version := time.Now().UTC().Format("20060102150405")
	for _, kind := range []string{"up", "down"} {
		path := filepath.Join(dir, fmt.Sprintf("%s_%s.%s.sql", version, name, kind))
		body := fmt.Sprintf("-- %s: %s\n", kind, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
		fmt.Println("dibuat:", path)
	}
	return nil
}

func toSet(vs []int64) map[int64]bool {
	s := make(map[int64]bool, len(vs))
	for _, v := range vs {
		s[v] = true
	}
	return s
}
