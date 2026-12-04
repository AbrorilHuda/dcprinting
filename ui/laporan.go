package ui

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"

	"dcprinting/internal/core"
)

type tabLaporan int

const (
	tabHarian tabLaporan = iota
	tabMingguan
	tabBulanan
	tabTahunan
)

type barisOrderLaporan struct {
	order core.Order
	klik  widget.Clickable
}

type layarLaporan struct {
	app   *App
	tab   tabLaporan
	acuan time.Time

	btnTabHarian   widget.Clickable
	btnTabMingguan widget.Clickable
	btnTabBulanan  widget.Clickable
	btnTabTahunan  widget.Clickable
	btnSebelum     widget.Clickable
	btnSekarang    widget.Clickable
	btnBerikut     widget.Clickable
	btnEksporCSV   widget.Clickable

	labelPeriode string
	ringkas      core.RingkasanPendapatan
	barisRekap   []core.BarisRekapPeriode
	daftarOrder  []barisOrderLaporan
	listTabel    widget.List
}

func baruLayarLaporan(app *App) *layarLaporan {
	l := &layarLaporan{
		app:   app,
		tab:   tabHarian,
		acuan: time.Now(),
	}
	l.listTabel.Axis = layout.Vertical
	return l
}

func (l *layarLaporan) muatUlang() {
	lok := time.Local
	l.barisRekap = nil
	l.daftarOrder = nil

	switch l.tab {
	case tabHarian:
		m, s := core.RentangHari(l.acuan, lok)
		l.labelPeriode = fmt.Sprintf("%s, %s", core.NamaHariSingkatID(l.acuan.In(lok).Weekday()), l.acuan.In(lok).Format("02/01/2006"))
		r, err := l.app.db.RingkasanPendapatanPeriode(m, s)
		if err != nil {
			l.app.setError("Gagal memuat laporan harian: " + err.Error())
			return
		}
		l.ringkas = r
		l.muatDaftarOrder(m, s)

	case tabMingguan:
		m, s := core.RentangMinggu(l.acuan, lok)
		awal := m.In(lok)
		akhir := s.In(lok).AddDate(0, 0, -1)
		l.labelPeriode = fmt.Sprintf("%s - %s", awal.Format("02/01/2006"), akhir.Format("02/01/2006"))
		baris, total, err := l.app.db.RekapMingguanPerHari(l.acuan, lok)
		if err != nil {
			l.app.setError("Gagal memuat laporan mingguan: " + err.Error())
			return
		}
		l.barisRekap = baris
		l.ringkas = total

	case tabBulanan:
		t := l.acuan.In(lok)
		m, s := core.RentangBulan(t.Year(), t.Month(), lok)
		l.labelPeriode = fmt.Sprintf("%s %d", core.NamaBulanID(t.Month()), t.Year())
		r, err := l.app.db.RingkasanPendapatanPeriode(m, s)
		if err != nil {
			l.app.setError("Gagal memuat laporan bulanan: " + err.Error())
			return
		}
		l.ringkas = r
		l.muatDaftarOrder(m, s)

	case tabTahunan:
		tahun := l.acuan.In(lok).Year()
		l.labelPeriode = fmt.Sprintf("Rekap Tahun %d (12 Bulan)", tahun)
		baris, total, err := l.app.db.RekapTahunanPerBulan(tahun, lok)
		if err != nil {
			l.app.setError("Gagal memuat rekap tahunan: " + err.Error())
			return
		}
		l.barisRekap = baris
		l.ringkas = total
	}
}

func (l *layarLaporan) muatDaftarOrder(mulaiUTC, selesaiUTC time.Time) {
	orders, err := l.app.db.DaftarOrderPeriode(mulaiUTC, selesaiUTC)
	if err != nil {
		l.app.setError("Gagal memuat transaksi periode: " + err.Error())
		return
	}
	l.daftarOrder = make([]barisOrderLaporan, 0, len(orders))
	for _, ord := range orders {
		l.daftarOrder = append(l.daftarOrder, barisOrderLaporan{order: ord})
	}
}

func (l *layarLaporan) geserPeriode(arah int) {
	switch l.tab {
	case tabHarian:
		l.acuan = l.acuan.AddDate(0, 0, arah)
	case tabMingguan:
		l.acuan = l.acuan.AddDate(0, 0, 7*arah)
	case tabBulanan:
		l.acuan = l.acuan.AddDate(0, arah, 0)
	case tabTahunan:
		l.acuan = l.acuan.AddDate(arah, 0, 0)
	}
	l.muatUlang()
}

