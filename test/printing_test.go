package dcprinting_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dcprinting/internal/core"
	"dcprinting/internal/printing"
)

func contohDataCetak() printing.DataCetak {
	wib := time.FixedZone("WIB", 7*3600)
	return printing.DataCetak{
		Toko: printing.InfoToko{
			Nama:    "DC Printing",
			Alamat:  "Jl. Contoh Raya No. 10",
			Telepon: "0812-0000-1111",
		},
		Order: core.Order{
			Nomor:         "ORD-0012",
			NamaPelanggan: "Budi Santoso",
			Deadline:      time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC), // 16:30 WIB
			DibuatPada:    time.Date(2026, 12, 3, 2, 15, 0, 0, time.UTC), // 09:15 WIB
			FolderPath:    `\\PC-SERVER\Order\2026-12\ORD-0012_Budi_Santoso`,
			Catatan:       "Mata ayam 4 sudut",
			Diskon:        10000,
			AlasanDiskon:  "Langganan",
			Total:         115000,
			Items: []core.ItemOrder{
				{
					NamaProduk:  "Spanduk Flexi",
					Deskripsi:   "Flexi 280gr + Mata Ayam",
					PanjangCm:   200,
					LebarCm:     100,
					Qty:         1,
					HargaSatuan: 50000,
					Subtotal:    50000,
				},
				{
					NamaProduk:  "Kartu Nama",
					Deskripsi:   "Art Carton 260gr",
					Qty:         2,
					HargaSatuan: 37500,
					Subtotal:    75000,
				},
			},
		},
		Pembayaran: []core.Pembayaran{
			{Jumlah: 50000, Metode: core.MetodeQRIS, Waktu: time.Date(2026, 12, 3, 2, 20, 0, 0, time.UTC)},
			{Jumlah: 20000, Metode: core.MetodeTunai, Dibatalkan: true, AlasanBatal: "Salah input"},
		},
		Kasir:       "Rina",
		NomorWA:     "0812-3456-7890",
		KodeMember:  "48291736",
		TipeMember:  core.MemberGold,
		NamaACC:     "Budi Santoso",
		WaktuACC:    time.Date(2026, 12, 3, 4, 20, 0, 0, time.UTC), // 11:20 WIB
		LebarKertas: printing.LebarKertas58mm,
		LokasiWaktu: wib,
	}
}

func TestBuatNota58mmDanSalinan(t *testing.T) {
	data := contohDataCetak()
	doc, err := printing.BuatNota(data)
	if err != nil {
		t.Fatalf("BuatNota: %v", err)
	}
	if doc.LebarKolom() != 32 {
		t.Errorf("lebar kolom 58mm = %d, ingin 32", doc.LebarKolom())
	}

	teks := doc.Teks()
	wajibAda := []string{
		"DC PRINTING",
		"#ORD-0012",
		"Budi Santoso",
		"ID MEMBER:",
		"48291736 (Gold)",
		"Spanduk Flexi",
		"200 x 100 cm",
		"Rp115.000",
		"BAYAR (QRIS):",
		"Rp50.000",
		"SISA TAGIHAN PELUNASAN:",
		"Rp65.000",
		"04/12/2026 16:30",
	}
	for _, s := range wajibAda {
		if !strings.Contains(teks, s) {
			t.Errorf("nota tidak memuat %q\n--- TEKS ---\n%s", s, teks)
		}
	}
	if strings.Contains(teks, "SALINAN") {
		t.Error("nota asli tidak boleh bertanda SALINAN")
	}

	raw := doc.Bytes()
	if !bytes.HasPrefix(raw, []byte{0x1B, 0x40}) {
		t.Error("aliran ESC/POS seharusnya diawali ESC @ (init)")
	}
	if !bytes.HasSuffix(raw, []byte{0x1D, 0x56, 0x42, 0x00}) {
		t.Error("aliran ESC/POS seharusnya diakhiri perintah potong kertas")
	}

	// Uji cetak ulang (salinan) dan status lunas di kertas 80 mm.
	data.Salinan = true
	data.LebarKertas = printing.LebarKertas80mm
	data.Pembayaran = append(data.Pembayaran, core.Pembayaran{Jumlah: 65000, Metode: core.MetodeTunai})
	docSalinan, err := printing.BuatNota(data)
	if err != nil {
		t.Fatalf("BuatNota salinan: %v", err)
	}
	if docSalinan.LebarKolom() != 48 {
		t.Errorf("lebar kolom 80mm = %d, ingin 48", docSalinan.LebarKolom())
	}
	if !strings.Contains(docSalinan.Teks(), "SALINAN NOTA") || !strings.Contains(docSalinan.Teks(), "STATUS: LUNAS") {
		t.Errorf("nota salinan lunas tidak sesuai:\n%s", docSalinan.Teks())
	}
}

