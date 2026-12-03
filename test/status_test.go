package dcprinting_test

import (
	"testing"
	"time"

	"dcprinting/internal/core"
)

func TestBisaPindahStatus(t *testing.T) {
	kasus := []struct {
		nama  string
		dari  core.StatusOrder
		ke    core.StatusOrder
		ingin bool
	}{
		{"desain ke menunggu acc", core.StatusDesain, core.StatusMenungguACC, true},
		{"desain langsung ke produksi", core.StatusDesain, core.StatusProduksi, true},
		{"menunggu acc revisi ke desain", core.StatusMenungguACC, core.StatusDesain, true},
		{"menunggu acc ke produksi", core.StatusMenungguACC, core.StatusProduksi, true},
		{"produksi ke siap diambil", core.StatusProduksi, core.StatusSiapDiambil, true},
		{"siap diambil ke selesai", core.StatusSiapDiambil, core.StatusSelesai, true},
		{"batal dari desain", core.StatusDesain, core.StatusBatal, true},
		{"batal dari produksi", core.StatusProduksi, core.StatusBatal, true},
		{"tidak boleh lompat desain ke selesai", core.StatusDesain, core.StatusSelesai, false},
		{"tidak boleh mundur produksi ke desain", core.StatusProduksi, core.StatusDesain, false},
		{"selesai tidak bisa berubah", core.StatusSelesai, core.StatusBatal, false},
		{"batal tidak bisa berubah", core.StatusBatal, core.StatusDesain, false},
		{"status sama ditolak", core.StatusDesain, core.StatusDesain, false},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if hasil := core.BisaPindahStatus(k.dari, k.ke); hasil != k.ingin {
				t.Errorf("BisaPindahStatus(%q, %q) = %v, ingin %v", k.dari, k.ke, hasil, k.ingin)
			}
		})
	}
}

func TestUbahStatus(t *testing.T) {
	waktuTes := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	t.Run("ACC mengunci harga dan mencatat nama ACC", func(t *testing.T) {
		ord := &core.Order{ID: 1, Status: core.StatusMenungguACC}
		riwayat, err := core.UbahStatus(ord, core.StatusProduksi, core.InputUbahStatus{
			Waktu:    waktuTes,
			Pengguna: "Kasir",
			NamaACC:  "Budi",
			Catatan:  "ACC via WA",
		})
		if err != nil {
			t.Fatalf("error tak terduga: %v", err)
		}
		if ord.Status != core.StatusProduksi {
			t.Errorf("status = %q, ingin %q", ord.Status, core.StatusProduksi)
		}
		if !ord.HargaTerkunci {
			t.Error("harga seharusnya terkunci setelah masuk Produksi")
		}
		if riwayat.NamaACC != "Budi" || riwayat.Dari != core.StatusMenungguACC || riwayat.Ke != core.StatusProduksi {
			t.Errorf("riwayat tidak sesuai: %+v", riwayat)
		}
	})

	t.Run("ACC tanpa nama pelanggan ditolak", func(t *testing.T) {
		ord := &core.Order{ID: 1, Status: core.StatusMenungguACC}
		_, err := core.UbahStatus(ord, core.StatusProduksi, core.InputUbahStatus{Waktu: waktuTes})
		if err == nil {
			t.Fatal("seharusnya error jika NamaACC kosong")
		}
		if ord.Status != core.StatusMenungguACC {
			t.Errorf("status tidak boleh berubah saat error")
		}
	})

	t.Run("selesai sebelum lunas ditolak", func(t *testing.T) {
		ord := &core.Order{ID: 1, Status: core.StatusSiapDiambil}
		_, err := core.UbahStatus(ord, core.StatusSelesai, core.InputUbahStatus{Waktu: waktuTes, SudahLunas: false})
		if err == nil {
			t.Fatal("seharusnya error jika belum lunas")
		}
	})

	t.Run("selesai setelah lunas berhasil", func(t *testing.T) {
		ord := &core.Order{ID: 1, Status: core.StatusSiapDiambil}
		_, err := core.UbahStatus(ord, core.StatusSelesai, core.InputUbahStatus{Waktu: waktuTes, SudahLunas: true})
		if err != nil {
			t.Fatalf("error tak terduga: %v", err)
		}
		if ord.Status != core.StatusSelesai {
			t.Errorf("status = %q, ingin %q", ord.Status, core.StatusSelesai)
		}
	})

	t.Run("batal wajib alasan", func(t *testing.T) {
		ord := &core.Order{ID: 1, Status: core.StatusDesain}
		if _, err := core.UbahStatus(ord, core.StatusBatal, core.InputUbahStatus{Waktu: waktuTes}); err == nil {
			t.Fatal("seharusnya error jika alasan batal kosong")
		}
		if _, err := core.UbahStatus(ord, core.StatusBatal, core.InputUbahStatus{Waktu: waktuTes, Catatan: "Pelanggan cancel"}); err != nil {
			t.Fatalf("error tak terduga: %v", err)
		}
		if ord.AlasanBatal != "Pelanggan cancel" {
			t.Errorf("alasan batal = %q, ingin %q", ord.AlasanBatal, "Pelanggan cancel")
		}
	})
}

func TestBolehEditLangsungDanApakahTelat(t *testing.T) {
	if !core.BolehEditLangsung(core.StatusDesain) || !core.BolehEditLangsung(core.StatusMenungguACC) {
		t.Error("Desain dan Menunggu ACC seharusnya boleh diedit langsung")
	}
	if core.BolehEditLangsung(core.StatusProduksi) || core.BolehEditLangsung(core.StatusSiapDiambil) || core.BolehEditLangsung(core.StatusSelesai) {
		t.Error("Produksi ke atas tidak boleh diedit langsung")
	}

	deadline := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	sebelum := deadline.Add(-1 * time.Hour)
	sesudah := deadline.Add(1 * time.Minute)

	if core.ApakahTelat(core.StatusProduksi, deadline, sebelum) {
		t.Error("belum melewati deadline seharusnya tidak telat")
	}
	if !core.ApakahTelat(core.StatusProduksi, deadline, sesudah) {
		t.Error("melewati deadline saat Produksi seharusnya telat")
	}
	if core.ApakahTelat(core.StatusSiapDiambil, deadline, sesudah) {
		t.Error("sudah Siap Diambil seharusnya tidak ditandai telat")
	}
	if core.ApakahTelat(core.StatusBatal, deadline, sesudah) {
		t.Error("order Batal seharusnya tidak ditandai telat")
	}
	if core.ApakahTelat(core.StatusDesain, time.Time{}, sesudah) {
		t.Error("order tanpa deadline seharusnya tidak telat")
	}
}
