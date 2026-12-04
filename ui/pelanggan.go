package ui

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"dcprinting/internal/core"
	"dcprinting/internal/storage"
)

type filterPelanggan int

const (
	filterPelSemua filterPelanggan = iota
	filterPelMember
	filterPelPiutang
)

type barisPelanggan struct {
	pel     core.Pelanggan
	ringkas core.RingkasanPelanggan
	klik    widget.Clickable
}

type barisOrderPelanggan struct {
	order core.Order
	klik  widget.Clickable
}

type layarPelanggan struct {
	app         *App
	edCari      widget.Editor
	kataTerakir string
	filter      filterPelanggan
	btnFilSemua widget.Clickable
	btnFilMem   widget.Clickable
	btnFilPiu   widget.Clickable
	btnBaru     widget.Clickable

	daftar     []barisPelanggan
	listKiri   widget.List
	scrollForm widget.List

	// Form tambah / edit pelanggan
	idEdit          int64
	kodeMemberEdit  string
	edNama          widget.Editor
	edInstansi      widget.Editor
	edWA            widget.Editor
	edDiskonPersen  widget.Editor
	edCatatan       widget.Editor
	tipeMember      core.TipeMember
	btnTipeReguler  widget.Clickable
	btnTipeSilver   widget.Clickable
	btnTipeGold     widget.Clickable
	btnTipeInstansi widget.Clickable
	btnSimpan       widget.Clickable
	btnReset        widget.Clickable

	// Detail & riwayat pelanggan terpilih
	ringkasAktif core.RingkasanPelanggan
	riwayatOrder []barisOrderPelanggan
	btnBuatOrder widget.Clickable
	btnSalinID   widget.Clickable
}

func baruLayarPelanggan(app *App) *layarPelanggan {
	l := &layarPelanggan{
		app:        app,
		tipeMember: core.MemberReguler,
	}
	l.listKiri.Axis = layout.Vertical
	l.scrollForm.Axis = layout.Vertical
	for _, ed := range []*widget.Editor{
		&l.edCari, &l.edNama, &l.edInstansi, &l.edWA, &l.edDiskonPersen, &l.edCatatan,
	} {
		ed.SingleLine = true
	}
	l.resetForm()
	return l
}

func (l *layarPelanggan) resetForm() {
	l.idEdit = 0
	l.kodeMemberEdit = ""
	l.edNama.SetText("")
	l.edInstansi.SetText("")
	l.edWA.SetText("")
	l.edDiskonPersen.SetText("0")
	l.edCatatan.SetText("")
	l.tipeMember = core.MemberReguler
	l.ringkasAktif = core.RingkasanPelanggan{}
	l.riwayatOrder = nil
}

func (l *layarPelanggan) pilihPelanggan(b barisPelanggan) {
	l.idEdit = b.pel.ID
	l.kodeMemberEdit = b.pel.KodeMember
	l.edNama.SetText(b.pel.Nama)
	l.edInstansi.SetText(b.pel.Instansi)
	l.edWA.SetText(b.pel.NomorWA)
	l.edDiskonPersen.SetText(strconv.Itoa(b.pel.DiskonPersen))
	l.edCatatan.SetText(b.pel.Catatan)
	l.tipeMember = b.pel.TipeMember
	if l.tipeMember == "" {
		l.tipeMember = core.MemberReguler
	}
	l.ringkasAktif = b.ringkas

	l.riwayatOrder = nil
	if orders, err := l.app.db.DaftarOrder(storage.FilterOrder{PelangganID: b.pel.ID}); err == nil {
		maks := len(orders)
		if maks > 5 {
			maks = 5
		}
		for _, ord := range orders[:maks] {
			l.riwayatOrder = append(l.riwayatOrder, barisOrderPelanggan{order: ord})
		}
	}
}

func (l *layarPelanggan) muatUlang() {
	l.kataTerakir = l.edCari.Text()
	semua, err := l.app.db.CariPelanggan(l.kataTerakir)
	if err != nil {
		l.app.setError("Gagal memuat pelanggan: " + err.Error())
		return
	}

	l.daftar = nil
	for _, p := range semua {
		ringkas, _ := l.app.db.RingkasanPelanggan(p.ID)
		if l.filter == filterPelMember && p.TipeMember == core.MemberReguler && p.DiskonPersen == 0 {
			continue
		}
		if l.filter == filterPelPiutang && ringkas.TotalPiutang <= 0 {
			continue
		}
		l.daftar = append(l.daftar, barisPelanggan{pel: p, ringkas: ringkas})
	}
}

