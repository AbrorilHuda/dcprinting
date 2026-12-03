package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"dcprinting/internal/core"
)

type produkDenganTarif struct {
	produk  core.Produk
	tarif   []core.Tarif
	btnEdit widget.Clickable
}

type barisTarifForm struct {
	edMin    widget.Editor
	edMax    widget.Editor
	edHarga  widget.Editor
	btnHapus widget.Clickable
}

type layarProduk struct {
	app        *App
	daftar     []produkDenganTarif
	listKiri   widget.List
	scrollForm widget.List

	// Form tambah / edit produk
	idEdit          int64
	edNama          widget.Editor
	edKategori      widget.Editor
	edSatuan        widget.Editor
	modelHarga      core.ModelHarga
	aktif           bool
	btnModelTingkat widget.Clickable
	btnModelLuas    widget.Clickable
	btnModelPaket   widget.Clickable
	btnModelJasa    widget.Clickable
	btnAktif        widget.Clickable
	btnNonaktif     widget.Clickable

	// Input tarif sesuai model harga
	barisBertingkat []*barisTarifForm
	btnTambahBaris  widget.Clickable
	edHargaPerM2    widget.Editor
	edMinimalCharge widget.Editor
	edHargaTetap    widget.Editor

	btnProdukBaru widget.Clickable
	btnSimpan     widget.Clickable
	btnReset      widget.Clickable
}

func baruLayarProduk(app *App) *layarProduk {
	l := &layarProduk{app: app}
	l.listKiri.Axis = layout.Vertical
	l.scrollForm.Axis = layout.Vertical
	for _, ed := range []*widget.Editor{
		&l.edNama, &l.edKategori, &l.edSatuan,
		&l.edHargaPerM2, &l.edMinimalCharge, &l.edHargaTetap,
	} {
		ed.SingleLine = true
	}
	l.resetFormBaru()
	return l
}

func buatBarisTarif(min, max int, harga int64) *barisTarifForm {
	b := &barisTarifForm{}
	b.edMin.SingleLine = true
	b.edMax.SingleLine = true
	b.edHarga.SingleLine = true
	b.edMin.SetText(strconv.Itoa(min))
	b.edMax.SetText(strconv.Itoa(max))
	b.edHarga.SetText(strconv.FormatInt(harga, 10))
	return b
}

func (l *layarProduk) resetFormBaru() {
	l.idEdit = 0
	l.edNama.SetText("")
	l.edKategori.SetText("")
	l.edSatuan.SetText("lembar")
	l.modelHarga = core.ModelSatuanBertingkat
	l.aktif = true
	l.barisBertingkat = []*barisTarifForm{
		buatBarisTarif(1, 50, 500),
		buatBarisTarif(51, 0, 300),
	}
	l.edHargaPerM2.SetText("25000")
	l.edMinimalCharge.SetText("15000")
	l.edHargaTetap.SetText("25000")
}

func (l *layarProduk) isiFormEdit(item produkDenganTarif) {
	l.idEdit = item.produk.ID
	l.edNama.SetText(item.produk.Nama)
	l.edKategori.SetText(item.produk.Kategori)
	l.edSatuan.SetText(item.produk.Satuan)
	l.modelHarga = item.produk.ModelHarga
	l.aktif = item.produk.Aktif

	l.barisBertingkat = nil
	switch item.produk.ModelHarga {
	case core.ModelSatuanBertingkat:
		for _, tr := range item.tarif {
			l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(tr.QtyMin, tr.QtyMax, tr.HargaSatuan))
		}
		if len(l.barisBertingkat) == 0 {
			l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(1, 0, 0))
		}
	case core.ModelPerLuas:
		if len(item.tarif) > 0 {
			l.edHargaPerM2.SetText(strconv.FormatInt(item.tarif[0].HargaPerM2, 10))
			l.edMinimalCharge.SetText(strconv.FormatInt(item.tarif[0].MinimalCharge, 10))
		}
		l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(1, 0, 0))
	default:
		if len(item.tarif) > 0 {
			l.edHargaTetap.SetText(strconv.FormatInt(item.tarif[0].HargaSatuan, 10))
		}
		l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(1, 0, 0))
	}
}