func (l *layarLaporan) eksporCSV() {
	folder := "laporan"
	if err := os.MkdirAll(folder, 0o755); err != nil {
		l.app.setError("Gagal membuat folder laporan: " + err.Error())
		return
	}

	namaTab := [...]string{"harian", "mingguan", "bulanan", "tahunan"}[l.tab]
	namaFile := fmt.Sprintf("laporan_%s_%s.csv", namaTab, l.acuan.In(time.Local).Format("20060102"))
	pathTujuan := filepath.Join(folder, namaFile)

	f, err := os.Create(pathTujuan)
	if err != nil {
		l.app.setError("Gagal membuat file CSV: " + err.Error())
		return
	}
	defer func() { _ = f.Close() }()

	w := csv.NewWriter(f)
	if l.tab == tabMingguan || l.tab == tabTahunan {
		_ = w.Write([]string{"Periode", "Jumlah Order", "Total Omzet (Rp)", "Uang Masuk (Rp)", "Piutang (Rp)"})
		for _, b := range l.barisRekap {
			_ = w.Write([]string{
				b.Label,
				strconv.Itoa(b.JumlahOrder),
				strconv.FormatInt(b.TotalOmzet, 10),
				strconv.FormatInt(b.TotalUangMasuk, 10),
				strconv.FormatInt(b.TotalPiutang, 10),
			})
		}
		_ = w.Write([]string{
			"TOTAL",
			strconv.Itoa(l.ringkas.JumlahOrder),
			strconv.FormatInt(l.ringkas.TotalOmzet, 10),
			strconv.FormatInt(l.ringkas.TotalUangMasuk, 10),
			strconv.FormatInt(l.ringkas.TotalPiutang, 10),
		})
	} else {
		_ = w.Write([]string{"Nomor Order", "Tanggal", "Pelanggan", "Status", "Total (Rp)"})
		for _, item := range l.daftarOrder {
			o := item.order
			_ = w.Write([]string{
				o.Nomor,
				o.DibuatPada.In(time.Local).Format("02/01/2006 15:04"),
				o.NamaPelanggan,
				string(o.Status),
				strconv.FormatInt(o.Total, 10),
			})
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		l.app.setError("Gagal menulis CSV: " + err.Error())
		return
	}

	absPath, _ := filepath.Abs(pathTujuan)
	l.app.setInfo("Laporan berhasil diekspor ke " + absPath)
}

func (l *layarLaporan) tanganiKlik(gtx layout.Context) {
	if l.btnTabHarian.Clicked(gtx) {
		l.tab = tabHarian
		l.muatUlang()
	}
	if l.btnTabMingguan.Clicked(gtx) {
		l.tab = tabMingguan
		l.muatUlang()
	}
	if l.btnTabBulanan.Clicked(gtx) {
		l.tab = tabBulanan
		l.muatUlang()
	}
	if l.btnTabTahunan.Clicked(gtx) {
		l.tab = tabTahunan
		l.muatUlang()
	}
	if l.btnSebelum.Clicked(gtx) {
		l.geserPeriode(-1)
	}
	if l.btnSekarang.Clicked(gtx) {
		l.acuan = time.Now()
		l.muatUlang()
	}
	if l.btnBerikut.Clicked(gtx) {
		l.geserPeriode(1)
	}
	if l.btnEksporCSV.Clicked(gtx) {
		l.eksporCSV()
	}
	for i := range l.daftarOrder {
		if l.daftarOrder[i].klik.Clicked(gtx) {
			l.app.bukaDetailOrder(l.daftarOrder[i].order.ID)
		}
	}
}

func (l *layarLaporan) Layout(gtx layout.Context) layout.Dimensions {
	l.tanganiKlik(gtx)
	t := l.app.tema

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, l.layoutHeaderDanTab)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, l.layoutNavigasiPeriode)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, l.layoutKartuRingkasan)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if l.tab == tabMingguan || l.tab == tabTahunan {
				return l.layoutTabelRekap(gtx)
			}
			return l.layoutTabelOrder(gtx)
		}),
	)
}

func (l *layarLaporan) layoutHeaderDanTab(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(Label(t, "Laporan Pendapatan", t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnTabHarian, "Harian", pilihVarian(l.tab == tabHarian))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnTabMingguan, "Mingguan", pilihVarian(l.tab == tabMingguan))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnTabBulanan, "Bulanan", pilihVarian(l.tab == tabBulanan))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnTabTahunan, "Rekap 1 Tahun", pilihVarian(l.tab == tabTahunan))
		}),
	)
}

func (l *layarLaporan) layoutNavigasiPeriode(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnSebelum, "< Sebelumnya", TombolSekunder)
			}),
			layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnSekarang, "Periode Ini", TombolSekunder)
			}),
			layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnBerikut, "Berikutnya >", TombolSekunder)
			}),
			layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
			layout.Rigid(Label(t, l.labelPeriode, t.UkuranJudul, t.WarnaPrimer, true).Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnEksporCSV, "Ekspor CSV (Excel)", TombolHijau)
			}),
		)
	})
}

