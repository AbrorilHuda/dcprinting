// Package ui berisi antarmuka desktop native berbasis Gio untuk dcprinting.
// Seluruh logika bisnis tetap berada di internal/core, internal/storage, dan
// internal/printing; paket ini hanya merender tampilan dan meneruskan aksi kasir.
package ui

import (
	"image/color"

	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dcprinting/internal/core"
)

// GayaBadge mengelompokkan warna teks, latar, dan garis untuk badge status/pembayaran.
type GayaBadge struct {
	Teks  color.NRGBA
	Latar color.NRGBA
	Garis color.NRGBA
}

// Tema menyimpan seluruh token warna, ukuran font, jarak, dan radius sudut
// dari DESIGN.md. Tidak boleh ada angka warna hardcoded di file layar lain.
type Tema struct {
	Material *material.Theme

	// Warna utama & permukaan
	WarnaPrimer        color.NRGBA
	WarnaPrimerHover   color.NRGBA
	WarnaPrimerTekan   color.NRGBA
	WarnaPrimerTeks    color.NRGBA
	WarnaCanvas        color.NRGBA
	WarnaPanel         color.NRGBA
	WarnaKartu         color.NRGBA
	WarnaKartuHover    color.NRGBA
	WarnaSidebarAktif  color.NRGBA
	WarnaSidebarHover  color.NRGBA
	WarnaGaris         color.NRGBA
	WarnaGarisInput    color.NRGBA
	WarnaTeks          color.NRGBA
	WarnaTeksSekunder  color.NRGBA
	WarnaTeksRedup     color.NRGBA
	WarnaHijau         color.NRGBA
	WarnaHijauHover    color.NRGBA
	WarnaHijauTekan    color.NRGBA
	WarnaBahaya        color.NRGBA
	WarnaBahayaHover   color.NRGBA
	WarnaBahayaTekan   color.NRGBA
	WarnaBahayaLatar   color.NRGBA
	WarnaBahayaGaris   color.NRGBA
	WarnaInfoLatar     color.NRGBA
	WarnaInfoGaris     color.NRGBA
	WarnaSuksesLatar   color.NRGBA
	WarnaSuksesGaris   color.NRGBA
	WarnaPeringatanTxt color.NRGBA
	WarnaPeringatanBg  color.NRGBA
	WarnaPeringatanGrs color.NRGBA

	// Jarak & dimensi
	JarakXS      unit.Dp
	JarakSM      unit.Dp
	JarakMD      unit.Dp
	JarakLG      unit.Dp
	JarakXL      unit.Dp
	LebarSidebar unit.Dp
	LebarRingkas unit.Dp

	// Radius sudut
	RadiusKartu unit.Dp
	RadiusBadge unit.Dp

	// Ukuran huruf
	UkuranJudulBesar unit.Sp
	UkuranJudul      unit.Sp
	UkuranSubjudul   unit.Sp
	UkuranBody       unit.Sp
	UkuranKecil      unit.Sp
	UkuranLabel      unit.Sp
}