func (l *layarProduk) muatUlang() {
	produk, err := l.app.db.DaftarProduk(false)
	if err != nil {
		l.app.setError("Gagal memuat daftar produk: " + err.Error())
		return
	}
	l.daftar = make([]produkDenganTarif, 0, len(produk))
	for _, p := range produk {
		tr, _ := l.app.db.DaftarTarifProduk(p.ID)
		l.daftar = append(l.daftar, produkDenganTarif{produk: p, tarif: tr})
	}
}

func (l *layarProduk) simpanForm() {
	nama := strings.TrimSpace(l.edNama.Text())
	if nama == "" {
		l.app.setError("Nama produk wajib diisi")
		return
	}
	satuan := strings.TrimSpace(l.edSatuan.Text())
	if satuan == "" {
		satuan = "pcs"
	}

	tarifBaru, err := l.kumpulkanTarifDariForm()
	if err != nil {
		l.app.setError(err.Error())
		return
	}

	p := &core.Produk{
		ID:         l.idEdit,
		Nama:       nama,
		Kategori:   strings.TrimSpace(l.edKategori.Text()),
		ModelHarga: l.modelHarga,
		Satuan:     satuan,
		Aktif:      l.aktif,
	}
	if err := l.app.db.SimpanProduk(p); err != nil {
		l.app.setError("Gagal menyimpan produk: " + err.Error())
		return
	}
	if err := l.app.db.GantiTarifProduk(p.ID, tarifBaru); err != nil {
		l.app.setError("Produk tersimpan, tetapi gagal menyimpan tarif: " + err.Error())
		return
	}

	aksi := "ditambahkan"
	if l.idEdit > 0 {
		aksi = "diperbarui"
	}
	l.resetFormBaru()
	l.muatUlang()
	l.app.orderBaru.muatProduk()
	l.app.setInfo(fmt.Sprintf("Produk %q berhasil %s dan langsung aktif di Order Baru", p.Nama, aksi))
}

func (l *layarProduk) kumpulkanTarifDariForm() ([]core.Tarif, error) {
	sekarang := time.Now().UTC()

	switch l.modelHarga {
	case core.ModelSatuanBertingkat:
		if len(l.barisBertingkat) == 0 {
			return nil, fmt.Errorf("tambahkan minimal 1 rentang tarif bertingkat")
		}
		hasil := make([]core.Tarif, 0, len(l.barisBertingkat))
		for i, b := range l.barisBertingkat {
			minQty, err := strconv.Atoi(strings.TrimSpace(b.edMin.Text()))
			if err != nil || minQty <= 0 {
				return nil, fmt.Errorf("baris tarif ke-%d: Qty Min harus lebih dari 0", i+1)
			}
			maxQty, err := strconv.Atoi(strings.TrimSpace(b.edMax.Text()))
			if err != nil || maxQty < 0 || (maxQty > 0 && maxQty < minQty) {
				return nil, fmt.Errorf("baris tarif ke-%d: Qty Max harus 0 (tak terbatas) atau >= Qty Min", i+1)
			}
			harga := parseInt64Tenang(b.edHarga.Text())
			hasil = append(hasil, core.Tarif{
				QtyMin:       minQty,
				QtyMax:       maxQty,
				HargaSatuan:  harga,
				BerlakuMulai: sekarang,
			})
		}
		return hasil, nil

	case core.ModelPerLuas:
		hargaM2 := parseInt64Tenang(l.edHargaPerM2.Text())
		minimal := parseInt64Tenang(l.edMinimalCharge.Text())
		if hargaM2 <= 0 {
			return nil, fmt.Errorf("harga per m² harus lebih dari 0")
		}
		return []core.Tarif{{
			QtyMin:        1,
			HargaPerM2:    hargaM2,
			MinimalCharge: minimal,
			BerlakuMulai:  sekarang,
		}}, nil

	default:
		harga := parseInt64Tenang(l.edHargaTetap.Text())
		return []core.Tarif{{
			QtyMin:       1,
			HargaSatuan:  harga,
			BerlakuMulai: sekarang,
		}}, nil
	}
}

