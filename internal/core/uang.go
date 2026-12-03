package core

import (
	"strconv"
	"strings"
)

const kelipatanPembulatan int64 = 100

// FormatRupiah memformat bilangan bulat Rupiah menjadi string seperti "Rp1.250.000".
func FormatRupiah(jumlah int64) string {
	negatif := jumlah < 0
	if negatif {
		jumlah = -jumlah
	}

	angka := strconv.FormatInt(jumlah, 10)
	panjang := len(angka)

	var b strings.Builder
	if negatif {
		b.WriteString("-Rp")
	} else {
		b.WriteString("Rp")
	}

	sisaAwal := panjang % 3
	if sisaAwal > 0 {
		b.WriteString(angka[:sisaAwal])
		if panjang > sisaAwal {
			b.WriteByte('.')
		}
	}

	for i := sisaAwal; i < panjang; i += 3 {
		b.WriteString(angka[i : i+3])
		if i+3 < panjang {
			b.WriteByte('.')
		}
	}

	return b.String()
}

// BulatkanKeAtasRatusan membulatkan nominal ke atas ke kelipatan Rp100 terdekat
// agar tidak ada angka ganjil kecil di nota kasir.
// ASUMSI: Aturan pembulatan ke atas Rp100 belum dikonfirmasi owner (lihat Pertanyaan Terbuka #2 di PRD.md).
func BulatkanKeAtasRatusan(jumlah int64) int64 {
	if jumlah <= 0 {
		return 0
	}
	sisa := jumlah % kelipatanPembulatan
	if sisa == 0 {
		return jumlah
	}
	return jumlah + (kelipatanPembulatan - sisa)
}
