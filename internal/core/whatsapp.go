package core

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const panjangMinimalNomorWA = 9

// JenisPesanWA menentukan template pesan WhatsApp yang akan dibuat.
type JenisPesanWA string

const (
	PesanACC            JenisPesanWA = "ACC"
	PesanSiapDiambil    JenisPesanWA = "Siap Diambil"
	PesanPengingatBayar JenisPesanWA = "Pengingat Bayar"
)

// DataPesanWA berisi variabel yang disisipkan ke dalam template pesan WhatsApp.
type DataPesanWA struct {
	NamaPelanggan string
	NomorOrder    string
	SisaBayar     int64
}

// NormalisasiNomorWA membersihkan karakter pemisah dan mengubah nomor telepon
// Indonesia ke format internasional awalan 62 untuk tautan wa.me.
func NormalisasiNomorWA(nomor string) (string, error) {
	var digit strings.Builder
	for _, r := range nomor {
		if r >= '0' && r <= '9' {
			digit.WriteRune(r)
		}
	}

	hasil := digit.String()
	if hasil == "" {
		return "", errors.New("nomor WhatsApp kosong")
	}

	if strings.HasPrefix(hasil, "0") {
		hasil = "62" + hasil[1:]
	} else if strings.HasPrefix(hasil, "8") {
		hasil = "62" + hasil
	}

	if !strings.HasPrefix(hasil, "62") || len(hasil) < panjangMinimalNomorWA {
		return "", fmt.Errorf("format nomor WhatsApp tidak valid: %q", nomor)
	}
	return hasil, nil
}

// BuatLinkWA menghasilkan tautan click-to-chat WhatsApp (https://wa.me/...).
func BuatLinkWA(nomor, pesan string) (string, error) {
	nomorBersih, err := NormalisasiNomorWA(nomor)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(pesan) == "" {
		return fmt.Sprintf("https://wa.me/%s", nomorBersih), nil
	}
	return fmt.Sprintf("https://wa.me/%s?text=%s", nomorBersih, url.QueryEscape(pesan)), nil
}

// TemplatePesanWA menghasilkan teks pesan standar bahasa Indonesia untuk pelanggan.
func TemplatePesanWA(jenis JenisPesanWA, data DataPesanWA) string {
	nama := strings.TrimSpace(data.NamaPelanggan)
	if nama == "" {
		nama = "Pelanggan"
	}

	switch jenis {
	case PesanACC:
		return fmt.Sprintf(
			"Halo Kak %s, desain untuk pesanan %s sudah siap. Mohon dicek dan dikonfirmasi ACC agar bisa segera kami cetak. Terima kasih.",
			nama, data.NomorOrder,
		)
	case PesanSiapDiambil:
		if data.SisaBayar > 0 {
			return fmt.Sprintf(
				"Halo Kak %s, pesanan %s sudah selesai dan siap diambil. Sisa pembayaran: %s. Terima kasih.",
				nama, data.NomorOrder, FormatRupiah(data.SisaBayar),
			)
		}
		return fmt.Sprintf(
			"Halo Kak %s, pesanan %s sudah selesai dan siap diambil. Terima kasih.",
			nama, data.NomorOrder,
		)
	case PesanPengingatBayar:
		return fmt.Sprintf(
			"Halo Kak %s, kami menginformasikan pesanan %s masih memiliki sisa pembayaran sebesar %s. Terima kasih.",
			nama, data.NomorOrder, FormatRupiah(data.SisaBayar),
		)
	default:
		return fmt.Sprintf("Halo Kak %s, terkait pesanan %s.", nama, data.NomorOrder)
	}
}