func (l *layarProduk) tanganiKlik(gtx layout.Context) {
	if l.btnProdukBaru.Clicked(gtx) || l.btnReset.Clicked(gtx) {
		l.resetFormBaru()
	}
	for i := range l.daftar {
		if l.daftar[i].btnEdit.Clicked(gtx) {
			l.isiFormEdit(l.daftar[i])
		}
	}
	if l.btnModelTingkat.Clicked(gtx) {
		l.modelHarga = core.ModelSatuanBertingkat
		if len(l.barisBertingkat) == 0 {
			l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(1, 0, 500))
		}
	}
	if l.btnModelLuas.Clicked(gtx) {
		l.modelHarga = core.ModelPerLuas
		if strings.TrimSpace(l.edSatuan.Text()) == "" || l.edSatuan.Text() == "lembar" {
			l.edSatuan.SetText("m²")
		}
	}
	if l.btnModelPaket.Clicked(gtx) {
		l.modelHarga = core.ModelPaket
	}
	if l.btnModelJasa.Clicked(gtx) {
		l.modelHarga = core.ModelJasa
	}
	if l.btnAktif.Clicked(gtx) {
		l.aktif = true
	}
	if l.btnNonaktif.Clicked(gtx) {
		l.aktif = false
	}
	if l.btnTambahBaris.Clicked(gtx) {
		l.barisBertingkat = append(l.barisBertingkat, buatBarisTarif(1, 0, 0))
	}
	for i := len(l.barisBertingkat) - 1; i >= 0; i-- {
		if l.barisBertingkat[i].btnHapus.Clicked(gtx) && len(l.barisBertingkat) > 1 {
			l.barisBertingkat = append(l.barisBertingkat[:i], l.barisBertingkat[i+1:]...)
		}
	}
	if l.btnSimpan.Clicked(gtx) {
		l.simpanForm()
	}
}

func (l *layarProduk) Layout(gtx layout.Context) layout.Dimensions {
	l.tanganiKlik(gtx)
	t := l.app.tema

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(Label(t, "Produk & Daftar Tarif", t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnProdukBaru, "+ Produk Baru", TombolPrimer)
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, l.layoutDaftarProduk),
				layout.Rigid(layout.Spacer{Width: t.JarakLG}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return BatasLebar(gtx, 420, l.layoutFormProduk)
				}),
			)
		}),
	)
}

func (l *layarProduk) layoutDaftarProduk(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	if len(l.daftar) == 0 {
		return Kartu(gtx, t, Label(t, "Belum ada produk. Tambahkan melalui formulir di sebelah kanan.", t.UkuranBody, t.WarnaTeksRedup, false).Layout)
	}

	return l.listKiri.Layout(gtx, len(l.daftar), func(gtx layout.Context, i int) layout.Dimensions {
		item := &l.daftar[i]
		return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			garis := t.WarnaGaris
			if l.idEdit == item.produk.ID {
				garis = t.WarnaPrimer
			}
			return KotakBerbingkai(gtx, t.WarnaKartu, garis, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: t.JarakMD, Bottom: t.JarakMD, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					anak := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(Label(t, item.produk.Nama, t.UkuranSubjudul, t.WarnaTeks, true).Layout),
								layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if item.produk.Aktif {
										return Badge(gtx, t, "Aktif", t.GayaLunas())
									}
									return Badge(gtx, t, "Nonaktif", t.GayaStatus(core.StatusDesain))
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
								layout.Rigid(Label(t, string(item.produk.ModelHarga), t.UkuranKecil, t.WarnaTeksRedup, true).Layout),
								layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return Tombol(gtx, t, &item.btnEdit, "Edit", TombolSekunder)
								}),
							)
						}),
					}
					if item.produk.Kategori != "" {
						anak = append(anak, layout.Rigid(Label(t, "Kategori: "+item.produk.Kategori+" • Satuan: "+item.produk.Satuan, t.UkuranKecil, t.WarnaTeksRedup, false).Layout))
					}
					anak = append(anak, layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout))
					for _, tr := range item.tarif {
						anak = append(anak, layout.Rigid(Label(t, "• "+ringkasanTarif(item.produk, tr), t.UkuranKecil, t.WarnaTeksSekunder, false).Layout))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
				})
			})
		})
	})
}

