package storage

import (
	"fmt"
	"time"
)

type migrasi struct {
	versi int
	sql   string
}

// daftarMigrasi berisi perubahan skema bertahap bernomor.
// Aturan AGENTS.md: jangan mengubah migrasi lama yang sudah terpakai; tambahkan versi baru.
var daftarMigrasi = []migrasi{
	{
		versi: 1,
		sql: `
CREATE TABLE IF NOT EXISTS pelanggan (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nama TEXT NOT NULL,
	nomor_wa TEXT NOT NULL DEFAULT '',
	catatan TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS produk (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nama TEXT NOT NULL,
	kategori TEXT NOT NULL DEFAULT '',
	model_harga TEXT NOT NULL,
	satuan TEXT NOT NULL DEFAULT '',
	aktif INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS tarif (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	produk_id INTEGER NOT NULL,
	qty_min INTEGER NOT NULL DEFAULT 1,
	qty_max INTEGER NOT NULL DEFAULT 0,
	harga_satuan INTEGER NOT NULL DEFAULT 0,
	harga_per_m2 INTEGER NOT NULL DEFAULT 0,
	minimal_charge INTEGER NOT NULL DEFAULT 0,
	berlaku_mulai TEXT NOT NULL DEFAULT '',
	FOREIGN KEY (produk_id) REFERENCES produk(id)
);

CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nomor TEXT NOT NULL UNIQUE,
	pelanggan_id INTEGER,
	nama_pelanggan TEXT NOT NULL DEFAULT '',
	sumber TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	deadline TEXT NOT NULL DEFAULT '',
	folder_path TEXT NOT NULL DEFAULT '',
	diskon INTEGER NOT NULL DEFAULT 0,
	alasan_diskon TEXT NOT NULL DEFAULT '',
	total INTEGER NOT NULL DEFAULT 0,
	harga_terkunci INTEGER NOT NULL DEFAULT 0,
	catatan TEXT NOT NULL DEFAULT '',
	alasan_batal TEXT NOT NULL DEFAULT '',
	dibuat_pada TEXT NOT NULL,
	diubah_pada TEXT NOT NULL,
	FOREIGN KEY (pelanggan_id) REFERENCES pelanggan(id)
);

CREATE TABLE IF NOT EXISTS item_order (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	produk_id INTEGER,
	nama_produk TEXT NOT NULL,
	deskripsi TEXT NOT NULL DEFAULT '',
	panjang_cm INTEGER NOT NULL DEFAULT 0,
	lebar_cm INTEGER NOT NULL DEFAULT 0,
	qty INTEGER NOT NULL,
	harga_satuan INTEGER NOT NULL,
	diskon INTEGER NOT NULL DEFAULT 0,
	alasan_diskon TEXT NOT NULL DEFAULT '',
	subtotal INTEGER NOT NULL,
	FOREIGN KEY (order_id) REFERENCES orders(id),
	FOREIGN KEY (produk_id) REFERENCES produk(id)
);

CREATE TABLE IF NOT EXISTS pembayaran (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	jumlah INTEGER NOT NULL,
	metode TEXT NOT NULL,
	waktu TEXT NOT NULL,
	catatan TEXT NOT NULL DEFAULT '',
	dibatalkan INTEGER NOT NULL DEFAULT 0,
	alasan_batal TEXT NOT NULL DEFAULT '',
	FOREIGN KEY (order_id) REFERENCES orders(id)
);

CREATE TABLE IF NOT EXISTS riwayat_status (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	dari TEXT NOT NULL DEFAULT '',
	ke TEXT NOT NULL,
	waktu TEXT NOT NULL,
	pengguna TEXT NOT NULL DEFAULT '',
	nama_acc TEXT NOT NULL DEFAULT '',
	catatan TEXT NOT NULL DEFAULT '',
	FOREIGN KEY (order_id) REFERENCES orders(id)
);

CREATE TABLE IF NOT EXISTS pengaturan (
	kunci TEXT PRIMARY KEY,
	nilai TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_pelanggan ON orders(pelanggan_id);
CREATE INDEX IF NOT EXISTS idx_item_order_order ON item_order(order_id);
CREATE INDEX IF NOT EXISTS idx_pembayaran_order ON pembayaran(order_id);
CREATE INDEX IF NOT EXISTS idx_riwayat_status_order ON riwayat_status(order_id);
CREATE INDEX IF NOT EXISTS idx_tarif_produk ON tarif(produk_id);
`,
	},
	{
		versi: 2,
		sql: `
ALTER TABLE pembayaran ADD COLUMN uang_diterima INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pembayaran ADD COLUMN kembalian INTEGER NOT NULL DEFAULT 0;
`,
	},
	{
		versi: 3,
		sql: `
ALTER TABLE pelanggan ADD COLUMN instansi TEXT NOT NULL DEFAULT '';
ALTER TABLE pelanggan ADD COLUMN tipe_member TEXT NOT NULL DEFAULT 'Reguler';
ALTER TABLE pelanggan ADD COLUMN diskon_persen INTEGER NOT NULL DEFAULT 0;
`,
	},
	{
		versi: 4,
		sql: `
ALTER TABLE pelanggan ADD COLUMN kode_member TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_pelanggan_kode_member ON pelanggan(kode_member) WHERE kode_member != '';
`,
	},
}

func (db *DB) jalankanMigrasi() error {
	const buatTabelMigrasi = `
CREATE TABLE IF NOT EXISTS skema_migrasi (
	versi INTEGER PRIMARY KEY,
	diterapkan_pada TEXT NOT NULL
);`
	if _, err := db.sql.Exec(buatTabelMigrasi); err != nil {
		return fmt.Errorf("buat tabel skema_migrasi: %w", err)
	}

	var versiSekarang int
	err := db.sql.QueryRow("SELECT COALESCE(MAX(versi), 0) FROM skema_migrasi").Scan(&versiSekarang)
	if err != nil {
		return fmt.Errorf("baca versi migrasi: %w", err)
	}

	for _, m := range daftarMigrasi {
		if m.versi <= versiSekarang {
			continue
		}
		if err := db.terapkanSatuMigrasi(m); err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) terapkanSatuMigrasi(m migrasi) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi migrasi v%d: %w", m.versi, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec(m.sql); err != nil {
		return fmt.Errorf("eksekusi migrasi v%d: %w", m.versi, err)
	}

	_, err = tx.Exec(
		"INSERT INTO skema_migrasi (versi, diterapkan_pada) VALUES (?, ?)",
		m.versi, formatWaktuUTC(time.Now()),
	)
	if err != nil {
		return fmt.Errorf("catat migrasi v%d: %w", m.versi, err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit migrasi v%d: %w", m.versi, err)
	}
	return nil
}
