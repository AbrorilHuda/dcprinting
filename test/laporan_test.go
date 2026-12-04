package dcprinting_test

import (
	"testing"
	"time"

	"dcprinting/internal/core"
)

func TestPelangganMemberDanRingkasan(t *testing.T) {
	db := bukaDBTes(t)

	pel := &core.Pelanggan{
		Nama:         "Bambang Wijaya",
		Instansi:     "PT Sinar Grafika",
		NomorWA:      "081298765432",
		TipeMember:   core.MemberGold,
		DiskonPersen: 12,
		Catatan:      "Reseller rutin",
	}
	if err := db.SimpanPelanggan(pel); err != nil {
		t.Fatalf("SimpanPelanggan member: %v", err)
	}

	dapat, err := db.AmbilPelanggan(pel.ID)
	if err != nil {
		t.Fatalf("AmbilPelanggan: %v", err)
	}
	if dapat.TipeMember != core.MemberGold || dapat.DiskonPersen != 12 || dapat.Instansi != "PT Sinar Grafika" {
		t.Errorf("data member tidak sesuai: %+v", dapat)
	}
	if len(dapat.KodeMember) != 8 {
		t.Errorf("KodeMember = %q, ingin 8 digit angka acak", dapat.KodeMember)
	}

	// Pelanggan Reguler tidak diberi KodeMember.
	reg := &core.Pelanggan{Nama: "Tamu Reguler", TipeMember: core.MemberReguler}
	if err := db.SimpanPelanggan(reg); err != nil {
		t.Fatalf("SimpanPelanggan reguler: %v", err)
	}
	if reg.KodeMember != "" {
		t.Errorf("pelanggan reguler seharusnya tidak punya KodeMember, dapat %q", reg.KodeMember)
	}

	// Cari berdasarkan ID Member 8 digit dan instansi juga harus ketemu.
	hasilKode, err := db.CariPelanggan(dapat.KodeMember)
	if err != nil || len(hasilKode) != 1 || hasilKode[0].ID != pel.ID {
		t.Fatalf("CariPelanggan by KodeMember %q: len=%d err=%v", dapat.KodeMember, len(hasilKode), err)
	}
	hasil, err := db.CariPelanggan("Sinar Grafika")
	if err != nil || len(hasil) != 1 {
		t.Fatalf("CariPelanggan instansi: len=%d err=%v", len(hasil), err)
	}

	// Buat 2 order: 1 belum lunas (piutang 60rb), 1 dibatalkan (tidak boleh masuk ringkasan).
	ord1 := &core.Order{
		PelangganID:   pel.ID,
		NamaPelanggan: pel.Nama,
		Status:        core.StatusProduksi,
		Items:         []core.ItemOrder{{NamaProduk: "Banner", Qty: 1, HargaSatuan: 100000, Subtotal: 100000}},
	}
	if err := db.BuatOrder(ord1, "Kasir"); err != nil {
		t.Fatalf("BuatOrder 1: %v", err)
	}
	if err := db.TambahPembayaran(&core.Pembayaran{OrderID: ord1.ID, Jumlah: 40000, Metode: core.MetodeQRIS}); err != nil {
		t.Fatalf("TambahPembayaran DP: %v", err)
	}

	ordBatal := &core.Order{
		PelangganID:   pel.ID,
		NamaPelanggan: pel.Nama,
		Status:        core.StatusDesain,
		Items:         []core.ItemOrder{{NamaProduk: "Print", Qty: 1, HargaSatuan: 50000, Subtotal: 50000}},
	}
	if err := db.BuatOrder(ordBatal, "Kasir"); err != nil {
		t.Fatalf("BuatOrder batal: %v", err)
	}
	if _, err := db.UbahStatusOrder(ordBatal.ID, core.StatusBatal, core.InputUbahStatus{Catatan: "Cancel"}); err != nil {
		t.Fatalf("UbahStatusOrder batal: %v", err)
	}

	ringkas, err := db.RingkasanPelanggan(pel.ID)
	if err != nil {
		t.Fatalf("RingkasanPelanggan: %v", err)
	}
	if ringkas.JumlahOrder != 1 || ringkas.TotalBelanja != 100000 || ringkas.TotalPiutang != 60000 {
		t.Errorf("ringkasan pelanggan = %+v, ingin {1, 100000, 60000}", ringkas)
	}
}

