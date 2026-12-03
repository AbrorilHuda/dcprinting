package dcprinting_test

import (
	"testing"
	"time"

	"dcprinting/internal/core"
)

func TestBuatPathFolderOrder(t *testing.T) {
	waktu := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

	kasus := []struct {
		nama      string
		induk     string
		nomor     string
		pelanggan string
		ingin     string
	}{
		{
			"path UNC standar",
			`\\PC-SERVER\Order`,
			"ORD-0013",
			"Toko Maju Jaya",
			`\\PC-SERVER\Order\2026-12\ORD-0013_Toko_Maju_Jaya`,
		},
		{
			"backslash di akhir induk dibersihkan",
			`\\PC-SERVER\Order\`,
			"ORD-0001",
			"Budi",
			`\\PC-SERVER\Order\2026-12\ORD-0001_Budi`,
		},
		{
			"karakter terlarang Windows dibersihkan",
			`D:\Order`,
			"ORD-0005",
			`CV: Maju/Mundur * "A"?.`,
			`D:\Order\2026-12\ORD-0005_CV_MajuMundur_A`,
		},
		{
			"tanpa nama pelanggan",
			`D:\Order`,
			"ORD-0007",
			"",
			`D:\Order\2026-12\ORD-0007`,
		},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got := core.BuatPathFolderOrder(k.induk, waktu, k.nomor, k.pelanggan)
			if got != k.ingin {
				t.Errorf("dapat %q, ingin %q", got, k.ingin)
			}
		})
	}
}
