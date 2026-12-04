// Package storage mengelola penyimpanan data lokal menggunakan SQLite murni
// (modernc.org/sqlite tanpa CGO) dengan mode WAL dan migrasi bertahap bernomor.
package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// DB membungkus koneksi SQLite untuk seluruh operasi penyimpanan aplikasi.
type DB struct {
	sql *sql.DB
}

// Buka membuka file database SQLite (atau ":memory:" untuk pengujian),
// mengaktifkan mode WAL dan foreign keys, lalu menjalankan migrasi skema.
func Buka(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("buka database %s: %w", path, err)
	}

	// Satu koneksi terbuka mencegah SQLITE_BUSY di desktop lokal dan menjaga
	// database ":memory:" tetap konsisten saat pengujian.
	conn.SetMaxOpenConns(1)

	db := &DB{sql: conn}
	if err := db.konfigurasiPragma(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := db.jalankanMigrasi(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := db.lengkapiKodeMemberLama(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return db, nil
}

// Tutup menutup koneksi database dengan bersih.
func (db *DB) Tutup() error {
	if db == nil || db.sql == nil {
		return nil
	}
	if err := db.sql.Close(); err != nil {
		return fmt.Errorf("tutup database: %w", err)
	}
	return nil
}

func (db *DB) konfigurasiPragma() error {
	daftarPragma := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, p := range daftarPragma {
		if _, err := db.sql.Exec(p); err != nil {
			return fmt.Errorf("jalankan %s: %w", p, err)
		}
	}
	return nil
}

func formatWaktuUTC(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func parseWaktuUTC(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse waktu %q: %w", s, err)
	}
	return t.UTC(), nil
}

func boolKeInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