func (l *layarLaporan) layoutKartuRingkasan(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	r := l.ringkas
	rincianMetode := fmt.Sprintf("Tunai %s • QRIS %s • Trf %s",
		core.FormatRupiah(r.UangMasukTunai),
		core.FormatRupiah(r.UangMasukQRIS),
		core.FormatRupiah(r.UangMasukTransfer),
	)

	kartuStat := func(judul, nilai, sub string, warnaNilai GayaBadge) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return KotakBerbingkai(gtx, t.WarnaKartu, t.WarnaGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: t.JarakMD, Bottom: t.JarakMD, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(Label(t, judul, t.UkuranKecil, t.WarnaTeksRedup, true).Layout),
						layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
						layout.Rigid(Label(t, nilai, t.UkuranJudul, warnaNilai.Teks, true).Layout),
						layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
						layout.Rigid(Label(t, sub, t.UkuranKecil, t.WarnaTeksSekunder, false).Layout),
					)
				})
			})
		}
	}

	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(1, kartuStat("TOTAL OMZET", core.FormatRupiah(r.TotalOmzet), fmt.Sprintf("%d order aktif/selesai", r.JumlahOrder), GayaBadge{Teks: t.WarnaPrimer})),
		layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
		layout.Flexed(1, kartuStat("UANG MASUK (KAS)", core.FormatRupiah(r.TotalUangMasuk), rincianMetode, t.GayaLunas())),
		layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
		layout.Flexed(1, kartuStat("PIUTANG TERBUKA", core.FormatRupiah(r.TotalPiutang), "Sisa tagihan belum lunas", t.GayaBelumLunas())),
	)
}

func (l *layarLaporan) layoutTabelRekap(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return barisKolomRekap(gtx, t, "PERIODE", "ORDER", "OMZET", "UANG MASUK", "PIUTANG", true)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return l.listTabel.Layout(gtx, len(l.barisRekap), func(gtx layout.Context, i int) layout.Dimensions {
					b := l.barisRekap[i]
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return barisKolomRekap(gtx, t,
									b.Label,
									strconv.Itoa(b.JumlahOrder),
									core.FormatRupiah(b.TotalOmzet),
									core.FormatRupiah(b.TotalUangMasuk),
									core.FormatRupiah(b.TotalPiutang),
									false,
								)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return LatarPolos(gtx, t.WarnaSidebarAktif, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return barisKolomRekap(gtx, t,
							"TOTAL PERIODE",
							strconv.Itoa(l.ringkas.JumlahOrder),
							core.FormatRupiah(l.ringkas.TotalOmzet),
							core.FormatRupiah(l.ringkas.TotalUangMasuk),
							core.FormatRupiah(l.ringkas.TotalPiutang),
							true,
						)
					})
				})
			}),
		)
	})
}

func (l *layarLaporan) layoutTabelOrder(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		if len(l.daftarOrder) == 0 {
			return Label(t, "Belum ada transaksi pada periode ini.", t.UkuranBody, t.WarnaTeksRedup, false).Layout(gtx)
		}
		return l.listTabel.Layout(gtx, len(l.daftarOrder), func(gtx layout.Context, i int) layout.Dimensions {
			item := &l.daftarOrder[i]
			ord := item.order
			latar := t.WarnaKartu
			if item.klik.Hovered() {
				latar = t.WarnaSidebarAktif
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
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 130, Label(t, ord.DibuatPada.In(time.Local).Format("02/01/2006 15:04"), t.UkuranKecil, t.WarnaTeksRedup, false).Layout)
									}),
									layout.Flexed(1, Label(t, ord.NamaPelanggan, t.UkuranBody, t.WarnaTeks, true).Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return BatasLebar(gtx, 125, func(gtx layout.Context) layout.Dimensions {
											return Badge(gtx, t, string(ord.Status), t.GayaStatus(ord.Status))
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

func barisKolomRekap(gtx layout.Context, t *Tema, c1, c2, c3, c4, c5 string, tebal bool) layout.Dimensions {
	warna := t.WarnaTeks
	if tebal {
		warna = t.WarnaPrimer
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(2, Label(t, c1, t.UkuranBody, warna, tebal).Layout),
		layout.Flexed(1, Label(t, c2, t.UkuranBody, warna, tebal).Layout),
		layout.Flexed(2, Label(t, c3, t.UkuranBody, warna, tebal).Layout),
		layout.Flexed(2, Label(t, c4, t.UkuranBody, warna, tebal).Layout),
		layout.Flexed(2, Label(t, c5, t.UkuranBody, warna, tebal).Layout),
	)
}