func (l *layarProduk) layoutFormProduk(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	judul := "TAMBAH PRODUK BARU"
	if l.idEdit > 0 {
		judul = "EDIT PRODUK & TARIF"
	}

	bagian := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return Label(t, judul, t.UkuranSubjudul, t.WarnaPrimer, true).Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nama Produk", &l.edNama, "Contoh: Fotokopi A4 Hitam Putih")
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Kategori", &l.edKategori, "Fotokopi / Print / Outdoor")
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Satuan", &l.edSatuan, "lembar / m² / box")
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(Label(t, "Model Harga", t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
				layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnModelTingkat, "Bertingkat", pilihVarian(l.modelHarga == core.ModelSatuanBertingkat))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnModelLuas, "Per m²", pilihVarian(l.modelHarga == core.ModelPerLuas))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnModelPaket, "Paket", pilihVarian(l.modelHarga == core.ModelPaket))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnModelJasa, "Jasa", pilihVarian(l.modelHarga == core.ModelJasa))
						}),
					)
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(Label(t, "Status:", t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
				layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnAktif, "Aktif", pilihVarian(l.aktif))
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnNonaktif, "Nonaktif", pilihVarian(!l.aktif))
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return GarisHorizontal(gtx, t)
		},
		l.layoutBagianTarifForm,
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnSimpan, "Simpan Produk & Tarif", TombolPrimer)
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnReset, "Reset", TombolSekunder)
				}),
			)
		},
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return l.scrollForm.Layout(gtx, len(bagian), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, bagian[i])
		})
	})
}

func (l *layarProduk) layoutBagianTarifForm(gtx layout.Context) layout.Dimensions {
	t := l.app.tema

	switch l.modelHarga {
	case core.ModelPerLuas:
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(Label(t, "ATURAN TARIF PER LUAS (m²)", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Harga per m² (Rp)", &l.edHargaPerM2, "25000")
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Minimal Charge (Rp)", &l.edMinimalCharge, "15000")
			}),
		)

	case core.ModelPaket, core.ModelJasa:
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(Label(t, "ATURAN TARIF TETAP", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Harga Satuan (Rp)", &l.edHargaTetap, "25000")
			}),
		)

	default:
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, "RENTANG TARIF BERTINGKAT (Max 0 = tak terbatas)", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
		}
		for i := range l.barisBertingkat {
			b := l.barisBertingkat[i]
			anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.End}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return BatasLebar(gtx, 65, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Min", &b.edMin, "1")
							})
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return BatasLebar(gtx, 65, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Max", &b.edMax, "0")
							})
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Harga (Rp)", &b.edHarga, "500")
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &b.btnHapus, "X", TombolSekunder)
						}),
					)
				})
			}))
		}
		anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnTambahBaris, "+ Tambah Rentang", TombolSekunder)
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	}
}

func ringkasanTarif(p core.Produk, tr core.Tarif) string {
	switch p.ModelHarga {
	case core.ModelPerLuas:
		return fmt.Sprintf("Tarif: %s/m² (minimal %s)", core.FormatRupiah(tr.HargaPerM2), core.FormatRupiah(tr.MinimalCharge))
	case core.ModelSatuanBertingkat:
		rentang := fmt.Sprintf("%d-%d %s", tr.QtyMin, tr.QtyMax, p.Satuan)
		if tr.QtyMax == 0 {
			rentang = fmt.Sprintf("%d+ %s", tr.QtyMin, p.Satuan)
		}
		return fmt.Sprintf("Rentang %s: %s/%s", rentang, core.FormatRupiah(tr.HargaSatuan), p.Satuan)
	default:
		return fmt.Sprintf("Tarif tetap: %s/%s", core.FormatRupiah(tr.HargaSatuan), p.Satuan)
	}
}
