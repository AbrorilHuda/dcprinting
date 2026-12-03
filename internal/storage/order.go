package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dcprinting/internal/core"
)

const kunciNomorOrderTerakhir = "nomor_order_terakhir"

// FilterOrder menentukan penyaringan saat mengambil daftar order.
type FilterOrder struct {
	Status      core.StatusOrder
	PelangganID int64
	KataKunci   string
}

// BuatOrder menyimpan order baru beserta seluruh item dan riwayat status awal
// dalam satu transaksi atomik. Nomor order diisi otomatis bila masih kosong.
func (db *DB) BuatOrder(o *core.Order, pengguna string) error {
	if o == nil {
		return errors.New("buat order: order tidak boleh nil")
	}

	total, err := core.HitungTotalOrder(o.Items, o.Diskon, o.AlasanDiskon)
	if err != nil {
		return fmt.Errorf("hitung total order: %w", err)
	}
	o.Total = total

	if o.Status == "" {
		o.Status = core.StatusDesain
	}
	sekarang := time.Now().UTC()
	if o.DibuatPada.IsZero() {
		o.DibuatPada = sekarang
	}
	o.DiubahPada = o.DibuatPada

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi buat order: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if strings.TrimSpace(o.Nomor) == "" {
		o.Nomor, err = ambilNomorOrderBerikutnya(tx)
		if err != nil {
			return err
		}
	}

	res, err := tx.Exec(
		`INSERT INTO orders (
			nomor, pelanggan_id, nama_pelanggan, sumber, status, deadline, folder_path,
			diskon, alasan_diskon, total, harga_terkunci, catatan, alasan_batal, dibuat_pada, diubah_pada
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.Nomor, nullableID(o.PelangganID), strings.TrimSpace(o.NamaPelanggan),
		string(o.Sumber), string(o.Status), formatWaktuUTC(o.Deadline),
		strings.TrimSpace(o.FolderPath), o.Diskon, strings.TrimSpace(o.AlasanDiskon),
		o.Total, boolKeInt(o.HargaTerkunci), strings.TrimSpace(o.Catatan),
		strings.TrimSpace(o.AlasanBatal), formatWaktuUTC(o.DibuatPada), formatWaktuUTC(o.DiubahPada),
	)
	if err != nil {
		return fmt.Errorf("simpan order %s: %w", o.Nomor, err)
	}
	o.ID, err = res.LastInsertId()
	if err != nil {
		return fmt.Errorf("ambil id order %s: %w", o.Nomor, err)
	}

	if err = simpanItemOrderTx(tx, o.ID, o.Items); err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO riwayat_status (order_id, dari, ke, waktu, pengguna, nama_acc, catatan)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		o.ID, "", string(o.Status), formatWaktuUTC(o.DibuatPada),
		strings.TrimSpace(pengguna), "", "Order dibuat",
	)
	if err != nil {
		return fmt.Errorf("catat riwayat awal order %s: %w", o.Nomor, err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit buat order %s: %w", o.Nomor, err)
	}
	return nil
}

// AmbilOrder memuat satu order lengkap beserta daftar itemnya.
func (db *DB) AmbilOrder(id int64) (core.Order, error) {
	row := db.sql.QueryRow(
		`SELECT id, nomor, pelanggan_id, nama_pelanggan, sumber, status, deadline, folder_path,
		        diskon, alasan_diskon, total, harga_terkunci, catatan, alasan_batal, dibuat_pada, diubah_pada
		 FROM orders WHERE id = ?`, id,
	)
	ord, err := scanOrder(row)
	if err != nil {
		return core.Order{}, fmt.Errorf("ambil order %d: %w", id, err)
	}

	items, err := db.ambilItemOrder(ord.ID)
	if err != nil {
		return core.Order{}, err
	}
	ord.Items = items
	return ord, nil
}

// DaftarOrder mengambil daftar order sesuai filter (tanpa memuat item per baris agar ringan).
func (db *DB) DaftarOrder(f FilterOrder) ([]core.Order, error) {
	var syarat []string
	var arg []any

	if f.Status != "" {
		syarat = append(syarat, "status = ?")
		arg = append(arg, string(f.Status))
	}
	if f.PelangganID > 0 {
		syarat = append(syarat, "pelanggan_id = ?")
		arg = append(arg, f.PelangganID)
	}
	if kata := strings.TrimSpace(f.KataKunci); kata != "" {
		pola := "%" + kata + "%"
		syarat = append(syarat, "(nomor LIKE ? OR nama_pelanggan LIKE ? OR catatan LIKE ?)")
		arg = append(arg, pola, pola, pola)
	}

	query := `SELECT id, nomor, pelanggan_id, nama_pelanggan, sumber, status, deadline, folder_path,
	                 diskon, alasan_diskon, total, harga_terkunci, catatan, alasan_batal, dibuat_pada, diubah_pada
	          FROM orders`
	if len(syarat) > 0 {
		query += " WHERE " + strings.Join(syarat, " AND ")
	}
	query += " ORDER BY dibuat_pada DESC, id DESC"

	rows, err := db.sql.Query(query, arg...)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar order: %w", err)
	}
	defer rows.Close()

	var hasil []core.Order
	for rows.Next() {
		ord, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("baca baris order: %w", err)
		}
		hasil = append(hasil, ord)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi daftar order: %w", err)
	}
	return hasil, nil
}

// PerbaruiOrder memperbarui detail dan daftar item order yang belum masuk tahap Produksi.
func (db *DB) PerbaruiOrder(o *core.Order) error {
	if o == nil || o.ID <= 0 {
		return errors.New("perbarui order: ID order tidak valid")
	}
	if !core.BolehEditLangsung(o.Status) {
		return fmt.Errorf("order %s berstatus %q tidak boleh diedit langsung", o.Nomor, o.Status)
	}

	total, err := core.HitungTotalOrder(o.Items, o.Diskon, o.AlasanDiskon)
	if err != nil {
		return fmt.Errorf("hitung total order %s: %w", o.Nomor, err)
	}
	o.Total = total
	o.DiubahPada = time.Now().UTC()

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi perbarui order %s: %w", o.Nomor, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	_, err = tx.Exec(
		`UPDATE orders
		 SET pelanggan_id = ?, nama_pelanggan = ?, sumber = ?, deadline = ?, folder_path = ?,
		     diskon = ?, alasan_diskon = ?, total = ?, catatan = ?, diubah_pada = ?
		 WHERE id = ?`,
		nullableID(o.PelangganID), strings.TrimSpace(o.NamaPelanggan), string(o.Sumber),
		formatWaktuUTC(o.Deadline), strings.TrimSpace(o.FolderPath),
		o.Diskon, strings.TrimSpace(o.AlasanDiskon), o.Total,
		strings.TrimSpace(o.Catatan), formatWaktuUTC(o.DiubahPada), o.ID,
	)
	if err != nil {
		return fmt.Errorf("update order %s: %w", o.Nomor, err)
	}

	if _, err = tx.Exec("DELETE FROM item_order WHERE order_id = ?", o.ID); err != nil {
		return fmt.Errorf("hapus item lama order %s: %w", o.Nomor, err)
	}
	if err = simpanItemOrderTx(tx, o.ID, o.Items); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit perbarui order %s: %w", o.Nomor, err)
	}
	return nil
}

// UbahStatusOrder memvalidasi perpindahan status lewat core.UbahStatus,
// mengecek kelunasan otomatis dari tabel pembayaran, lalu memperbarui order
// dan mencatat riwayat status dalam satu transaksi.
func (db *DB) UbahStatusOrder(orderID int64, ke core.StatusOrder, in core.InputUbahStatus) (core.RiwayatStatus, error) {
	tx, err := db.sql.Begin()
	if err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("mulai transaksi ubah status order %d: %w", orderID, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	row := tx.QueryRow(
		`SELECT id, nomor, pelanggan_id, nama_pelanggan, sumber, status, deadline, folder_path,
		        diskon, alasan_diskon, total, harga_terkunci, catatan, alasan_batal, dibuat_pada, diubah_pada
		 FROM orders WHERE id = ?`, orderID,
	)
	ord, err := scanOrder(row)
	if err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("ambil order %d untuk ubah status: %w", orderID, err)
	}

	daftarBayar, err := daftarPembayaranTx(tx, orderID)
	if err != nil {
		return core.RiwayatStatus{}, err
	}
	in.SudahLunas = core.ApakahLunas(ord.Total, daftarBayar)

	riwayat, err := core.UbahStatus(&ord, ke, in)
	if err != nil {
		return core.RiwayatStatus{}, err
	}

	_, err = tx.Exec(
		`UPDATE orders
		 SET status = ?, harga_terkunci = ?, alasan_batal = ?, diubah_pada = ?
		 WHERE id = ?`,
		string(ord.Status), boolKeInt(ord.HargaTerkunci), ord.AlasanBatal,
		formatWaktuUTC(ord.DiubahPada), ord.ID,
	)
	if err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("update status order %s: %w", ord.Nomor, err)
	}

	res, err := tx.Exec(
		`INSERT INTO riwayat_status (order_id, dari, ke, waktu, pengguna, nama_acc, catatan)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		riwayat.OrderID, string(riwayat.Dari), string(riwayat.Ke),
		formatWaktuUTC(riwayat.Waktu), riwayat.Pengguna, riwayat.NamaACC, riwayat.Catatan,
	)
	if err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("simpan riwayat status order %s: %w", ord.Nomor, err)
	}
	riwayat.ID, err = res.LastInsertId()
	if err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("ambil id riwayat status order %s: %w", ord.Nomor, err)
	}

	if err = tx.Commit(); err != nil {
		return core.RiwayatStatus{}, fmt.Errorf("commit ubah status order %s: %w", ord.Nomor, err)
	}
	return riwayat, nil
}