// BaruTema membuat instance Tema dengan palet PrintKasir (terang, datar, padat).
func BaruTema() *Tema {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.Palette.Bg = warnaHex(0xF8FAFC)
	th.Palette.Fg = warnaHex(0x0B1C30)
	th.Palette.ContrastBg = warnaHex(0x1D4ED8)
	th.Palette.ContrastFg = warnaHex(0xFFFFFF)

	return &Tema{
		Material: th,

		WarnaPrimer:        warnaHex(0x1D4ED8),
		WarnaPrimerHover:   warnaHex(0x1E40AF),
		WarnaPrimerTekan:   warnaHex(0x1E3A8A),
		WarnaPrimerTeks:    warnaHex(0xFFFFFF),
		WarnaCanvas:        warnaHex(0xF8FAFC),
		WarnaPanel:         warnaHex(0xF1F5F9),
		WarnaKartu:         warnaHex(0xFFFFFF),
		WarnaKartuHover:    warnaHex(0xF1F5F9),
		WarnaSidebarAktif:  warnaHex(0xEFF6FF),
		WarnaSidebarHover:  warnaHex(0xF8FAFC),
		WarnaGaris:         warnaHex(0xE2E8F0),
		WarnaGarisInput:    warnaHex(0xCBD5E1),
		WarnaTeks:          warnaHex(0x0B1C30),
		WarnaTeksSekunder:  warnaHex(0x434655),
		WarnaTeksRedup:     warnaHex(0x64748B),
		WarnaHijau:         warnaHex(0x059669),
		WarnaHijauHover:    warnaHex(0x047857),
		WarnaHijauTekan:    warnaHex(0x065F46),
		WarnaBahaya:        warnaHex(0xDC2626),
		WarnaBahayaHover:   warnaHex(0xB91C1C),
		WarnaBahayaTekan:   warnaHex(0x991B1B),
		WarnaBahayaLatar:   warnaHex(0xFEE2E2),
		WarnaBahayaGaris:   warnaHex(0xFECACA),
		WarnaInfoLatar:     warnaHex(0xDBEAFE),
		WarnaInfoGaris:     warnaHex(0xBFDBFE),
		WarnaSuksesLatar:   warnaHex(0xD1FAE5),
		WarnaSuksesGaris:   warnaHex(0xA7F3D0),
		WarnaPeringatanTxt: warnaHex(0xEA580C),
		WarnaPeringatanBg:  warnaHex(0xFFF7ED),
		WarnaPeringatanGrs: warnaHex(0xFED7AA),

		JarakXS:      unit.Dp(4),
		JarakSM:      unit.Dp(6),
		JarakMD:      unit.Dp(10),
		JarakLG:      unit.Dp(16),
		JarakXL:      unit.Dp(24),
		LebarSidebar: unit.Dp(220),
		LebarRingkas: unit.Dp(340),

		RadiusKartu: unit.Dp(6),
		RadiusBadge: unit.Dp(4),

		UkuranJudulBesar: unit.Sp(22),
		UkuranJudul:      unit.Sp(17),
		UkuranSubjudul:   unit.Sp(14),
		UkuranBody:       unit.Sp(13),
		UkuranKecil:      unit.Sp(11),
		UkuranLabel:      unit.Sp(10),
	}
}

// GayaStatus mengembalikan warna konsisten untuk setiap status order sesuai PRD 7.3 & DESIGN.md.
func (t *Tema) GayaStatus(s core.StatusOrder) GayaBadge {
	switch s {
	case core.StatusDesain:
		return GayaBadge{Teks: warnaHex(0x64748B), Latar: warnaHex(0xF1F5F9), Garis: warnaHex(0xCBD5E1)}
	case core.StatusMenungguACC:
		return GayaBadge{Teks: warnaHex(0xD97706), Latar: warnaHex(0xFEF3C7), Garis: warnaHex(0xFDE68A)}
	case core.StatusProduksi:
		return GayaBadge{Teks: warnaHex(0x2563EB), Latar: warnaHex(0xDBEAFE), Garis: warnaHex(0xBFDBFE)}
	case core.StatusSiapDiambil:
		return GayaBadge{Teks: warnaHex(0x059669), Latar: warnaHex(0xD1FAE5), Garis: warnaHex(0xA7F3D0)}
	case core.StatusSelesai:
		return GayaBadge{Teks: warnaHex(0x334155), Latar: warnaHex(0xE2E8F0), Garis: warnaHex(0xCBD5E1)}
	case core.StatusBatal:
		return GayaBadge{Teks: warnaHex(0xBE123C), Latar: warnaHex(0xFFE4E6), Garis: warnaHex(0xFECDD3)}
	default:
		return GayaBadge{Teks: t.WarnaTeksSekunder, Latar: t.WarnaPanel, Garis: t.WarnaGaris}
	}
}

// GayaTelat mengembalikan warna badge merah untuk order yang melewati deadline.
func (t *Tema) GayaTelat() GayaBadge {
	return GayaBadge{Teks: t.WarnaBahaya, Latar: t.WarnaBahayaLatar, Garis: t.WarnaBahayaGaris}
}

// GayaLunas mengembalikan warna badge hijau untuk status pembayaran lunas.
func (t *Tema) GayaLunas() GayaBadge {
	return GayaBadge{Teks: t.WarnaHijau, Latar: t.WarnaSuksesLatar, Garis: t.WarnaSuksesGaris}
}

// GayaBelumLunas mengembalikan warna badge oranye untuk order dengan sisa bayar/DP.
func (t *Tema) GayaBelumLunas() GayaBadge {
	return GayaBadge{Teks: t.WarnaPeringatanTxt, Latar: t.WarnaPeringatanBg, Garis: t.WarnaPeringatanGrs}
}

func warnaHex(rgb uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8((rgb >> 16) & 0xFF),
		G: uint8((rgb >> 8) & 0xFF),
		B: uint8(rgb & 0xFF),
		A: 0xFF,
	}
}
