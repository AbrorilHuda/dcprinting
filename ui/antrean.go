package ui

import (
	"fmt"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"dcprinting/internal/core"
	"dcprinting/internal/storage"
)

type kartuOrderItem struct {
	order     core.Order
	sisaBayar int64
	klik      widget.Clickable
}

type kolomKanban struct {
	status core.StatusOrder
	judul  string
	list   widget.List
	kartu  []kartuOrderItem
	total  int64
}

type layarAntrean struct {
	app          *App
	edCari       widget.Editor
	kataTerakir  string
	btnSegarkan  widget.Clickable
	btnBaru      widget.Clickable
	btnModePapan widget.Clickable
	btnModeTabel widget.Clickable
	modeTabel    bool

	kolom       [4]kolomKanban
	semuaBaris  []kartuOrderItem
	listTabel   widget.List
	jumlahAktif int
	jumlahTelat int
	belumLunas  int
	totalNilai  int64
}

func baruLayarAntrean(app *App) *layarAntrean {
	l := &layarAntrean{app: app}
	l.edCari.SingleLine = true
	l.edCari.Submit = true
	l.listTabel.Axis = layout.Vertical

	statusUrut := [4]struct {
		status core.StatusOrder
		judul  string
	}{
		{core.StatusDesain, "1. DESAIN"},
		{core.StatusMenungguACC, "2. MENUNGGU ACC"},
		{core.StatusProduksi, "3. PRODUKSI"},
		{core.StatusSiapDiambil, "4. SIAP DIAMBIL"},
	}
	for i, s := range statusUrut {
		l.kolom[i].status = s.status
		l.kolom[i].judul = s.judul
		l.kolom[i].list.Axis = layout.Vertical
	}
	return l
}

func (l *layarAntrean) muatUlang() {
	kata := l.edCari.Text()
	l.kataTerakir = kata

	semua, err := l.app.db.DaftarOrder(storage.FilterOrder{KataKunci: kata})
	if err != nil {
		l.app.setError("Gagal memuat antrean: " + err.Error())
		return
	}

	for i := range l.kolom {
		l.kolom[i].kartu = nil
		l.kolom[i].total = 0
	}
	l.semuaBaris = make([]kartuOrderItem, 0, len(semua))
	l.jumlahAktif = 0
	l.jumlahTelat = 0
	l.belumLunas = 0
	l.totalNilai = 0

	sekarang := time.Now()
	for _, ord := range semua {
		daftarBayar, err := l.app.db.DaftarPembayaran(ord.ID)
		if err != nil {
			l.app.setError("Gagal memuat pembayaran order " + ord.Nomor + ": " + err.Error())
			continue
		}
		sisa := core.HitungSisaBayar(ord.Total, daftarBayar)
		item := kartuOrderItem{order: ord, sisaBayar: sisa}
		l.semuaBaris = append(l.semuaBaris, item)

		if ord.Status != core.StatusBatal {
			l.totalNilai += ord.Total
			if sisa > 0 {
				l.belumLunas++
			}
		}
		if core.ApakahTelat(ord.Status, ord.Deadline, sekarang) {
			l.jumlahTelat++
		}

		for i := range l.kolom {
			if l.kolom[i].status == ord.Status {
				l.kolom[i].kartu = append(l.kolom[i].kartu, item)
				l.kolom[i].total += ord.Total
				l.jumlahAktif++
				break
			}
		}
	}
}

func (l *layarAntrean) Layout(gtx layout.Context) layout.Dimensions {
	if l.btnSegarkan.Clicked(gtx) {
		l.muatUlang()
		l.app.setInfo("Data antrean diperbarui")
	}
	if l.btnBaru.Clicked(gtx) {
		l.app.bukaMenu(MenuOrderBaru)
	}
	if l.btnModePapan.Clicked(gtx) {
		l.modeTabel = false
	}
	if l.btnModeTabel.Clicked(gtx) {
		l.modeTabel = true
	}
	if l.edCari.Text() != l.kataTerakir {
		l.muatUlang()
	}

	if l.modeTabel {
		for i := range l.semuaBaris {
			if l.semuaBaris[i].klik.Clicked(gtx) {
				l.app.bukaDetailOrder(l.semuaBaris[i].order.ID)
			}
		}
	} else {
		for i := range l.kolom {
			for j := range l.kolom[i].kartu {
				if l.kolom[i].kartu[j].klik.Clicked(gtx) {
					l.app.bukaDetailOrder(l.kolom[i].kartu[j].order.ID)
				}
			}
		}
	}

	t := l.app.tema
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, l.layoutToolbar)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if l.modeTabel {
				return l.layoutDaftarSemua(gtx)
			}
			return l.layoutPapanKanban(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: t.JarakSM}.Layout(gtx, l.layoutBarRingkasan)
		}),
	)
}