// DaftarRiwayatStatus mengembalikan riwayat perpindahan status satu order secara kronologis.
func (db *DB) DaftarRiwayatStatus(orderID int64) ([]core.RiwayatStatus, error) {
	rows, err := db.sql.Query(
		`SELECT id, order_id, dari, ke, waktu, pengguna, nama_acc, catatan
		 FROM riwayat_status
		 WHERE order_id = ?
		 ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("ambil riwayat status order %d: %w", orderID, err)
	}
	defer rows.Close()

	var hasil []core.RiwayatStatus
	for rows.Next() {
		var r core.RiwayatStatus
		var dari, ke, waktuStr string
		if err := rows.Scan(&r.ID, &r.OrderID, &dari, &ke, &waktuStr, &r.Pengguna, &r.NamaACC, &r.Catatan); err != nil {
			return nil, fmt.Errorf("baca baris riwayat status: %w", err)
		}
		waktu, err := parseWaktuUTC(waktuStr)
		if err != nil {
			return nil, err
		}
		r.Dari = core.StatusOrder(dari)
		r.Ke = core.StatusOrder(ke)
		r.Waktu = waktu
		hasil = append(hasil, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi riwayat status: %w", err)
	}
	return hasil, nil
}

func ambilNomorOrderBerikutnya(tx *sql.Tx) (string, error) {
	var nilaiStr string
	err := tx.QueryRow("SELECT nilai FROM pengaturan WHERE kunci = ?", kunciNomorOrderTerakhir).Scan(&nilaiStr)
	urut := 0
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("baca urutan nomor order: %w", err)
	}
	if nilaiStr != "" {
		urut, err = strconv.Atoi(nilaiStr)
		if err != nil {
			return "", fmt.Errorf("parse urutan nomor order %q: %w", nilaiStr, err)
		}
	}

	urut++
	_, err = tx.Exec(
		`INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)
		 ON CONFLICT(kunci) DO UPDATE SET nilai = excluded.nilai`,
		kunciNomorOrderTerakhir, strconv.Itoa(urut),
	)
	if err != nil {
		return "", fmt.Errorf("simpan urutan nomor order %d: %w", urut, err)
	}

	return core.FormatNomorOrder(urut)
}

func simpanItemOrderTx(tx *sql.Tx, orderID int64, items []core.ItemOrder) error {
	for i := range items {
		it := &items[i]
		it.OrderID = orderID
		res, err := tx.Exec(
			`INSERT INTO item_order (
				order_id, produk_id, nama_produk, deskripsi, panjang_cm, lebar_cm,
				qty, harga_satuan, diskon, alasan_diskon, subtotal
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			orderID, nullableID(it.ProdukID), strings.TrimSpace(it.NamaProduk),
			strings.TrimSpace(it.Deskripsi), it.PanjangCm, it.LebarCm,
			it.Qty, it.HargaSatuan, it.Diskon, strings.TrimSpace(it.AlasanDiskon), it.Subtotal,
		)
		if err != nil {
			return fmt.Errorf("simpan item order ke-%d: %w", i+1, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ambil id item order ke-%d: %w", i+1, err)
		}
		it.ID = id
	}
	return nil
}