func TestLaporanHarianMingguanBulananTahunan(t *testing.T) {
	db := bukaDBTes(t)
	wib := time.FixedZone("WIB", 7*3600)

	// Tanggal tes: Rabu, 3 Des 2026 dan Kamis, 4 Des 2026, serta 1 order di Januari 2026.
	tglJan := time.Date(2026, 1, 15, 10, 0, 0, 0, wib)
	tglDes3 := time.Date(2026, 12, 3, 11, 0, 0, 0, wib)
	tglDes4 := time.Date(2026, 12, 4, 14, 0, 0, 0, wib)

	// Order 1: Januari, Rp200.000, lunas Transfer.
	o1 := &core.Order{
		NamaPelanggan: "Pelanggan Jan",
		Status:        core.StatusSelesai,
		DibuatPada:    tglJan.UTC(),
		Items:         []core.ItemOrder{{NamaProduk: "Banner", Qty: 1, HargaSatuan: 200000, Subtotal: 200000}},
	}
	if err := db.BuatOrder(o1, "Kasir"); err != nil {
		t.Fatalf("BuatOrder o1: %v", err)
	}
	if err := db.TambahPembayaran(&core.Pembayaran{OrderID: o1.ID, Jumlah: 200000, Metode: core.MetodeTransfer, Waktu: tglJan.UTC()}); err != nil {
		t.Fatalf("bayar o1: %v", err)
	}

	// Order 2: 3 Des, Rp100.000, DP Tunai Rp40.000 (sisa piutang Rp60.000) + 1 bayar dibatalkan.
	o2 := &core.Order{
		NamaPelanggan: "Pelanggan Des 3",
		Status:        core.StatusProduksi,
		DibuatPada:    tglDes3.UTC(),
		Items:         []core.ItemOrder{{NamaProduk: "Print", Qty: 1, HargaSatuan: 100000, Subtotal: 100000}},
	}
	if err := db.BuatOrder(o2, "Kasir"); err != nil {
		t.Fatalf("BuatOrder o2: %v", err)
	}
	if err := db.TambahPembayaran(&core.Pembayaran{OrderID: o2.ID, Jumlah: 40000, Metode: core.MetodeTunai, Waktu: tglDes3.UTC()}); err != nil {
		t.Fatalf("bayar o2: %v", err)
	}
	bayarSalah := &core.Pembayaran{OrderID: o2.ID, Jumlah: 50000, Metode: core.MetodeQRIS, Waktu: tglDes3.UTC()}
	if err := db.TambahPembayaran(bayarSalah); err != nil {
		t.Fatalf("bayar salah: %v", err)
	}
	if err := db.BatalkanPembayaran(bayarSalah.ID, "Dobel"); err != nil {
		t.Fatalf("batal bayar salah: %v", err)
	}

	// Order 3: 4 Des, Rp75.000, lunas QRIS.
	o3 := &core.Order{
		NamaPelanggan: "Pelanggan Des 4",
		Status:        core.StatusSelesai,
		DibuatPada:    tglDes4.UTC(),
		Items:         []core.ItemOrder{{NamaProduk: "Kartu Nama", Qty: 1, HargaSatuan: 75000, Subtotal: 75000}},
	}
	if err := db.BuatOrder(o3, "Kasir"); err != nil {
		t.Fatalf("BuatOrder o3: %v", err)
	}
	if err := db.TambahPembayaran(&core.Pembayaran{OrderID: o3.ID, Jumlah: 75000, Metode: core.MetodeQRIS, Waktu: tglDes4.UTC()}); err != nil {
		t.Fatalf("bayar o3: %v", err)
	}

	// Order 4: 4 Des, BATAL (Rp500.000 tidak boleh masuk omzet/piutang).
	o4 := &core.Order{
		NamaPelanggan: "Pelanggan Batal",
		Status:        core.StatusDesain,
		DibuatPada:    tglDes4.UTC(),
		Items:         []core.ItemOrder{{NamaProduk: "Spanduk", Qty: 1, HargaSatuan: 500000, Subtotal: 500000}},
	}
	if err := db.BuatOrder(o4, "Kasir"); err != nil {
		t.Fatalf("BuatOrder o4: %v", err)
	}
	if _, err := db.UbahStatusOrder(o4.ID, core.StatusBatal, core.InputUbahStatus{Catatan: "Batal"}); err != nil {
		t.Fatalf("batal o4: %v", err)
	}

	// 1. Cek Harian 3 Des 2026.
	mH, sH := core.RentangHari(tglDes3, wib)
	rHari, err := db.RingkasanPendapatanPeriode(mH, sH)
	if err != nil {
		t.Fatalf("Ringkasan Harian: %v", err)
	}
	if rHari.JumlahOrder != 1 || rHari.TotalOmzet != 100000 || rHari.UangMasukTunai != 40000 || rHari.TotalPiutang != 60000 {
		t.Errorf("ringkasan harian 3 Des tidak sesuai: %+v", rHari)
	}

	// 2. Cek Mingguan (minggu 30 Nov - 6 Des 2026: o2 + o3).
	barisMinggu, rMinggu, err := db.RekapMingguanPerHari(tglDes4, wib)
	if err != nil {
		t.Fatalf("RekapMingguanPerHari: %v", err)
	}
	if len(barisMinggu) != 7 {
		t.Fatalf("jumlah hari minggu = %d, ingin 7", len(barisMinggu))
	}
	if rMinggu.JumlahOrder != 2 || rMinggu.TotalOmzet != 175000 || rMinggu.TotalUangMasuk != 115000 || rMinggu.TotalPiutang != 60000 {
		t.Errorf("ringkasan mingguan tidak sesuai: %+v", rMinggu)
	}

	// 3. Cek Rekap 1 Tahun 2026 (12 bulan: o1 + o2 + o3).
	barisTahun, rTahun, err := db.RekapTahunanPerBulan(2026, wib)
	if err != nil {
		t.Fatalf("RekapTahunanPerBulan: %v", err)
	}
	if len(barisTahun) != 12 {
		t.Fatalf("jumlah bulan = %d, ingin 12", len(barisTahun))
	}
	if rTahun.JumlahOrder != 3 || rTahun.TotalOmzet != 375000 || rTahun.TotalUangMasuk != 315000 || rTahun.TotalPiutang != 60000 {
		t.Errorf("ringkasan 1 tahun tidak sesuai: %+v", rTahun)
	}
	if barisTahun[0].TotalOmzet != 200000 || barisTahun[11].TotalOmzet != 175000 {
		t.Errorf("rincian Jan/Des tidak sesuai: Jan=%d Des=%d", barisTahun[0].TotalOmzet, barisTahun[11].TotalOmzet)
	}
}
