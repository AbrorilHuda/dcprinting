package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"dcprinting/internal/core"
)

// TambahPembayaran mencatat penerimaan DP atau pelunasan untuk satu order.
func (db *DB) TambahPembayaran(p *core.Pembayaran) error {
	if p == nil {
		return errors.New("tambah pembayaran: data pembayaran nil")
	}
	if p.OrderID <= 0 {
		return errors.New("tambah pembayaran: order_id wajib diisi")
	}
	if err := core.ValidasiPembayaran(*p); err != nil {
		return fmt.Errorf("validasi pembayaran: %w", err)
	}
	if p.Waktu.IsZero() {
		p.Waktu = time.Now().UTC()
	}
	if p.UangDiterima <= 0 {
		p.UangDiterima = p.Jumlah
	}

	res, err := db.sql.Exec(
		`INSERT INTO pembayaran (order_id, jumlah, uang_diterima, kembalian, metode, waktu, catatan, dibatalkan, alasan_batal)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,
		p.OrderID, p.Jumlah, p.UangDiterima, p.Kembalian, string(p.Metode), formatWaktuUTC(p.Waktu), strings.TrimSpace(p.Catatan),
	)
	if err != nil {
		return fmt.Errorf("simpan pembayaran order %d: %w", p.OrderID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("ambil id pembayaran order %d: %w", p.OrderID, err)
	}
	p.ID = id
	return nil
}

// DaftarPembayaran mengambil seluruh riwayat pembayaran (aktif maupun dibatalkan)
// milik satu order.
func (db *DB) DaftarPembayaran(orderID int64) ([]core.Pembayaran, error) {
	rows, err := db.sql.Query(
		`SELECT id, order_id, jumlah, uang_diterima, kembalian, metode, waktu, catatan, dibatalkan, alasan_batal
		 FROM pembayaran
		 WHERE order_id = ?
		 ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("ambil pembayaran order %d: %w", orderID, err)
	}
	defer rows.Close()
	return bacaDaftarPembayaran(rows)
}

// BatalkanPembayaran menandai pembayaran sebagai batal dengan alasan tercatat.
// Data pembayaran tidak dihapus permanen sesuai aturan PRD 7.4.
func (db *DB) BatalkanPembayaran(id int64, alasan string) error {
	var p core.Pembayaran
	var metode, waktuStr string
	var batal int

	err := db.sql.QueryRow(
		`SELECT id, order_id, jumlah, metode, waktu, catatan, dibatalkan, alasan_batal
		 FROM pembayaran WHERE id = ?`, id,
	).Scan(&p.ID, &p.OrderID, &p.Jumlah, &metode, &waktuStr, &p.Catatan, &batal, &p.AlasanBatal)
	if err != nil {
		return fmt.Errorf("ambil pembayaran %d untuk dibatalkan: %w", id, err)
	}
	p.Metode = core.MetodeBayar(metode)
	p.Dibatalkan = batal != 0

	if err := core.BatalkanPembayaran(&p, alasan); err != nil {
		return err
	}

	_, err = db.sql.Exec(
		"UPDATE pembayaran SET dibatalkan = 1, alasan_batal = ? WHERE id = ?",
		p.AlasanBatal, p.ID,
	)
	if err != nil {
		return fmt.Errorf("simpan pembatalan pembayaran %d: %w", id, err)
	}
	return nil
}

func daftarPembayaranTx(tx *sql.Tx, orderID int64) ([]core.Pembayaran, error) {
	rows, err := tx.Query(
		`SELECT id, order_id, jumlah, uang_diterima, kembalian, metode, waktu, catatan, dibatalkan, alasan_batal
		 FROM pembayaran
		 WHERE order_id = ?
		 ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("ambil pembayaran order %d: %w", orderID, err)
	}
	defer rows.Close()
	return bacaDaftarPembayaran(rows)
}

func bacaDaftarPembayaran(rows *sql.Rows) ([]core.Pembayaran, error) {
	var hasil []core.Pembayaran
	for rows.Next() {
		var p core.Pembayaran
		var metode, waktuStr string
		var batal int
		if err := rows.Scan(
			&p.ID, &p.OrderID, &p.Jumlah, &p.UangDiterima, &p.Kembalian, &metode, &waktuStr,
			&p.Catatan, &batal, &p.AlasanBatal,
		); err != nil {
			return nil, fmt.Errorf("baca baris pembayaran: %w", err)
		}
		waktu, err := parseWaktuUTC(waktuStr)
		if err != nil {
			return nil, err
		}
		p.Metode = core.MetodeBayar(metode)
		p.Waktu = waktu
		p.Dibatalkan = batal != 0
		hasil = append(hasil, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pembayaran: %w", err)
	}
	return hasil, nil
}
