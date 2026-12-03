package core

import (
	"errors"
	"fmt"
	"strings"
)

// MetodeBayarValid memeriksa apakah metode pembayaran termasuk metode yang didukung.
func MetodeBayarValid(m MetodeBayar) bool {
	switch m {
	case MetodeTunai, MetodeQRIS, MetodeTransfer:
		return true
	default:
		return false
	}
}

// ValidasiPembayaran memeriksa kebenaran data pembayaran sebelum disimpan.
func ValidasiPembayaran(p Pembayaran) error {
	if p.Jumlah <= 0 {
		return fmt.Errorf("jumlah pembayaran harus lebih dari 0, dapat %d", p.Jumlah)
	}
	if !MetodeBayarValid(p.Metode) {
		return fmt.Errorf("metode pembayaran tidak dikenal: %q", p.Metode)
	}
	return nil
}

// TotalTerbayar menjumlahkan semua pembayaran aktif (yang tidak dibatalkan).
func TotalTerbayar(daftar []Pembayaran) int64 {
	var total int64
	for _, p := range daftar {
		if !p.Dibatalkan {
			total += p.Jumlah
		}
	}
	return total
}

// HitungSisaBayar menghitung sisa tagihan order yang belum terbayar.
// Jika pembayaran sudah memenuhi atau melebihi total, sisa bayar adalah 0.
func HitungSisaBayar(totalOrder int64, daftar []Pembayaran) int64 {
	sisa := totalOrder - TotalTerbayar(daftar)
	if sisa < 0 {
		return 0
	}
	return sisa
}

// ApakahLunas mengembalikan true bila seluruh tagihan order sudah terbayar.
func ApakahLunas(totalOrder int64, daftar []Pembayaran) bool {
	if totalOrder < 0 {
		return false
	}
	return TotalTerbayar(daftar) >= totalOrder
}

// HitungKembalian menghitung uang kembalian untuk pembayaran tunai.
// Jika jumlah diterima kurang dari atau sama dengan tagihan (misalnya DP),
// kembalian bernilai 0.
func HitungKembalian(jumlahDiterima, tagihan int64) (int64, error) {
	if jumlahDiterima < 0 {
		return 0, fmt.Errorf("jumlah diterima tidak boleh negatif: %d", jumlahDiterima)
	}
	if tagihan < 0 {
		return 0, fmt.Errorf("tagihan tidak boleh negatif: %d", tagihan)
	}
	if jumlahDiterima <= tagihan {
		return 0, nil
	}
	return jumlahDiterima - tagihan, nil
}

// BatalkanPembayaran menandai pembayaran sebagai batal tanpa menghapus datanya.
// Alasan pembatalan wajib diisi untuk jejak audit kasir.
func BatalkanPembayaran(p *Pembayaran, alasan string) error {
	if p == nil {
		return errors.New("pembayaran tidak boleh nil")
	}
	if p.Dibatalkan {
		return errors.New("pembayaran sudah dibatalkan sebelumnya")
	}
	alasan = strings.TrimSpace(alasan)
	if alasan == "" {
		return errors.New("alasan pembatalan pembayaran wajib diisi")
	}
	p.Dibatalkan = true
	p.AlasanBatal = alasan
	return nil
}