func (l *layarAntrean) layoutToolbar(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(Label(t, "Antrean Order", t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Badge(gtx, t, fmt.Sprintf("%d Aktif", l.jumlahAktif), GayaBadge{
				Teks: t.WarnaPrimer, Latar: t.WarnaInfoLatar, Garis: t.WarnaInfoGaris,
			})
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return InputKotak(gtx, t, &l.edCari, "Cari No. Order, pelanggan, atau catatan...")
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnModePapan, "Papan", pilihVarian(!l.modeTabel))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnModeTabel, fmt.Sprintf("Semua (%d)", len(l.semuaBaris)), pilihVarian(l.modeTabel))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnSegarkan, "Segarkan", TombolSekunder)
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnBaru, "+ Order Baru", TombolPrimer)
		}),
	)
}

func (l *layarAntrean) layoutPapanKanban(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	var anak []layout.FlexChild
	for i := range l.kolom {
		idx := i
		if i > 0 {
			anak = append(anak, layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout))
		}
		anak = append(anak, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return l.layoutSatuKolom(gtx, &l.kolom[idx])
		}))
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, anak...)
}

func (l *layarAntrean) layoutSatuKolom(gtx layout.Context, k *kolomKanban) layout.Dimensions {
	t := l.app.tema
	gaya := t.GayaStatus(k.status)

	return KotakBerbingkai(gtx, t.WarnaPanel, t.WarnaGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{
					Top: t.JarakMD, Bottom: t.JarakSM,
					Left: t.JarakMD, Right: t.JarakMD,
				}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return Badge(gtx, t, fmt.Sprintf("%s (%d)", k.judul, len(k.kartu)), gaya)
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
						layout.Rigid(Label(t, core.FormatRupiah(k.total), t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return GarisHorizontal(gtx, t)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(k.kartu) == 0 {
					return layout.Inset{Top: t.JarakLG}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, Label(t, "Belum ada order", t.UkuranKecil, t.WarnaTeksRedup, false).Layout)
					})
				}
				return layout.Inset{
					Top: t.JarakSM, Bottom: t.JarakSM,
					Left: t.JarakSM, Right: t.JarakSM,
				}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return k.list.Layout(gtx, len(k.kartu), func(gtx layout.Context, i int) layout.Dimensions {
						return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return l.layoutKartuOrder(gtx, &k.kartu[i])
						})
					})
				})
			}),
		)
	})
}

func (l *layarAntrean) layoutKartuOrder(gtx layout.Context, item *kartuOrderItem) layout.Dimensions {
	t := l.app.tema
	ord := item.order
	telat := core.ApakahTelat(ord.Status, ord.Deadline, time.Now())

	latar := t.WarnaKartu
	garis := t.WarnaGaris
	tebalGaris := unit.Dp(1)
	if telat {
		garis = t.WarnaBahaya
	}
	if item.klik.Pressed() {
		latar = t.WarnaSidebarAktif
		garis = t.WarnaPrimer
		tebalGaris = unit.Dp(2)
	} else if item.klik.Hovered() {
		latar = t.WarnaKartuHover
		if !telat {
			garis = t.WarnaPrimer
		}
	}

	return item.klik.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return KotakBerbingkaiTebal(gtx, latar, garis, tebalGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{
				Top: unit.Dp(10), Bottom: unit.Dp(10),
				Left: unit.Dp(10), Right: unit.Dp(10),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(Label(t, ord.Nomor, t.UkuranBody, t.WarnaPrimer, true).Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if telat {
									return Badge(gtx, t, "TELAT", t.GayaTelat())
								}
								if !ord.Deadline.IsZero() {
									return Label(t, ord.Deadline.In(time.Local).Format("02/01 15:04"), t.UkuranKecil, t.WarnaTeksRedup, false).Layout(gtx)
								}
								return Label(t, "Ditunggu", t.UkuranKecil, t.WarnaHijau, true).Layout(gtx)
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
					layout.Rigid(Label(t, ord.NamaPelanggan, t.UkuranBody, t.WarnaTeks, true).Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if ord.Catatan == "" {
							return layout.Dimensions{}
						}
						return layout.Inset{Top: t.JarakXS}.Layout(gtx,
							Label(t, ord.Catatan, t.UkuranKecil, t.WarnaTeksRedup, false).Layout,
						)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if item.sisaBayar == 0 {
									return Badge(gtx, t, "Lunas", t.GayaLunas())
								}
								return Badge(gtx, t, "Sisa "+core.FormatRupiah(item.sisaBayar), t.GayaBelumLunas())
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
							layout.Rigid(Label(t, core.FormatRupiah(ord.Total), t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
						)
					}),
				)
			})
		})
	})
}