func (l *layarPelanggan) diskonBawaanTipe(tipe core.TipeMember) int {
	switch tipe {
	case core.MemberSilver:
		return l.app.diskonBawaanMember("diskon_member_silver", 5)
	case core.MemberGold:
		return l.app.diskonBawaanMember("diskon_member_gold", 10)
	case core.MemberReguler:
		return 0
	default:
		v, _ := strconv.Atoi(strings.TrimSpace(l.edDiskonPersen.Text()))
		return v
	}
}

func (l *layarPelanggan) simpanForm() {
	diskon, err := strconv.Atoi(strings.TrimSpace(l.edDiskonPersen.Text()))
	if err != nil || diskon < 0 || diskon > 100 {
		l.app.setError("Diskon member harus angka antara 0 sampai 100 (%)")
		return
	}

	p := &core.Pelanggan{
		ID:           l.idEdit,
		KodeMember:   l.kodeMemberEdit,
		Nama:         l.edNama.Text(),
		Instansi:     l.edInstansi.Text(),
		NomorWA:      l.edWA.Text(),
		TipeMember:   l.tipeMember,
		DiskonPersen: diskon,
		Catatan:      l.edCatatan.Text(),
	}
	if err := l.app.db.SimpanPelanggan(p); err != nil {
		l.app.setError("Gagal menyimpan pelanggan: " + err.Error())
		return
	}

	aksi := "ditambahkan"
	if l.idEdit > 0 {
		aksi = "diperbarui"
	}
	l.muatUlang()
	infoKode := ""
	if p.KodeMember != "" {
		infoKode = " • ID Member: " + p.KodeMember
		// Tetap tampilkan member yang baru disimpan agar ID 8 digitnya bisa langsung dilihat/difoto.
		ringkas, _ := l.app.db.RingkasanPelanggan(p.ID)
		l.pilihPelanggan(barisPelanggan{pel: *p, ringkas: ringkas})
	} else {
		l.resetForm()
	}
	l.app.setInfo(fmt.Sprintf("Pelanggan %q (%s %d%%%s) berhasil %s", p.Nama, p.TipeMember, p.DiskonPersen, infoKode, aksi))
}

func (l *layarPelanggan) tanganiKlik(gtx layout.Context) {
	if l.edCari.Text() != l.kataTerakir {
		l.muatUlang()
	}
	if l.btnFilSemua.Clicked(gtx) {
		l.filter = filterPelSemua
		l.muatUlang()
	}
	if l.btnFilMem.Clicked(gtx) {
		l.filter = filterPelMember
		l.muatUlang()
	}
	if l.btnFilPiu.Clicked(gtx) {
		l.filter = filterPelPiutang
		l.muatUlang()
	}
	if l.btnBaru.Clicked(gtx) || l.btnReset.Clicked(gtx) {
		l.resetForm()
	}
	if l.btnTipeReguler.Clicked(gtx) {
		l.tipeMember = core.MemberReguler
		l.edDiskonPersen.SetText(strconv.Itoa(l.diskonBawaanTipe(core.MemberReguler)))
	}
	if l.btnTipeSilver.Clicked(gtx) {
		l.tipeMember = core.MemberSilver
		l.edDiskonPersen.SetText(strconv.Itoa(l.diskonBawaanTipe(core.MemberSilver)))
	}
	if l.btnTipeGold.Clicked(gtx) {
		l.tipeMember = core.MemberGold
		l.edDiskonPersen.SetText(strconv.Itoa(l.diskonBawaanTipe(core.MemberGold)))
	}
	if l.btnTipeInstansi.Clicked(gtx) {
		l.tipeMember = core.MemberInstansi
	}
	if l.btnSimpan.Clicked(gtx) {
		l.simpanForm()
	}
	for i := range l.daftar {
		if l.daftar[i].klik.Clicked(gtx) {
			l.pilihPelanggan(l.daftar[i])
		}
	}
	for i := range l.riwayatOrder {
		if l.riwayatOrder[i].klik.Clicked(gtx) {
			l.app.bukaDetailOrder(l.riwayatOrder[i].order.ID)
		}
	}
	if l.btnBuatOrder.Clicked(gtx) && l.idEdit > 0 {
		if pel, err := l.app.db.AmbilPelanggan(l.idEdit); err == nil {
			l.app.bukaOrderBaruUntukPelanggan(pel)
		}
	}
	if l.btnSalinID.Clicked(gtx) && l.kodeMemberEdit != "" {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(l.kodeMemberEdit)),
		})
		l.app.setInfo("ID Member " + l.kodeMemberEdit + " disalin ke clipboard")
	}
}

