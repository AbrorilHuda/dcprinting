package core

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// InputUbahStatus berisi informasi pendukung saat memindahkan status order.
type InputUbahStatus struct {
	Waktu      time.Time
	Pengguna   string
	NamaACC    string
	Catatan    string
	SudahLunas bool
}

// BisaPindahStatus memeriksa apakah perpindahan dari satu status ke status lain
// diperbolehkan sesuai alur produksi di PRD.
func BisaPindahStatus(dari, ke StatusOrder) bool {
	if dari == ke {
		return false
	}

	switch dari {
	case StatusDesain:
		return ke == StatusMenungguACC || ke == StatusProduksi || ke == StatusBatal
	case StatusMenungguACC:
		return ke == StatusDesain || ke == StatusProduksi || ke == StatusBatal
	case StatusProduksi:
		return ke == StatusSiapDiambil || ke == StatusBatal
	case StatusSiapDiambil:
		return ke == StatusSelesai || ke == StatusBatal
	default:
		// Status Selesai dan Batal bersifat final.
		return false
	}
}

// UbahStatus memindahkan status order sesuai aturan bisnis dan mengembalikan
// catatan RiwayatStatus untuk disimpan.
func UbahStatus(order *Order, ke StatusOrder, in InputUbahStatus) (RiwayatStatus, error) {
	if order == nil {
		return RiwayatStatus{}, errors.New("order tidak boleh nil")
	}
	if !BisaPindahStatus(order.Status, ke) {
		return RiwayatStatus{}, fmt.Errorf("tidak bisa memindahkan status dari %q ke %q", order.Status, ke)
	}

	catatan := strings.TrimSpace(in.Catatan)
	namaACC := strings.TrimSpace(in.NamaACC)

	if ke == StatusBatal && catatan == "" {
		return RiwayatStatus{}, errors.New("alasan pembatalan wajib diisi")
	}
	if order.Status == StatusMenungguACC && ke == StatusProduksi && namaACC == "" {
		return RiwayatStatus{}, errors.New("nama pelanggan yang menyetujui (ACC) wajib diisi")
	}
	if ke == StatusSelesai && !in.SudahLunas {
		return RiwayatStatus{}, errors.New("order belum lunas tidak dapat ditandai selesai")
	}

	waktu := in.Waktu.UTC()
	if waktu.IsZero() {
		waktu = time.Now().UTC()
	}

	dari := order.Status
	order.Status = ke
	order.DiubahPada = waktu
	if ke == StatusProduksi {
		// Setelah masuk produksi, harga terkunci agar perubahan tarif tidak mengubah total order.
		order.HargaTerkunci = true
	}
	if ke == StatusBatal {
		order.AlasanBatal = catatan
	}

	return RiwayatStatus{
		OrderID:  order.ID,
		Dari:     dari,
		Ke:       ke,
		Waktu:    waktu,
		Pengguna: strings.TrimSpace(in.Pengguna),
		NamaACC:  namaACC,
		Catatan:  catatan,
	}, nil
}

// BolehEditLangsung mengembalikan true jika item dan harga order masih boleh
// diubah langsung tanpa perlu catatan penyesuaian (sebelum status Produksi).
func BolehEditLangsung(status StatusOrder) bool {
	return status == StatusDesain || status == StatusMenungguACC
}

// ApakahTelat mengembalikan true bila deadline sudah terlewat dan order belum
// mencapai status Siap Diambil, Selesai, atau Batal.
func ApakahTelat(status StatusOrder, deadline, sekarang time.Time) bool {
	if deadline.IsZero() {
		return false
	}
	switch status {
	case StatusDesain, StatusMenungguACC, StatusProduksi:
		return sekarang.After(deadline)
	default:
		return false
	}
}
