package storage

import (
	"database/sql"
	"errors"
	"fmt"
)

// SimpanPengaturan menyimpan atau memperbarui satu pasangan kunci-nilai pengaturan.
func (db *DB) SimpanPengaturan(kunci, nilai string) error {
	_, err := db.sql.Exec(
		`INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)
		 ON CONFLICT(kunci) DO UPDATE SET nilai = excluded.nilai`,
		kunci, nilai,
	)
	if err != nil {
		return fmt.Errorf("simpan pengaturan %q: %w", kunci, err)
	}
	return nil
}

// AmbilPengaturan mengambil nilai pengaturan berdasarkan kunci.
// Jika kunci belum pernah disimpan, mengembalikan string kosong tanpa error.
func (db *DB) AmbilPengaturan(kunci string) (string, error) {
	var nilai string
	err := db.sql.QueryRow("SELECT nilai FROM pengaturan WHERE kunci = ?", kunci).Scan(&nilai)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("ambil pengaturan %q: %w", kunci, err)
	}
	return nilai, nil
}
