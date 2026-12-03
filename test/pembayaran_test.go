package dcprinting_test

import (
	"testing"

	"dcprinting/internal/core"
)

func TestPembayaranDanSisaBayar(t *testing.T) {
	daftar := []core.Pembayaran{
		{ID: 1, Jumlah: 50000, Metode: core.MetodeTunai},
		{ID: 2, Jumlah: 25000, Metode: core.MetodeQRIS, Dibatalkan: true, AlasanBatal: "Salah nominal"},
		{ID: 3, Jumlah: 30000, Metode: core.MetodeTransfer},
	}

	if got := core.TotalTerbayar(daftar); got != 80000 {
		t.Errorf("TotalTerbayar = %d, ingin 80000", got)
	}
	if got := core.HitungSisaBayar(100000, daftar); got != 20000 {
		t.Errorf("HitungSisaBayar = %d, ingin 20000", got)
	}
	if core.ApakahLunas(100000, daftar) {
		t.Error("seharusnya belum lunas")
	}

	daftar = append(daftar, core.Pembayaran{ID: 4, Jumlah: 20000, Metode: core.MetodeTunai})
	if got := core.HitungSisaBayar(100000, daftar); got != 0 {
		t.Errorf("HitungSisaBayar setelah lunas = %d, ingin 0", got)
	}
	if !core.ApakahLunas(100000, daftar) {
		t.Error("seharusnya sudah lunas")
	}
}

func TestHitungKembalian(t *testing.T) {
	kasus := []struct {
		nama     string
		diterima int64
		tagihan  int64
		ingin    int64
		inginErr bool
	}{
		{"uang pas", 50000, 50000, 0, false},
		{"bayar DP kurang dari tagihan", 20000, 50000, 0, false},
		{"uang lebih ada kembalian", 100000, 75000, 25000, false},
		{"diterima negatif error", -1000, 50000, 0, true},
		{"tagihan negatif error", 50000, -1000, 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got, err := core.HitungKembalian(k.diterima, k.tagihan)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if got != k.ingin {
				t.Errorf("dapat %d, ingin %d", got, k.ingin)
			}
		})
	}
}

func TestValidasiDanBatalkanPembayaran(t *testing.T) {
	if err := core.ValidasiPembayaran(core.Pembayaran{Jumlah: 10000, Metode: core.MetodeQRIS}); err != nil {
		t.Fatalf("pembayaran valid malah error: %v", err)
	}
	if err := core.ValidasiPembayaran(core.Pembayaran{Jumlah: 0, Metode: core.MetodeTunai}); err == nil {
		t.Error("jumlah 0 seharusnya error")
	}
	if err := core.ValidasiPembayaran(core.Pembayaran{Jumlah: 10000, Metode: "Kripto"}); err == nil {
		t.Error("metode tak dikenal seharusnya error")
	}

	p := &core.Pembayaran{ID: 1, Jumlah: 50000, Metode: core.MetodeTunai}
	if err := core.BatalkanPembayaran(p, "   "); err == nil {
		t.Error("pembatalan tanpa alasan seharusnya error")
	}
	if err := core.BatalkanPembayaran(p, "Salah input metode"); err != nil {
		t.Fatalf("pembatalan valid malah error: %v", err)
	}
	if !p.Dibatalkan || p.AlasanBatal != "Salah input metode" {
		t.Errorf("status pembayaran tidak terbarui: %+v", p)
	}
	if err := core.BatalkanPembayaran(p, "Batal lagi"); err == nil {
		t.Error("pembatalan kedua kali seharusnya error")
	}
}