func (l *layarPelanggan) Layout(gtx layout.Context) layout.Dimensions {
	l.tanganiKlik(gtx)
	t := l.app.tema

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(Label(t, "Data Pelanggan & Member", t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Badge(gtx, t, fmt.Sprintf("%d Kontak", len(l.daftar)), GayaBadge{
							Teks: t.WarnaPrimer, Latar: t.WarnaInfoLatar, Garis: t.WarnaInfoGaris,
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnBaru, "+ Pelanggan Baru", TombolPrimer)
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, l.layoutKolomDaftar),
				layout.Rigid(layout.Spacer{Width: t.JarakLG}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return BatasLebar(gtx, 420, l.layoutKolomForm)
				}),
			)
		}),
	)
}

func (l *layarPelanggan) layoutKolomDaftar(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return InputKotak(gtx, t, &l.edCari, "Cari ID Member (8 digit), nama, instansi, atau WA...")
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnFilSemua, "Semua", pilihVarian(l.filter == filterPelSemua))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnFilMem, "Member", pilihVarian(l.filter == filterPelMember))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnFilPiu, "Piutang", pilihVarian(l.filter == filterPelPiutang))
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				if len(l.daftar) == 0 {
					return Label(t, "Belum ada pelanggan yang cocok.", t.UkuranBody, t.WarnaTeksRedup, false).Layout(gtx)
				}
				return l.listKiri.Layout(gtx, len(l.daftar), func(gtx layout.Context, i int) layout.Dimensions {
					return l.layoutBarisPelanggan(gtx, &l.daftar[i])
				})
			})
		}),
	)
}

func (l *layarPelanggan) layoutBarisPelanggan(gtx layout.Context, item *barisPelanggan) layout.Dimensions {
	t := l.app.tema
	p := item.pel
	terpilih := l.idEdit == p.ID

	latar := t.WarnaKartu
	if terpilih {
		latar = t.WarnaSidebarAktif
	} else if item.klik.Hovered() {
		latar = t.WarnaKartuHover
	}

	labelMember := string(p.TipeMember)
	if p.DiskonPersen > 0 {
		labelMember = fmt.Sprintf("%s (%d%%)", p.TipeMember, p.DiskonPersen)
	}
	gayaMember := GayaBadge{Teks: t.WarnaTeksSekunder, Latar: t.WarnaPanel, Garis: t.WarnaGaris}
	if p.TipeMember == core.MemberGold {
		gayaMember = t.GayaStatus(core.StatusMenungguACC)
	} else if p.TipeMember == core.MemberSilver || p.TipeMember == core.MemberInstansi {
		gayaMember = GayaBadge{Teks: t.WarnaPrimer, Latar: t.WarnaInfoLatar, Garis: t.WarnaInfoGaris}
	}

	subBaris := p.NomorWA
	if p.Instansi != "" {
		if subBaris != "" {
			subBaris = p.Instansi + " • " + subBaris
		} else {
			subBaris = p.Instansi
		}
	}
	if p.KodeMember != "" {
		if subBaris != "" {
			subBaris = "ID " + p.KodeMember + " • " + subBaris
		} else {
			subBaris = "ID " + p.KodeMember
		}
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return item.klik.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				pointer.CursorPointer.Add(gtx.Ops)
				return LatarPolos(gtx, latar, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakSM, Right: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(Label(t, p.Nama, t.UkuranBody, t.WarnaTeks, true).Layout),
									layout.Rigid(Label(t, subBaris, t.UkuranKecil, t.WarnaTeksRedup, false).Layout),
								)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if p.KodeMember == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Right: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return Badge(gtx, t, "ID "+p.KodeMember, GayaBadge{
										Teks: t.WarnaPrimer, Latar: t.WarnaInfoLatar, Garis: t.WarnaInfoGaris,
									})
								})
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return Badge(gtx, t, labelMember, gayaMember)
							}),
							layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if item.ringkas.TotalPiutang > 0 {
									return Badge(gtx, t, "Piutang "+core.FormatRupiah(item.ringkas.TotalPiutang), t.GayaBelumLunas())
								}
								return Label(t, core.FormatRupiah(item.ringkas.TotalBelanja), t.UkuranKecil, t.WarnaTeksSekunder, true).Layout(gtx)
							}),
						)
					})
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
	)
}

