package dcprinting_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"dcprinting/internal/core"
	"dcprinting/internal/storage"
)

func bukaDBTes(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Buka(":memory:")
	if err != nil {
		t.Fatalf("buka db in-memory: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Tutup(); err != nil {
			t.Errorf("tutup db: %v", err)
		}
	})
	return db
}

func TestStoragePelangganDanPengaturan(t *testing.T) {
	db := bukaDBTes(t)

	p := &core.Pelanggan{Nama: "Budi Santoso", NomorWA: "081234567890", Catatan: "Langganan"}
	if err := db.SimpanPelanggan(p); err != nil {
		t.Fatalf("SimpanPelanggan: %v", err)
	}
	if p.ID <= 0 {
		t.Fatal("ID pelanggan seharusnya terisi")
	}

	p.Catatan = "Langganan cetak banner"
	if err := db.SimpanPelanggan(p); err != nil {
		t.Fatalf("update Pelanggan: %v", err)
	}

	dapat, err := db.AmbilPelanggan(p.ID)
	if err != nil {
		t.Fatalf("AmbilPelanggan: %v", err)
	}
	if dapat.Catatan != "Langganan cetak banner" {
		t.Errorf("catatan = %q, ingin %q", dapat.Catatan, "Langganan cetak banner")
	}

	hasilCari, err := db.CariPelanggan("08123")
	if err != nil {
		t.Fatalf("CariPelanggan: %v", err)
	}
	if len(hasilCari) != 1 || hasilCari[0].ID != p.ID {
		t.Errorf("hasil cari tidak sesuai: %+v", hasilCari)
	}

	if err := db.SimpanPengaturan("lebar_nota", "80"); err != nil {
		t.Fatalf("SimpanPengaturan: %v", err)
	}
	val, err := db.AmbilPengaturan("lebar_nota")
	if err != nil || val != "80" {
		t.Errorf("AmbilPengaturan = (%q, %v), ingin (\"80\", nil)", val, err)
	}
}

func TestStorageProdukDanTarif(t *testing.T) {
	db := bukaDBTes(t)

	prod := &core.Produk{
		Nama:       "Print A4 Warna",
		Kategori:   "Print",
		ModelHarga: core.ModelSatuanBertingkat,
		Satuan:     "lembar",
		Aktif:      true,
	}
	if err := db.SimpanProduk(prod); err != nil {
		t.Fatalf("SimpanProduk: %v", err)
	}

	tarif1 := &core.Tarif{ProdukID: prod.ID, QtyMin: 1, QtyMax: 10, HargaSatuan: 1000}
	tarif2 := &core.Tarif{ProdukID: prod.ID, QtyMin: 11, QtyMax: 0, HargaSatuan: 750}
	if err := db.SimpanTarif(tarif1); err != nil {
		t.Fatalf("SimpanTarif 1: %v", err)
	}
	if err := db.SimpanTarif(tarif2); err != nil {
		t.Fatalf("SimpanTarif 2: %v", err)
	}

	daftarProduk, err := db.DaftarProduk(true)
	if err != nil || len(daftarProduk) != 1 {
		t.Fatalf("DaftarProduk = (%d, %v), ingin 1", len(daftarProduk), err)
	}

	daftarTarif, err := db.DaftarTarifProduk(prod.ID)
	if err != nil || len(daftarTarif) != 2 {
		t.Fatalf("DaftarTarifProduk = (%d, %v), ingin 2", len(daftarTarif), err)
	}

	// Integrasi dengan kalkulator harga di core.
	_, sub, err := core.HitungHargaBertingkat(20, daftarTarif)
	if err != nil || sub != 15000 {
		t.Errorf("HitungHargaBertingkat(20) = (%d, %v), ingin (15000, nil)", sub, err)
	}

	// Uji GantiTarifProduk (misal ubah tarif bertingkat).
	err = db.GantiTarifProduk(prod.ID, []core.Tarif{
		{QtyMin: 1, QtyMax: 50, HargaSatuan: 500},
		{QtyMin: 51, QtyMax: 0, HargaSatuan: 300},
	})
	if err != nil {
		t.Fatalf("GantiTarifProduk: %v", err)
	}
	tarifBaru, err := db.DaftarTarifProduk(prod.ID)
	if err != nil || len(tarifBaru) != 2 || tarifBaru[0].HargaSatuan != 500 || tarifBaru[1].HargaSatuan != 300 {
		t.Errorf("tarif baru tidak sesuai: %+v, err=%v", tarifBaru, err)
	}
}

