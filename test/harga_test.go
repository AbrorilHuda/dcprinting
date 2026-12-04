package dcprinting_test

import (
	"testing"

	"dcprinting/internal/core"
)

func TestHitungHargaBertingkat(t *testing.T) {
	tarifPrint := []core.Tarif{
		{QtyMin: 1, QtyMax: 10, HargaSatuan: 1000},
		{QtyMin: 11, QtyMax: 50, HargaSatuan: 750},
		{QtyMin: 51, QtyMax: 0, HargaSatuan: 500},
	}

	kasus := []struct {
		nama        string
		qty         int
		tarif       []core.Tarif
		inginSatuan int64
		inginSub    int64
		inginErr    bool
	}{
		{"batas bawah rentang 1", 1, tarifPrint, 1000, 1000, false},
		{"batas atas rentang 1", 10, tarifPrint, 1000, 10000, false},
		{"batas bawah rentang 2", 11, tarifPrint, 750, 8250, false},
		{"batas atas rentang 2", 50, tarifPrint, 750, 37500, false},
		{"batas bawah rentang 3", 51, tarifPrint, 500, 25500, false},
		{"jumlah besar rentang terbuka", 500, tarifPrint, 500, 250000, false},
		{"qty nol", 0, tarifPrint, 0, 0, true},
		{"qty negatif", -3, tarifPrint, 0, 0, true},
		{"tarif kosong", 5, nil, 0, 0, true},
		{"tidak masuk rentang", 15, []core.Tarif{{QtyMin: 1, QtyMax: 10, HargaSatuan: 1000}}, 0, 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			satuan, sub, err := core.HitungHargaBertingkat(k.qty, k.tarif)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if satuan != k.inginSatuan || sub != k.inginSub {
				t.Errorf("dapat (%d, %d), ingin (%d, %d)", satuan, sub, k.inginSatuan, k.inginSub)
			}
		})
	}
}

func TestHitungHargaPerMeter(t *testing.T) {
	kasus := []struct {
		nama       string
		panjangCm  int
		lebarCm    int
		hargaPerM2 int64
		minimal    int64
		ingin      int64
		inginErr   bool
	}{
		{"pas 1 m2", 100, 100, 25000, 15000, 25000, false},
		{"banner 2x1 m", 200, 100, 25000, 15000, 50000, false},
		{"di bawah minimal kena minimal charge", 50, 50, 25000, 15000, 15000, false},
		{"pembulatan ke atas ratusan", 125, 85, 25000, 15000, 26600, false},
		{"tanpa minimal charge", 30, 30, 20000, 0, 1800, false},
		{"panjang nol", 0, 100, 25000, 15000, 0, true},
		{"lebar negatif", 100, -10, 25000, 15000, 0, true},
		{"harga negatif", 100, 100, -1000, 15000, 0, true},
		{"minimal negatif", 100, 100, 25000, -1, 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := core.HitungHargaPerMeter(k.panjangCm, k.lebarCm, k.hargaPerM2, k.minimal)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if hasil != k.ingin {
				t.Errorf("HitungHargaPerMeter(%d, %d, %d, %d) = %d, ingin %d",
					k.panjangCm, k.lebarCm, k.hargaPerM2, k.minimal, hasil, k.ingin)
			}
		})
	}
}

func TestHitungHargaPaketAtauJasa(t *testing.T) {
	kasus := []struct {
		nama        string
		qty         int
		hargaSatuan int64
		ingin       int64
		inginErr    bool
	}{
		{"kartu nama 2 box", 2, 35000, 70000, false},
		{"jasa desain gratis", 1, 0, 0, false},
		{"qty nol", 0, 35000, 0, true},
		{"harga negatif", 1, -5000, 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := core.HitungHargaPaketAtauJasa(k.qty, k.hargaSatuan)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if hasil != k.ingin {
				t.Errorf("dapat %d, ingin %d", hasil, k.ingin)
			}
		})
	}
}

func TestHitungSubtotalItem(t *testing.T) {
	kasus := []struct {
		nama     string
		harga    int64
		qty      int
		diskon   int64
		alasan   string
		ingin    int64
		inginErr bool
	}{
		{"tanpa diskon", 10000, 3, 0, "", 30000, false},
		{"dengan diskon dan alasan", 10000, 3, 5000, "Langganan", 25000, false},
		{"diskon tanpa alasan error", 10000, 3, 5000, "   ", 0, true},
		{"diskon melebihi kotor error", 10000, 1, 15000, "Salah input", 0, true},
		{"diskon negatif error", 10000, 1, -1000, "Minus", 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := core.HitungSubtotalItem(k.harga, k.qty, k.diskon, k.alasan)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if hasil != k.ingin {
				t.Errorf("dapat %d, ingin %d", hasil, k.ingin)
			}
		})
	}
}

func TestHitungTotalOrder(t *testing.T) {
	items := []core.ItemOrder{
		{NamaProduk: "Print A4", Subtotal: 25000},
		{NamaProduk: "Banner 2x1", Subtotal: 50000},
		{NamaProduk: "Kartu Nama", Subtotal: 35000},
	}

	kasus := []struct {
		nama     string
		items    []core.ItemOrder
		diskon   int64
		alasan   string
		ingin    int64
		inginErr bool
	}{
		{"3 item tanpa diskon", items, 0, "", 110000, false},
		{"dengan diskon order", items, 10000, "Promo pembukaan", 100000, false},
		{"diskon penuh", items, 110000, "Gratis kompensasi", 0, false},
		{"diskon tanpa alasan error", items, 5000, "", 0, true},
		{"diskon melebihi total error", items, 120000, "Kebesaran", 0, true},
		{"order tanpa item", nil, 0, "", 0, false},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := core.HitungTotalOrder(k.items, k.diskon, k.alasan)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if hasil != k.ingin {
				t.Errorf("dapat %d, ingin %d", hasil, k.ingin)
			}
		})
	}
}

func TestHitungDiskonPersen(t *testing.T) {
	kasus := []struct {
		nama     string
		subtotal int64
		persen   int
		ingin    int64
		inginErr bool
	}{
		{"diskon 0%", 100000, 0, 0, false},
		{"diskon 5% silver", 100000, 5, 5000, false},
		{"diskon 10% gold", 125000, 10, 12500, false},
		{"diskon 100% penuh", 50000, 100, 50000, false},
		{"subtotal nol", 0, 10, 0, false},
		{"persen negatif error", 100000, -5, 0, true},
		{"persen lebih dari 100 error", 100000, 105, 0, true},
		{"subtotal negatif error", -1000, 10, 0, true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got, err := core.HitungDiskonPersen(k.subtotal, k.persen)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if got != k.ingin {
				t.Errorf("HitungDiskonPersen(%d, %d) = %d, ingin %d", k.subtotal, k.persen, got, k.ingin)
			}
		})
	}
}
