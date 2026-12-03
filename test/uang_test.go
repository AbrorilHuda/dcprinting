package dcprinting_test

import (
	"testing"

	"dcprinting/internal/core"
)

func TestFormatRupiah(t *testing.T) {
	kasus := []struct {
		nama   string
		jumlah int64
		ingin  string
	}{
		{"nol", 0, "Rp0"},
		{"ratusan", 500, "Rp500"},
		{"ribuan", 1000, "Rp1.000"},
		{"puluhan ribu", 25500, "Rp25.500"},
		{"jutaan", 1250000, "Rp1.250.000"},
		{"miliaran", 1000000000, "Rp1.000.000.000"},
		{"negatif", -50000, "-Rp50.000"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil := core.FormatRupiah(k.jumlah)
			if hasil != k.ingin {
				t.Errorf("FormatRupiah(%d) = %q, ingin %q", k.jumlah, hasil, k.ingin)
			}
		})
	}
}

func TestBulatkanKeAtasRatusan(t *testing.T) {
	kasus := []struct {
		nama   string
		jumlah int64
		ingin  int64
	}{
		{"nol", 0, 0},
		{"negatif jadi nol", -50, 0},
		{"sudah kelipatan 100", 1500, 1500},
		{"lebih 1 rupiah", 1501, 1600},
		{"lebih 99 rupiah", 1599, 1600},
		{"kurang dari 100", 1, 100},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil := core.BulatkanKeAtasRatusan(k.jumlah)
			if hasil != k.ingin {
				t.Errorf("BulatkanKeAtasRatusan(%d) = %d, ingin %d", k.jumlah, hasil, k.ingin)
			}
		})
	}
}

func TestFormatNomorOrder(t *testing.T) {
	kasus := []struct {
		nama    string
		urut    int
		ingin   string
		inginEr bool
	}{
		{"pertama", 1, "ORD-0001", false},
		{"puluhan", 13, "ORD-0013", false},
		{"empat digit", 9999, "ORD-9999", false},
		{"lima digit", 10000, "ORD-10000", false},
		{"nol error", 0, "", true},
		{"negatif error", -5, "", true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hasil, err := core.FormatNomorOrder(k.urut)
			if (err != nil) != k.inginEr {
				t.Fatalf("FormatNomorOrder(%d) error = %v, inginEr = %v", k.urut, err, k.inginEr)
			}
			if hasil != k.ingin {
				t.Errorf("FormatNomorOrder(%d) = %q, ingin %q", k.urut, hasil, k.ingin)
			}
		})
	}
}
