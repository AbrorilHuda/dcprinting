package storage

import (
	"fmt"
	"strings"

	"dcprinting/internal/core"
)

// SimpanProduk menambah produk baru (bila ID == 0) atau memperbarui yang sudah ada.
func (db *DB) SimpanProduk(p *core.Produk) error {
	nama := strings.TrimSpace(p.Nama)
	if nama == "" {
		return fmt.Errorf("simpan produk: nama wajib diisi")
	}
	p.Nama = nama

	if p.ID == 0 {
		res, err := db.sql.Exec(
			`INSERT INTO produk (nama, kategori, model_harga, satuan, aktif)
			 VALUES (?, ?, ?, ?, ?)`,
			p.Nama, strings.TrimSpace(p.Kategori), string(p.ModelHarga),
			strings.TrimSpace(p.Satuan), boolKeInt(p.Aktif),
		)
		if err != nil {
			return fmt.Errorf("tambah produk %q: %w", p.Nama, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ambil id produk %q: %w", p.Nama, err)
		}
		p.ID = id
		return nil
	}

	_, err := db.sql.Exec(
		`UPDATE produk SET nama = ?, kategori = ?, model_harga = ?, satuan = ?, aktif = ?
		 WHERE id = ?`,
		p.Nama, strings.TrimSpace(p.Kategori), string(p.ModelHarga),
		strings.TrimSpace(p.Satuan), boolKeInt(p.Aktif), p.ID,
	)
	if err != nil {
		return fmt.Errorf("perbarui produk %d: %w", p.ID, err)
	}
	return nil
}

// DaftarProduk mengembalikan daftar produk, opsional hanya yang aktif.
func (db *DB) DaftarProduk(hanyaAktif bool) ([]core.Produk, error) {
	query := "SELECT id, nama, kategori, model_harga, satuan, aktif FROM produk"
	if hanyaAktif {
		query += " WHERE aktif = 1"
	}
	query += " ORDER BY kategori ASC, nama ASC"

	rows, err := db.sql.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar produk: %w", err)
	}
	defer rows.Close()

	var hasil []core.Produk
	for rows.Next() {
		var p core.Produk
		var model string
		var aktif int
		if err := rows.Scan(&p.ID, &p.Nama, &p.Kategori, &model, &p.Satuan, &aktif); err != nil {
			return nil, fmt.Errorf("baca baris produk: %w", err)
		}
		p.ModelHarga = core.ModelHarga(model)
		p.Aktif = aktif != 0
		hasil = append(hasil, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi produk: %w", err)
	}
	return hasil, nil
}

// SimpanTarif menambah tarif baru (bila ID == 0) atau memperbarui tarif yang ada.
func (db *DB) SimpanTarif(t *core.Tarif) error {
	if t.ProdukID <= 0 {
		return fmt.Errorf("simpan tarif: produk_id wajib diisi")
	}

	berlaku := formatWaktuUTC(t.BerlakuMulai)
	if t.ID == 0 {
		res, err := db.sql.Exec(
			`INSERT INTO tarif (produk_id, qty_min, qty_max, harga_satuan, harga_per_m2, minimal_charge, berlaku_mulai)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			t.ProdukID, t.QtyMin, t.QtyMax, t.HargaSatuan, t.HargaPerM2, t.MinimalCharge, berlaku,
		)
		if err != nil {
			return fmt.Errorf("tambah tarif produk %d: %w", t.ProdukID, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ambil id tarif produk %d: %w", t.ProdukID, err)
		}
		t.ID = id
		return nil
	}

	_, err := db.sql.Exec(
		`UPDATE tarif
		 SET qty_min = ?, qty_max = ?, harga_satuan = ?, harga_per_m2 = ?, minimal_charge = ?, berlaku_mulai = ?
		 WHERE id = ?`,
		t.QtyMin, t.QtyMax, t.HargaSatuan, t.HargaPerM2, t.MinimalCharge, berlaku, t.ID,
	)
	if err != nil {
		return fmt.Errorf("perbarui tarif %d: %w", t.ID, err)
	}
	return nil
}

// DaftarTarifProduk mengembalikan seluruh tarif milik satu produk, diurutkan dari QtyMin terkecil.
func (db *DB) DaftarTarifProduk(produkID int64) ([]core.Tarif, error) {
	rows, err := db.sql.Query(
		`SELECT id, produk_id, qty_min, qty_max, harga_satuan, harga_per_m2, minimal_charge, berlaku_mulai
		 FROM tarif
		 WHERE produk_id = ?
		 ORDER BY qty_min ASC`,
		produkID,
	)
	if err != nil {
		return nil, fmt.Errorf("ambil tarif produk %d: %w", produkID, err)
	}
	defer rows.Close()

	var hasil []core.Tarif
	for rows.Next() {
		var t core.Tarif
		var berlakuStr string
		if err := rows.Scan(
			&t.ID, &t.ProdukID, &t.QtyMin, &t.QtyMax,
			&t.HargaSatuan, &t.HargaPerM2, &t.MinimalCharge, &berlakuStr,
		); err != nil {
			return nil, fmt.Errorf("baca baris tarif: %w", err)
		}
		waktu, err := parseWaktuUTC(berlakuStr)
		if err != nil {
			return nil, err
		}
		t.BerlakuMulai = waktu
		hasil = append(hasil, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi tarif: %w", err)
	}
	return hasil, nil
}

// GantiTarifProduk mengganti seluruh daftar tarif milik satu produk dalam satu transaksi
// agar perubahan rentang bertingkat atau model harga tidak menyisakan tarif lama.
func (db *DB) GantiTarifProduk(produkID int64, daftar []core.Tarif) error {
	if produkID <= 0 {
		return fmt.Errorf("ganti tarif produk: produk_id wajib diisi")
	}

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi ganti tarif produk %d: %w", produkID, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec("DELETE FROM tarif WHERE produk_id = ?", produkID); err != nil {
		return fmt.Errorf("hapus tarif lama produk %d: %w", produkID, err)
	}

	for i := range daftar {
		t := daftar[i]
		_, err = tx.Exec(
			`INSERT INTO tarif (produk_id, qty_min, qty_max, harga_satuan, harga_per_m2, minimal_charge, berlaku_mulai)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			produkID, t.QtyMin, t.QtyMax, t.HargaSatuan, t.HargaPerM2, t.MinimalCharge, formatWaktuUTC(t.BerlakuMulai),
		)
		if err != nil {
			return fmt.Errorf("simpan tarif baru ke-%d produk %d: %w", i+1, produkID, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit ganti tarif produk %d: %w", produkID, err)
	}
	return nil
}
