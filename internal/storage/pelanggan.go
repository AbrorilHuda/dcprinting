package storage

import (
	"fmt"
	"strings"

	"dcprinting/internal/core"
)

// SimpanPelanggan menambah pelanggan baru (bila ID == 0) atau memperbarui yang sudah ada.
func (db *DB) SimpanPelanggan(p *core.Pelanggan) error {
	nama := strings.TrimSpace(p.Nama)
	if nama == "" {
		return fmt.Errorf("simpan pelanggan: nama wajib diisi")
	}
	p.Nama = nama

	if p.ID == 0 {
		res, err := db.sql.Exec(
			"INSERT INTO pelanggan (nama, nomor_wa, catatan) VALUES (?, ?, ?)",
			p.Nama, strings.TrimSpace(p.NomorWA), strings.TrimSpace(p.Catatan),
		)
		if err != nil {
			return fmt.Errorf("tambah pelanggan %q: %w", p.Nama, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ambil id pelanggan %q: %w", p.Nama, err)
		}
		p.ID = id
		return nil
	}

	_, err := db.sql.Exec(
		"UPDATE pelanggan SET nama = ?, nomor_wa = ?, catatan = ? WHERE id = ?",
		p.Nama, strings.TrimSpace(p.NomorWA), strings.TrimSpace(p.Catatan), p.ID,
	)
	if err != nil {
		return fmt.Errorf("perbarui pelanggan %d: %w", p.ID, err)
	}
	return nil
}

// AmbilPelanggan membaca satu data pelanggan berdasarkan ID.
func (db *DB) AmbilPelanggan(id int64) (core.Pelanggan, error) {
	var p core.Pelanggan
	err := db.sql.QueryRow(
		"SELECT id, nama, nomor_wa, catatan FROM pelanggan WHERE id = ?", id,
	).Scan(&p.ID, &p.Nama, &p.NomorWA, &p.Catatan)
	if err != nil {
		return core.Pelanggan{}, fmt.Errorf("ambil pelanggan %d: %w", id, err)
	}
	return p, nil
}

// CariPelanggan mencari pelanggan berdasarkan potongan nama atau nomor WhatsApp.
// Jika kataKunci kosong, seluruh pelanggan dikembalikan berurutan menurut nama.
func (db *DB) CariPelanggan(kataKunci string) ([]core.Pelanggan, error) {
	pola := "%" + strings.TrimSpace(kataKunci) + "%"
	rows, err := db.sql.Query(
		`SELECT id, nama, nomor_wa, catatan
		 FROM pelanggan
		 WHERE nama LIKE ? OR nomor_wa LIKE ?
		 ORDER BY nama ASC`,
		pola, pola,
	)
	if err != nil {
		return nil, fmt.Errorf("cari pelanggan %q: %w", kataKunci, err)
	}
	defer rows.Close()

	var hasil []core.Pelanggan
	for rows.Next() {
		var p core.Pelanggan
		if err := rows.Scan(&p.ID, &p.Nama, &p.NomorWA, &p.Catatan); err != nil {
			return nil, fmt.Errorf("baca baris pelanggan: %w", err)
		}
		hasil = append(hasil, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pelanggan: %w", err)
	}
	return hasil, nil
}
