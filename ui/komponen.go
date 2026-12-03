package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// VarianTombol menentukan gaya visual tombol.
type VarianTombol int

const (
	TombolPrimer VarianTombol = iota
	TombolSekunder
	TombolHijau
	TombolBahaya
)

// KotakBerbingkai menggambar permukaan datar dengan warna latar, sudut membulat,
// dan garis tepi 1px tanpa bayangan (sesuai gaya utilitarian di DESIGN.md).
func KotakBerbingkai(gtx layout.Context, latar, garis color.NRGBA, radius unit.Dp, isi layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			r := gtx.Dp(radius)
			rect := image.Rectangle{Max: gtx.Constraints.Min}
			rr := clip.UniformRRect(rect, r)
			paint.FillShape(gtx.Ops, latar, rr.Op(gtx.Ops))
			if garis.A > 0 {
				paint.FillShape(gtx.Ops, garis, clip.Stroke{
					Path:  rr.Path(gtx.Ops),
					Width: float32(gtx.Dp(unit.Dp(1))),
				}.Op())
			}
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		isi,
	)
}

// LatarPolos mengisi latar persegi penuh tanpa bingkai.
func LatarPolos(gtx layout.Context, warna color.NRGBA, isi layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			rect := image.Rectangle{Max: gtx.Constraints.Min}
			paint.FillShape(gtx.Ops, warna, clip.Rect(rect).Op())
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		isi,
	)
}

// GarisHorizontal menggambar garis pemisah tipis 1px selebar kontainer.
func GarisHorizontal(gtx layout.Context, tema *Tema) layout.Dimensions {
	tinggi := gtx.Dp(unit.Dp(1))
	if tinggi < 1 {
		tinggi = 1
	}
	ukuran := image.Pt(gtx.Constraints.Max.X, tinggi)
	paint.FillShape(gtx.Ops, tema.WarnaGaris, clip.Rect{Max: ukuran}.Op())
	return layout.Dimensions{Size: ukuran}
}

// GarisVertikal menggambar garis pemisah vertikal 1px setinggi kontainer.
func GarisVertikal(gtx layout.Context, tema *Tema) layout.Dimensions {
	lebar := gtx.Dp(unit.Dp(1))
	if lebar < 1 {
		lebar = 1
	}
	ukuran := image.Pt(lebar, gtx.Constraints.Max.Y)
	paint.FillShape(gtx.Ops, tema.WarnaGaris, clip.Rect{Max: ukuran}.Op())
	return layout.Dimensions{Size: ukuran}
}

// Label membuat widget teks standar dengan ukuran, warna, dan ketebalan dari Tema.
func Label(tema *Tema, teks string, ukuran unit.Sp, warna color.NRGBA, tebal bool) material.LabelStyle {
	lbl := material.Label(tema.Material, ukuran, teks)
	lbl.Color = warna
	if tebal {
		lbl.Font.Weight = font.SemiBold
	}
	return lbl
}

// Badge merender tag ringkas 4px berbingkai untuk status order, telat, atau lunas.
func Badge(gtx layout.Context, tema *Tema, teks string, gaya GayaBadge) layout.Dimensions {
	return KotakBerbingkai(gtx, gaya.Latar, gaya.Garis, tema.RadiusBadge, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top: unit.Dp(2), Bottom: unit.Dp(2),
			Left: unit.Dp(8), Right: unit.Dp(8),
		}.Layout(gtx, Label(tema, teks, tema.UkuranKecil, gaya.Teks, true).Layout)
	})
}

// Tombol merender tombol datar 6px sesuai varian (Primer, Sekunder, Hijau, Bahaya).
func Tombol(gtx layout.Context, tema *Tema, clk *widget.Clickable, teks string, varian VarianTombol) layout.Dimensions {
	latar := tema.WarnaPrimer
	teksWarna := tema.WarnaPrimerTeks
	garis := color.NRGBA{}

	switch varian {
	case TombolSekunder:
		latar = tema.WarnaKartu
		teksWarna = tema.WarnaTeks
		garis = tema.WarnaGarisInput
	case TombolHijau:
		latar = tema.WarnaHijau
		teksWarna = tema.WarnaPrimerTeks
	case TombolBahaya:
		latar = tema.WarnaBahaya
		teksWarna = tema.WarnaPrimerTeks
	}

	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return KotakBerbingkai(gtx, latar, garis, tema.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{
				Top: unit.Dp(7), Bottom: unit.Dp(7),
				Left: unit.Dp(12), Right: unit.Dp(12),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, Label(tema, teks, tema.UkuranBody, teksWarna, true).Layout)
			})
		})
	})
}

