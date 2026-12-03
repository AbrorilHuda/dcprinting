package dcprinting_test

import (
	"strings"
	"testing"

	"dcprinting/internal/core"
)

func TestNormalisasiNomorWA(t *testing.T) {
	kasus := []struct {
		nama     string
		input    string
		ingin    string
		inginErr bool
	}{
		{"format lokal 08", "0812-3456-7890", "6281234567890", false},
		{"format +62 dengan spasi", "+62 812 3456 7890", "6281234567890", false},
		{"tanpa 0 langsung 8", "81234567890", "6281234567890", false},
		{"sudah 62 bersih", "6281234567890", "6281234567890", false},
		{"kosong error", "   ", "", true},
		{"terlalu pendek error", "08123", "", true},
		{"kode negara lain error", "+1 555 123 4567", "", true},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got, err := core.NormalisasiNomorWA(k.input)
			if (err != nil) != k.inginErr {
				t.Fatalf("error = %v, inginErr = %v", err, k.inginErr)
			}
			if got != k.ingin {
				t.Errorf("NormalisasiNomorWA(%q) = %q, ingin %q", k.input, got, k.ingin)
			}
		})
	}
}

func TestBuatLinkWADanTemplate(t *testing.T) {
	pesan := core.TemplatePesanWA(core.PesanSiapDiambil, core.DataPesanWA{
		NamaPelanggan: "Siti",
		NomorOrder:    "ORD-0013",
		SisaBayar:     45000,
	})
	if !strings.Contains(pesan, "ORD-0013") || !strings.Contains(pesan, "Rp45.000") {
		t.Errorf("template pesan tidak lengkap: %q", pesan)
	}

	link, err := core.BuatLinkWA("081234567890", pesan)
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if !strings.HasPrefix(link, "https://wa.me/6281234567890?text=") {
		t.Errorf("link WA tidak sesuai: %q", link)
	}
}
