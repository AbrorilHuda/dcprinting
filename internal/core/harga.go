package core

import (
	"errors"
	"fmt"
	"strings"
)

const cm2PerM2 int64 = 10_000

// HitungHargaBertingkat menghitung harga satuan dan subtotal untuk produk
// dengan tarif bertingkat berdasarkan rentang jumlah (misalnya 1-10, 11-50, 51+).
// QtyMax == 0 menandakan rentang terbuka tanpa batas atas.
func HitungHargaBertingkat(qty int, daftarTarif []Tarif) (hargaSatuan int64, subtotal int64, err error) {
	if qty <= 0 {
		return 0, 0, fmt.Errorf("jumlah harus lebih dari 0, dapat %d", qty)
	}
	if len(daftarTarif) == 0 {
		return 0, 0, errors.New("daftar tarif bertingkat kosong")
	}

	for _, t := range daftarTarif {
		if qty >= t.QtyMin && (t.QtyMax == 0 || qty <= t.QtyMax) {
			if t.HargaSatuan < 0 {
				return 0, 0, fmt.Errorf("harga satuan tidak boleh negatif: %d", t.HargaSatuan)
			}
			return t.HargaSatuan, t.HargaSatuan * int64(qty), nil
		}
	}

	return 0, 0, fmt.Errorf("tidak ada tarif yang cocok untuk jumlah %d", qty)
}

// HitungHargaPerMeter menghitung harga satu lembar bahan yang dijual per m²
// (banner, spanduk, stiker vinyl). Luas di bawah minimal tetap ditagih sebesar
// minimal agar rugi bahan tertutup.
// ASUMSI: Minimal charge berlaku per item/lembar dan hasil dibulatkan ke atas ke Rp100.
func HitungHargaPerMeter(panjangCm, lebarCm int, hargaPerM2, minimal int64) (int64, error) {
	if panjangCm <= 0 || lebarCm <= 0 {
		return 0, fmt.Errorf("ukuran harus lebih dari 0 cm, dapat %dx%d", panjangCm, lebarCm)
	}
	if hargaPerM2 < 0 {
		return 0, fmt.Errorf("harga per m² tidak boleh negatif: %d", hargaPerM2)
	}
	if minimal < 0 {
		return 0, fmt.Errorf("minimal charge tidak boleh negatif: %d", minimal)
	}

	luasCm2 := int64(panjangCm) * int64(lebarCm)
	// Pembagian ke atas agar pecahan Rupiah tidak hilang sebelum pembulatan ratusan.
	harga := (luasCm2*hargaPerM2 + cm2PerM2 - 1) / cm2PerM2
	if harga < minimal {
		return minimal, nil
	}
	return BulatkanKeAtasRatusan(harga), nil
}

// HitungHargaPaketAtauJasa menghitung total harga untuk produk paket atau jasa
// dengan tarif tetap per satuan/jam.
func HitungHargaPaketAtauJasa(qty int, hargaSatuan int64) (int64, error) {
	if qty <= 0 {
		return 0, fmt.Errorf("jumlah harus lebih dari 0, dapat %d", qty)
	}
	if hargaSatuan < 0 {
		return 0, fmt.Errorf("harga satuan tidak boleh negatif: %d", hargaSatuan)
	}
	return hargaSatuan * int64(qty), nil
}

// HitungSubtotalItem menghitung subtotal satu item setelah diskon item.
// Diskon wajib menyertakan alasan singkat sesuai aturan PRD 7.2.
func HitungSubtotalItem(hargaSatuan int64, qty int, diskon int64, alasanDiskon string) (int64, error) {
	if qty <= 0 {
		return 0, fmt.Errorf("jumlah item harus lebih dari 0, dapat %d", qty)
	}
	if hargaSatuan < 0 {
		return 0, fmt.Errorf("harga satuan tidak boleh negatif: %d", hargaSatuan)
	}
	if diskon < 0 {
		return 0, fmt.Errorf("diskon tidak boleh negatif: %d", diskon)
	}
	if diskon > 0 && strings.TrimSpace(alasanDiskon) == "" {
		return 0, errors.New("alasan diskon item wajib diisi")
	}

	kotor := hargaSatuan * int64(qty)
	if diskon > kotor {
		return 0, fmt.Errorf("diskon %d melebihi harga item %d", diskon, kotor)
	}
	return kotor - diskon, nil
}

// HitungTotalOrder menjumlahkan seluruh subtotal item lalu menerapkan diskon order.
// Diskon order wajib menyertakan alasan singkat sesuai aturan PRD 7.2.
func HitungTotalOrder(items []ItemOrder, diskonOrder int64, alasanDiskon string) (int64, error) {
	if diskonOrder < 0 {
		return 0, fmt.Errorf("diskon order tidak boleh negatif: %d", diskonOrder)
	}
	if diskonOrder > 0 && strings.TrimSpace(alasanDiskon) == "" {
		return 0, errors.New("alasan diskon order wajib diisi")
	}

	var totalKotor int64
	for i, item := range items {
		if item.Subtotal < 0 {
			return 0, fmt.Errorf("subtotal item ke-%d tidak boleh negatif: %d", i+1, item.Subtotal)
		}
		totalKotor += item.Subtotal
	}

	if diskonOrder > totalKotor {
		return 0, fmt.Errorf("diskon order %d melebihi total kotor %d", diskonOrder, totalKotor)
	}
	return totalKotor - diskonOrder, nil
}

// HitungDiskonPersen menghitung nominal diskon Rupiah dari persentase (0-100)
// menggunakan aritmatika bilangan bulat murni tanpa floating point.
func HitungDiskonPersen(subtotal int64, persen int) (int64, error) {
	if subtotal < 0 {
		return 0, fmt.Errorf("subtotal tidak boleh negatif: %d", subtotal)
	}
	if persen < 0 || persen > 100 {
		return 0, fmt.Errorf("persentase diskon harus antara 0 sampai 100, dapat %d", persen)
	}
	if subtotal == 0 || persen == 0 {
		return 0, nil
	}
	return (subtotal * int64(persen)) / 100, nil
}