// InputKotak merender kotak input teks berbingkai 1px dengan fokus jelas.
func InputKotak(gtx layout.Context, tema *Tema, ed *widget.Editor, petunjuk string) layout.Dimensions {
	garis := tema.WarnaGarisInput
	if gtx.Focused(ed) {
		garis = tema.WarnaPrimer
	}

	return KotakBerbingkai(gtx, tema.WarnaKartu, garis, tema.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top: unit.Dp(7), Bottom: unit.Dp(7),
			Left: unit.Dp(10), Right: unit.Dp(10),
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			e := material.Editor(tema.Material, ed, petunjuk)
			e.TextSize = tema.UkuranBody
			e.Color = tema.WarnaTeks
			e.HintColor = tema.WarnaTeksRedup
			return e.Layout(gtx)
		})
	})
}

// InputBerlabel menampilkan label kecil di atas kotak input teks.
func InputBerlabel(gtx layout.Context, tema *Tema, label string, ed *widget.Editor, petunjuk string) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: tema.JarakXS}.Layout(gtx,
				Label(tema, label, tema.UkuranKecil, tema.WarnaTeksSekunder, true).Layout,
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return InputKotak(gtx, tema, ed, petunjuk)
		}),
	)
}

// SidebarItem merender satu tombol navigasi pada sidebar kiri.
func SidebarItem(gtx layout.Context, tema *Tema, clk *widget.Clickable, teks string, aktif bool, badgeAngka int) layout.Dimensions {
	latar := color.NRGBA{}
	teksWarna := tema.WarnaTeksSekunder
	if aktif {
		latar = tema.WarnaSidebarAktif
		teksWarna = tema.WarnaPrimer
	}

	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return KotakBerbingkai(gtx, latar, color.NRGBA{}, tema.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{
				Top: unit.Dp(9), Bottom: unit.Dp(9),
				Left: unit.Dp(12), Right: unit.Dp(10),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, Label(tema, teks, tema.UkuranBody, teksWarna, aktif).Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if badgeAngka <= 0 {
							return layout.Dimensions{}
						}
						return Badge(gtx, tema, fmt.Sprintf("%d", badgeAngka), GayaBadge{
							Teks:  tema.WarnaPrimer,
							Latar: tema.WarnaInfoLatar,
							Garis: tema.WarnaInfoGaris,
						})
					}),
				)
			})
		})
	})
}

// Kartu menampilkan wadah konten putih berbingkai 1px dengan padding standar.
func Kartu(gtx layout.Context, tema *Tema, isi layout.Widget) layout.Dimensions {
	return KotakBerbingkai(gtx, tema.WarnaKartu, tema.WarnaGaris, tema.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top: tema.JarakMD, Bottom: tema.JarakMD,
			Left: tema.JarakMD, Right: tema.JarakMD,
		}.Layout(gtx, isi)
	})
}

// Pemberitahuan merender pita info/error ringkas di bagian atas layar.
func Pemberitahuan(gtx layout.Context, tema *Tema, teks string, adalahError bool) layout.Dimensions {
	if teks == "" {
		return layout.Dimensions{}
	}
	latar := tema.WarnaSuksesLatar
	garis := tema.WarnaSuksesGaris
	warnaTeks := tema.WarnaHijau
	if adalahError {
		latar = tema.WarnaBahayaLatar
		garis = tema.WarnaBahayaGaris
		warnaTeks = tema.WarnaBahaya
	}

	return KotakBerbingkai(gtx, latar, garis, tema.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top: unit.Dp(8), Bottom: unit.Dp(8),
			Left: unit.Dp(12), Right: unit.Dp(12),
		}.Layout(gtx, Label(tema, teks, tema.UkuranBody, warnaTeks, true).Layout)
	})
}

// BatasLebar membatasi lebar maksimum sebuah widget agar tata letak tetap rapi.
func BatasLebar(gtx layout.Context, lebar unit.Dp, isi layout.Widget) layout.Dimensions {
	px := gtx.Dp(lebar)
	gtx.Constraints.Min.X = px
	gtx.Constraints.Max.X = px
	return isi(gtx)
}