func TestBuatNotaLangsungSelesaiDanKembalian(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	data := printing.DataCetak{
		Toko: printing.InfoToko{Nama: "DC Printing"},
		Order: core.Order{
			Nomor:         "ORD-0020",
			NamaPelanggan: "Pelanggan Umum",
			Status:        core.StatusSelesai,
			Total:         25000,
			DibuatPada:    time.Date(2026, 12, 3, 4, 0, 0, 0, time.UTC),
			Items: []core.ItemOrder{
				{NamaProduk: "Banner Flexi 280gr", PanjangCm: 100, LebarCm: 100, Qty: 1, HargaSatuan: 25000, Subtotal: 25000},
			},
		},
		Pembayaran: []core.Pembayaran{
			{
				Jumlah:       25000,
				UangDiterima: 50000,
				Kembalian:    25000,
				Metode:       core.MetodeTunai,
				Waktu:        time.Date(2026, 12, 3, 4, 0, 0, 0, time.UTC),
			},
		},
		LebarKertas: printing.LebarKertas58mm,
		LokasiWaktu: wib,
	}

	doc, err := printing.BuatNota(data)
	if err != nil {
		t.Fatalf("BuatNota langsung selesai: %v", err)
	}
	teks := doc.Teks()
	for _, wajib := range []string{"Pelanggan Umum", "BAYAR (Tunai):", "Rp50.000", "KEMBALIAN:", "Rp25.000", "STATUS: LUNAS", "Pesanan telah diterima"} {
		if !strings.Contains(teks, wajib) {
			t.Errorf("nota langsung selesai tidak memuat %q\n--- TEKS ---\n%s", wajib, teks)
		}
	}
	for _, larang := range []string{"DEADLINE ESTIMASI AMBIL", "syarat pengambilan"} {
		if strings.Contains(teks, larang) {
			t.Errorf("nota order selesai tidak boleh memuat %q\n--- TEKS ---\n%s", larang, teks)
		}
	}
}

func TestBuatSPKTanpaHargaDanDeadlineBesar(t *testing.T) {
	data := contohDataCetak()
	doc, err := printing.BuatSPK(data)
	if err != nil {
		t.Fatalf("BuatSPK: %v", err)
	}

	teks := doc.Teks()
	wajibAda := []string{
		"LEMBAR SPK MESIN",
		"TARGET DEADLINE SELESAI:",
		"16:30",
		"04/12/2026",
		"#ORD-0012",
		"[OK] Budi Santoso (11:20)",
		"JOB 1: SPANDUK FLEXI",
		"200 x 100 cm",
		"Mata ayam 4 sudut",
		`\\PC-SERVER\Order\2026-12\ORD-00`,
		`12_Budi_Santoso`,
		"PARAF OPERATOR & QC:",
	}
	for _, s := range wajibAda {
		if !strings.Contains(teks, s) {
			t.Errorf("SPK tidak memuat %q\n--- TEKS ---\n%s", s, teks)
		}
	}

	// PRD 7.7: SPK tidak boleh mencantumkan harga sama sekali.
	terlarang := []string{"Rp", "115.000", "50.000", "75.000", "65.000", "Diskon"}
	for _, s := range terlarang {
		if strings.Contains(teks, s) {
			t.Errorf("SPK tidak boleh memuat informasi harga %q\n--- TEKS ---\n%s", s, teks)
		}
	}

	// Pastikan ada perintah ESC/POS double-size (GS ! 0x11) untuk deadline besar.
	if !bytes.Contains(doc.Bytes(), []byte{0x1D, 0x21, 0x11}) {
		t.Error("SPK seharusnya memakai perintah huruf besar (GS ! 0x11) untuk deadline")
	}

	// Uji SimpanPratinjau.
	pathPratinjau := filepath.Join(t.TempDir(), "spk_preview.txt")
	if err := printing.SimpanPratinjau(pathPratinjau, teks); err != nil {
		t.Fatalf("SimpanPratinjau: %v", err)
	}
	isi, err := os.ReadFile(pathPratinjau)
	if err != nil || string(isi) != teks {
		t.Errorf("isi file pratinjau tidak cocok: err=%v", err)
	}
}