func TestStorageAlurOrderStatusDanPembayaran(t *testing.T) {
	db := bukaDBTes(t)

	pel := &core.Pelanggan{Nama: "Siti Rahma", NomorWA: "081900001111"}
	if err := db.SimpanPelanggan(pel); err != nil {
		t.Fatalf("SimpanPelanggan: %v", err)
	}

	ord := &core.Order{
		PelangganID:   pel.ID,
		NamaPelanggan: pel.Nama,
		Sumber:        core.SumberWA,
		Deadline:      time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC),
		Items: []core.ItemOrder{
			{NamaProduk: "Print A4", Qty: 10, HargaSatuan: 1000, Subtotal: 10000},
			{NamaProduk: "Banner 2x1", PanjangCm: 200, LebarCm: 100, Qty: 1, HargaSatuan: 50000, Subtotal: 50000},
			{NamaProduk: "Kartu Nama", Qty: 1, HargaSatuan: 40000, Subtotal: 40000},
		},
	}
	if err := db.BuatOrder(ord, "Admin"); err != nil {
		t.Fatalf("BuatOrder: %v", err)
	}
	if ord.Nomor != "ORD-0001" {
		t.Errorf("nomor = %q, ingin ORD-0001", ord.Nomor)
	}
	if ord.Total != 100000 {
		t.Errorf("total = %d, ingin 100000", ord.Total)
	}

	// Order kedua harus bernomor ORD-0002.
	ord2 := &core.Order{
		NamaPelanggan: "Tamu",
		Sumber:        core.SumberDatangLangsung,
		Items:         []core.ItemOrder{{NamaProduk: "Fotokopi", Qty: 5, HargaSatuan: 500, Subtotal: 2500}},
	}
	if err := db.BuatOrder(ord2, "Kasir"); err != nil {
		t.Fatalf("BuatOrder kedua: %v", err)
	}
	if ord2.Nomor != "ORD-0002" {
		t.Errorf("nomor order kedua = %q, ingin ORD-0002", ord2.Nomor)
	}

	// Alur status: Desain -> Menunggu ACC -> Produksi (ACC) -> Siap Diambil.
	if _, err := db.UbahStatusOrder(ord.ID, core.StatusMenungguACC, core.InputUbahStatus{Pengguna: "Admin"}); err != nil {
		t.Fatalf("pindah ke Menunggu ACC: %v", err)
	}
	if _, err := db.UbahStatusOrder(ord.ID, core.StatusProduksi, core.InputUbahStatus{
		Pengguna: "Kasir",
		NamaACC:  "Siti Rahma",
		Catatan:  "ACC WA",
	}); err != nil {
		t.Fatalf("pindah ke Produksi: %v", err)
	}

	ordMuat, err := db.AmbilOrder(ord.ID)
	if err != nil {
		t.Fatalf("AmbilOrder: %v", err)
	}
	if !ordMuat.HargaTerkunci || len(ordMuat.Items) != 3 {
		t.Errorf("order setelah Produksi tidak sesuai: terkunci=%v items=%d", ordMuat.HargaTerkunci, len(ordMuat.Items))
	}
	if err := db.PerbaruiOrder(&ordMuat); err == nil {
		t.Error("order berstatus Produksi tidak boleh diperbarui langsung")
	}

	if _, err := db.UbahStatusOrder(ord.ID, core.StatusSiapDiambil, core.InputUbahStatus{Pengguna: "Produksi"}); err != nil {
		t.Fatalf("pindah ke Siap Diambil: %v", err)
	}

	// DP 50.000 lalu batal 1 pembayaran salah, lalu pelunasan.
	dp := &core.Pembayaran{OrderID: ord.ID, Jumlah: 50000, Metode: core.MetodeTransfer, Catatan: "DP"}
	if err := db.TambahPembayaran(dp); err != nil {
		t.Fatalf("TambahPembayaran DP: %v", err)
	}
	salah := &core.Pembayaran{OrderID: ord.ID, Jumlah: 50000, Metode: core.MetodeQRIS, Catatan: "Salah klik"}
	if err := db.TambahPembayaran(salah); err != nil {
		t.Fatalf("TambahPembayaran salah: %v", err)
	}
	if err := db.BatalkanPembayaran(salah.ID, "Dobel input"); err != nil {
		t.Fatalf("BatalkanPembayaran: %v", err)
	}

	// Belum lunas (baru 50.000 dari 100.000) -> Selesai harus ditolak.
	if _, err := db.UbahStatusOrder(ord.ID, core.StatusSelesai, core.InputUbahStatus{Pengguna: "Kasir"}); err == nil {
		t.Fatal("order belum lunas seharusnya ditolak saat akan diselesaikan")
	}

	// Pelunasan 50.000 -> Selesai harus berhasil.
	lunas := &core.Pembayaran{OrderID: ord.ID, Jumlah: 50000, Metode: core.MetodeTunai, Catatan: "Pelunasan"}
	if err := db.TambahPembayaran(lunas); err != nil {
		t.Fatalf("TambahPembayaran pelunasan: %v", err)
	}
	if _, err := db.UbahStatusOrder(ord.ID, core.StatusSelesai, core.InputUbahStatus{Pengguna: "Kasir"}); err != nil {
		t.Fatalf("pindah ke Selesai setelah lunas: %v", err)
	}

	riwayat, err := db.DaftarRiwayatStatus(ord.ID)
	if err != nil {
		t.Fatalf("DaftarRiwayatStatus: %v", err)
	}
	// Awal + Menunggu ACC + Produksi + Siap Diambil + Selesai = 5 catatan.
	if len(riwayat) != 5 {
		t.Errorf("jumlah riwayat = %d, ingin 5", len(riwayat))
	}

	daftarBayar, err := db.DaftarPembayaran(ord.ID)
	if err != nil {
		t.Fatalf("DaftarPembayaran: %v", err)
	}
	// Data pembayaran yang dibatalkan tetap ada (tidak dihapus permanen).
	if len(daftarBayar) != 3 {
		t.Errorf("jumlah catatan pembayaran = %d, ingin 3", len(daftarBayar))
	}
	if sisa := core.HitungSisaBayar(ord.Total, daftarBayar); sisa != 0 {
		t.Errorf("sisa bayar = %d, ingin 0", sisa)
	}
}

