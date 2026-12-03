package ui

import (
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"

	"dcprinting/internal/core"
)

const maksGenerasiBackup = 14

type layarPelanggan struct {
	app         *App
	edCari      widget.Editor
	kataTerakir string
	daftar      []core.Pelanggan
	list        widget.List

	edNama    widget.Editor
	edWA      widget.Editor
	edCatatan widget.Editor
	btnSimpan widget.Clickable
}

func baruLayarPelanggan(app *App) *layarPelanggan {
	l := &layarPelanggan{app: app}
	l.list.Axis = layout.Vertical
	for _, ed := range []*widget.Editor{&l.edCari, &l.edNama, &l.edWA, &l.edCatatan} {
		ed.SingleLine = true
	}
	return l
}

func (l *layarPelanggan) muatUlang() {
	l.kataTerakir = l.edCari.Text()
	daftar, err := l.app.db.CariPelanggan(l.kataTerakir)
	if err != nil {
		l.app.setError("Gagal memuat pelanggan: " + err.Error())
		return
	}
	l.daftar = daftar
}

func (l *layarPelanggan) Layout(gtx layout.Context) layout.Dimensions {
	if l.edCari.Text() != l.kataTerakir {
		l.muatUlang()
	}
	if l.btnSimpan.Clicked(gtx) {
		p := &core.Pelanggan{
			Nama:    l.edNama.Text(),
			NomorWA: l.edWA.Text(),
			Catatan: l.edCatatan.Text(),
		}
		if err := l.app.db.SimpanPelanggan(p); err != nil {
			l.app.setError("Gagal menyimpan pelanggan: " + err.Error())
		} else {
			l.edNama.SetText("")
			l.edWA.SetText("")
			l.edCatatan.SetText("")
			l.muatUlang()
			l.app.setInfo("Pelanggan " + p.Nama + " berhasil disimpan")
		}
	}

	t := l.app.tema
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx,
				Label(t, "Data Pelanggan", t.UkuranJudulBesar, t.WarnaTeks, true).Layout,
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.End}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Nama Pelanggan", &l.edNama, "Nama lengkap / instansi")
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Nomor WhatsApp", &l.edWA, "0812-xxxx-xxxx")
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Catatan", &l.edCatatan, "Langganan / reseller")
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnSimpan, "+ Simpan", TombolPrimer)
						}),
					)
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return InputKotak(gtx, t, &l.edCari, "Cari pelanggan berdasarkan nama atau nomor WA...")
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				if len(l.daftar) == 0 {
					return Label(t, "Belum ada data pelanggan.", t.UkuranBody, t.WarnaTeksRedup, false).Layout(gtx)
				}
				return l.list.Layout(gtx, len(l.daftar), func(gtx layout.Context, i int) layout.Dimensions {
					p := l.daftar[i]
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return barisNilai(gtx, t, p.Nama+" • "+p.Catatan, p.NomorWA)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
					)
				})
			})
		}),
	)
}

type layarPengaturan struct {
	app           *App
	edNamaToko    widget.Editor
	edAlamatToko  widget.Editor
	edTelpToko    widget.Editor
	edFolderInduk widget.Editor
	edNamaPrinter widget.Editor
	edLebarNota   widget.Editor
	edFolderBak   widget.Editor
	btnSimpan     widget.Clickable
	btnBackup     widget.Clickable
}

func baruLayarPengaturan(app *App) *layarPengaturan {
	l := &layarPengaturan{app: app}
	for _, ed := range []*widget.Editor{
		&l.edNamaToko, &l.edAlamatToko, &l.edTelpToko,
		&l.edFolderInduk, &l.edNamaPrinter, &l.edLebarNota, &l.edFolderBak,
	} {
		ed.SingleLine = true
	}
	return l
}

func (l *layarPengaturan) muat() {
	ambil := func(kunci, bawaan string) string {
		v, _ := l.app.db.AmbilPengaturan(kunci)
		if strings.TrimSpace(v) == "" {
			return bawaan
		}
		return v
	}
	l.edNamaToko.SetText(ambil("nama_toko", "DCPRINTING"))
	l.edAlamatToko.SetText(ambil("alamat_toko", ""))
	l.edTelpToko.SetText(ambil("telepon_toko", ""))
	l.edFolderInduk.SetText(ambil("folder_induk", `D:\OrderDCPrinting`))
	l.edNamaPrinter.SetText(ambil("nama_printer", ""))
	l.edLebarNota.SetText(ambil("lebar_nota", "58"))
	l.edFolderBak.SetText(ambil("lokasi_backup", `D:\BackupDCPrinting`))
}

func (l *layarPengaturan) simpan() {
	pasangan := map[string]string{
		"nama_toko":     strings.TrimSpace(l.edNamaToko.Text()),
		"alamat_toko":   strings.TrimSpace(l.edAlamatToko.Text()),
		"telepon_toko":  strings.TrimSpace(l.edTelpToko.Text()),
		"folder_induk":  strings.TrimSpace(l.edFolderInduk.Text()),
		"nama_printer":  strings.TrimSpace(l.edNamaPrinter.Text()),
		"lebar_nota":    strings.TrimSpace(l.edLebarNota.Text()),
		"lokasi_backup": strings.TrimSpace(l.edFolderBak.Text()),
	}
	for k, v := range pasangan {
		if err := l.app.db.SimpanPengaturan(k, v); err != nil {
			l.app.setError("Gagal menyimpan pengaturan: " + err.Error())
			return
		}
	}
	l.app.setInfo("Pengaturan berhasil disimpan")
}

func (l *layarPengaturan) Layout(gtx layout.Context) layout.Dimensions {
	if l.btnSimpan.Clicked(gtx) {
		l.simpan()
	}
	if l.btnBackup.Clicked(gtx) {
		path, err := l.app.db.BackupDatabase(strings.TrimSpace(l.edFolderBak.Text()), maksGenerasiBackup)
		if err != nil {
			l.app.setError("Backup gagal: " + err.Error())
		} else {
			l.app.setInfo("Backup database berhasil disimpan ke " + path)
		}
	}

	t := l.app.tema
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx,
				Label(t, "Pengaturan Aplikasi", t.UkuranJudulBesar, t.WarnaTeks, true).Layout,
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Nama Outlet / Toko", &l.edNamaToko, "DCPRINTING")
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Alamat Outlet", &l.edAlamatToko, "Jl. ...")
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Nomor Telepon / WA Outlet", &l.edTelpToko, "0812-xxxx-xxxx")
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Folder Induk Desain (Lokal atau UNC)", &l.edFolderInduk, `\\PC-SERVER\Order`)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
							layout.Flexed(2, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Nama Printer Thermal / Share", &l.edNamaPrinter, `Contoh: POS-58 atau \\PC-KASIR\POS58`)
							}),
							layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Lebar Kertas Nota (58 atau 80)", &l.edLebarNota, "58")
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Folder Lokasi Backup Database", &l.edFolderBak, `D:\BackupDCPrinting`)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakLG}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.btnSimpan, "Simpan Pengaturan", TombolPrimer)
							}),
							layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.btnBackup, "Backup Database Sekarang", TombolSekunder)
							}),
						)
					}),
				)
			})
		}),
	)
}