func (l *layarPelanggan) layoutKolomForm(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	judul := "TAMBAH PELANGGAN / MEMBER"
	if l.idEdit > 0 {
		judul = "EDIT DATA PELANGGAN & MEMBER"
	}

	bagian := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return Label(t, judul, t.UkuranSubjudul, t.WarnaPrimer, true).Layout(gtx)
		},
	}

	if l.kodeMemberEdit != "" {
		bagian = append(bagian, func(gtx layout.Context) layout.Dimensions {
			return KotakBerbingkai(gtx, t.WarnaSidebarAktif, t.WarnaPrimer, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: t.JarakMD, Bottom: t.JarakMD, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(Label(t, "KARTU ID MEMBER (SIAP DISIMPAN / DIFOTO)", t.UkuranLabel, t.WarnaPrimer, true).Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return Tombol(gtx, t, &l.btnSalinID, "Salin ID", TombolSekunder)
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
						layout.Rigid(Label(t, l.kodeMemberEdit, t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
						layout.Rigid(Label(t, fmt.Sprintf("%s • %s (%s%%)", l.edNama.Text(), l.tipeMember, l.edDiskonPersen.Text()), t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
					)
				})
			})
		})
	}

	bagian = append(bagian,
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nama Pelanggan", &l.edNama, "Contoh: Bpk. Bambang Wijaya")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nama Usaha / Instansi (opsional)", &l.edInstansi, "Contoh: PT Sinar Grafika")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nomor WhatsApp", &l.edWA, "0812-xxxx-xxxx")
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(Label(t, "Tipe Keanggotaan (Member)", t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
				layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnTipeReguler, "Reguler", pilihVarian(l.tipeMember == core.MemberReguler))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnTipeSilver, "Silver", pilihVarian(l.tipeMember == core.MemberSilver))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnTipeGold, "Gold", pilihVarian(l.tipeMember == core.MemberGold))
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnTipeInstansi, "Instansi", pilihVarian(l.tipeMember == core.MemberInstansi))
						}),
					)
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Diskon Member (%) — bisa diatur bebas 0-100", &l.edDiskonPersen, "0")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Catatan Khusus", &l.edCatatan, "Contoh: Reseller cetak rutin")
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnSimpan, "Simpan Pelanggan", TombolPrimer)
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnReset, "Reset", TombolSekunder)
				}),
			)
		},
	)

	if l.idEdit > 0 {
		bagian = append(bagian,
			func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) },
			func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnBuatOrder, "+ Buat Order untuk Pelanggan Ini", TombolHijau)
			},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(Label(t, "RINGKASAN TRANSAKSI", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, fmt.Sprintf("Total Belanja (%d order)", l.ringkasAktif.JumlahOrder), core.FormatRupiah(l.ringkasAktif.TotalBelanja))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, "Piutang Aktif", core.FormatRupiah(l.ringkasAktif.TotalPiutang))
					}),
				)
			},
			func(gtx layout.Context) layout.Dimensions {
				anak := []layout.FlexChild{
					layout.Rigid(Label(t, "RIWAYAT ORDER TERAKHIR", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
				}
				if len(l.riwayatOrder) == 0 {
					anak = append(anak, layout.Rigid(Label(t, "Belum ada order.", t.UkuranKecil, t.WarnaTeksRedup, false).Layout))
				}
				for i := range l.riwayatOrder {
					idx := i
					ord := l.riwayatOrder[idx].order
					anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return l.riwayatOrder[idx].klik.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							pointer.CursorPointer.Add(gtx.Ops)
							return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								kiri := fmt.Sprintf("%s • %s (%s)", ord.Nomor, ord.Status, ord.DibuatPada.In(time.Local).Format("02/01"))
								return barisNilai(gtx, t, kiri, core.FormatRupiah(ord.Total))
							})
						})
					}))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
			},
		)
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return l.scrollForm.Layout(gtx, len(bagian), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, bagian[i])
		})
	})
}