func TestStorageBackupDanPemangkasan(t *testing.T) {
	dir := t.TempDir()
	pathDB := filepath.Join(dir, "utama.db")
	folderBackup := filepath.Join(dir, "backup")

	db, err := storage.Buka(pathDB)
	if err != nil {
		t.Fatalf("Buka file db: %v", err)
	}
	defer func() { _ = db.Tutup() }()

	if err := db.SimpanPelanggan(&core.Pelanggan{Nama: "Pelanggan Backup"}); err != nil {
		t.Fatalf("SimpanPelanggan: %v", err)
	}

	// Buat 2 file backup lama palsu agar kita bisa uji pemangkasan maksGenerasi = 2.
	if err := os.MkdirAll(folderBackup, 0o755); err != nil {
		t.Fatalf("mkdir backup: %v", err)
	}
	for _, nama := range []string{"dcprinting_20250101_000001.db", "dcprinting_20250102_000001.db"} {
		if err := os.WriteFile(filepath.Join(folderBackup, nama), []byte("lama"), 0o644); err != nil {
			t.Fatalf("tulis file backup lama: %v", err)
		}
	}

	hasilBackup, err := db.BackupDatabase(folderBackup, 2)
	if err != nil {
		t.Fatalf("BackupDatabase: %v", err)
	}

	entri, err := os.ReadDir(folderBackup)
	if err != nil {
		t.Fatalf("ReadDir backup: %v", err)
	}
	if len(entri) != 2 {
		t.Errorf("jumlah file backup = %d, ingin 2 setelah dipangkas", len(entri))
	}

	// Pastikan file backup benar-benar database SQLite valid yang berisi data pelanggan.
	dbPulih, err := storage.Buka(hasilBackup)
	if err != nil {
		t.Fatalf("buka file hasil backup: %v", err)
	}
	defer func() { _ = dbPulih.Tutup() }()

	hasilCari, err := dbPulih.CariPelanggan("Backup")
	if err != nil || len(hasilCari) != 1 {
		t.Errorf("data di database backup tidak ditemukan: len=%d err=%v", len(hasilCari), err)
	}
}