func (db *DB) ambilItemOrder(orderID int64) ([]core.ItemOrder, error) {
	rows, err := db.sql.Query(
		`SELECT id, order_id, produk_id, nama_produk, deskripsi, panjang_cm, lebar_cm,
		        qty, harga_satuan, diskon, alasan_diskon, subtotal
		 FROM item_order
		 WHERE order_id = ?
		 ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("ambil item order %d: %w", orderID, err)
	}
	defer rows.Close()

	var hasil []core.ItemOrder
	for rows.Next() {
		var it core.ItemOrder
		var produkID sql.NullInt64
		if err := rows.Scan(
			&it.ID, &it.OrderID, &produkID, &it.NamaProduk, &it.Deskripsi,
			&it.PanjangCm, &it.LebarCm, &it.Qty, &it.HargaSatuan,
			&it.Diskon, &it.AlasanDiskon, &it.Subtotal,
		); err != nil {
			return nil, fmt.Errorf("baca baris item order: %w", err)
		}
		if produkID.Valid {
			it.ProdukID = produkID.Int64
		}
		hasil = append(hasil, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi item order: %w", err)
	}
	return hasil, nil
}

type pemindaiBaris interface {
	Scan(dest ...any) error
}

func scanOrder(r pemindaiBaris) (core.Order, error) {
	var o core.Order
	var pelangganID sql.NullInt64
	var sumber, status, deadlineStr, dibuatStr, diubahStr string
	var terkunci int

	err := r.Scan(
		&o.ID, &o.Nomor, &pelangganID, &o.NamaPelanggan, &sumber, &status,
		&deadlineStr, &o.FolderPath, &o.Diskon, &o.AlasanDiskon, &o.Total,
		&terkunci, &o.Catatan, &o.AlasanBatal, &dibuatStr, &diubahStr,
	)
	if err != nil {
		return core.Order{}, err
	}

	if pelangganID.Valid {
		o.PelangganID = pelangganID.Int64
	}
	o.Sumber = core.SumberOrder(sumber)
	o.Status = core.StatusOrder(status)
	o.HargaTerkunci = terkunci != 0

	if o.Deadline, err = parseWaktuUTC(deadlineStr); err != nil {
		return core.Order{}, err
	}
	if o.DibuatPada, err = parseWaktuUTC(dibuatStr); err != nil {
		return core.Order{}, err
	}
	if o.DiubahPada, err = parseWaktuUTC(diubahStr); err != nil {
		return core.Order{}, err
	}
	return o, nil
}

func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}