func (l *layarAntrean) layoutDaftarSemua(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		if len(l.semuaBaris) == 0 {
			return Label(t, "Belum ada order yang cocok dengan pencarian.", t.UkuranBody, t.WarnaTeksRedup, false).Layout(gtx)
		}
		return l.listTabel.Layout(gtx, len(l.semuaBaris), func(gtx layout.Context, i int) layout.Dimensions {
			item := &l.semuaBaris[i]
			ord := item.order
			latar := t.WarnaKartu
			if item.klik.Hovered() {
				latar = t.WarnaSidebarAktif
			}
			deadlineStr := "Ditunggu"
			if !ord.Deadline.IsZero() {
				deadlineStr = ord.Deadline.In(time.Local).Format("02/01/2006 15:04")
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return item.klik.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						pointer.CursorPointer.Add(gtx.Ops)
						return LatarPolos(gtx, latar, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakSM, Right: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 95, Label(t, ord.Nomor, t.UkuranBody, t.WarnaPrimer, true).Layout)
									}),
									layout.Flexed(1, Label(t, ord.NamaPelanggan, t.UkuranBody, t.WarnaTeks, true).Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 130, func(gtx layout.Context) layout.Dimensions {
											return Badge(gtx, t, string(ord.Status), t.GayaStatus(ord.Status))
										})
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 130, Label(t, deadlineStr, t.UkuranKecil, t.WarnaTeksRedup, false).Layout)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 125, func(gtx layout.Context) layout.Dimensions {
											if item.sisaBayar == 0 {
												return Badge(gtx, t, "Lunas", t.GayaLunas())
											}
											return Badge(gtx, t, "Sisa "+core.FormatRupiah(item.sisaBayar), t.GayaBelumLunas())
										})
									}),
									layout.Rigid(Label(t, core.FormatRupiah(ord.Total), t.UkuranBody, t.WarnaTeks, true).Layout),
								)
							})
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
			)
		})
	})
}

func (l *layarAntrean) layoutBarRingkasan(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return KotakBerbingkai(gtx, t.WarnaKartu, t.WarnaGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(Label(t, "Ctrl+N Order Baru • Klik kartu untuk buka detail, pembayaran & cetak", t.UkuranKecil, t.WarnaTeksRedup, false).Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
				layout.Rigid(Label(t, fmt.Sprintf("%d Telat", l.jumlahTelat), t.UkuranKecil, t.WarnaBahaya, true).Layout),
				layout.Rigid(Label(t, "  |  ", t.UkuranKecil, t.WarnaGarisInput, false).Layout),
				layout.Rigid(Label(t, fmt.Sprintf("%d Belum Lunas", l.belumLunas), t.UkuranKecil, t.WarnaPeringatanTxt, true).Layout),
				layout.Rigid(Label(t, "  |  ", t.UkuranKecil, t.WarnaGarisInput, false).Layout),
				layout.Rigid(Label(t, "Total: "+core.FormatRupiah(l.totalNilai), t.UkuranKecil, t.WarnaPrimer, true).Layout),
			)
		})
	})
}
