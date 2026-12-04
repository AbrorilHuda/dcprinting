package ui

import (
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"
)

const maksGenerasiBackup = 14

type layarPengaturan struct {
	app            *App
	scroll         widget.List
	edNamaToko     widget.Editor
	edAlamatToko   widget.Editor
	edTelpToko     widget.Editor
	edFolderInduk  widget.Editor
	edNamaPrinter  widget.Editor
	edLebarNota    widget.Editor
	edFolderBak    widget.Editor
	edDiskonSilver widget.Editor
	edDiskonGold   widget.Editor
	btnSimpan      widget.Clickable
	btnBackup      widget.Clickable
}

func baruLayarPengaturan(app *App) *layarPengaturan {
	l := &layarPengaturan{app: app}
	l.scroll.Axis = layout.Vertical
	for _, ed := range []*widget.Editor{
		&l.edNamaToko, &l.edAlamatToko, &l.edTelpToko,
		&l.edFolderInduk, &l.edNamaPrinter, &l.edLebarNota, &l.edFolderBak,
		&l.edDiskonSilver, &l.edDiskonGold,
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
	l.edDiskonSilver.SetText(ambil("diskon_member_silver", "5"))
	l.edDiskonGold.SetText(ambil("diskon_member_gold", "10"))
}

func (l *layarPengaturan) simpan() {
	discSilver, errS := strconv.Atoi(strings.TrimSpace(l.edDiskonSilver.Text()))
	discGold, errG := strconv.Atoi(strings.TrimSpace(l.edDiskonGold.Text()))
	if errS != nil || discSilver < 0 || discSilver > 100 || errG != nil || discGold < 0 || discGold > 100 {
		l.app.setError("Diskon bawaan Silver dan Gold harus angka 0 sampai 100 (%)")
		return
	}

	pasangan := map[string]string{
		"nama_toko":            strings.TrimSpace(l.edNamaToko.Text()),
		"alamat_toko":          strings.TrimSpace(l.edAlamatToko.Text()),
		"telepon_toko":         strings.TrimSpace(l.edTelpToko.Text()),
		"folder_induk":         strings.TrimSpace(l.edFolderInduk.Text()),
		"nama_printer":         strings.TrimSpace(l.edNamaPrinter.Text()),
		"lebar_nota":           strings.TrimSpace(l.edLebarNota.Text()),
		"lokasi_backup":        strings.TrimSpace(l.edFolderBak.Text()),
		"diskon_member_silver": strconv.Itoa(discSilver),
		"diskon_member_gold":   strconv.Itoa(discGold),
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
	baris := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nama Outlet / Toko", &l.edNamaToko, "DCPRINTING")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Alamat Outlet", &l.edAlamatToko, "Jl. ...")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Nomor Telepon / WA Outlet", &l.edTelpToko, "0812-xxxx-xxxx")
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Folder Induk Desain (Lokal atau UNC)", &l.edFolderInduk, `\\PC-SERVER\Order`)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(2, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Nama Printer Thermal / Share", &l.edNamaPrinter, `Contoh: POS-58 atau \\PC-KASIR\POS58`)
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Lebar Kertas Nota (58 atau 80)", &l.edLebarNota, "58")
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Diskon Bawaan Member Silver (%)", &l.edDiskonSilver, "5")
				}),
				layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Diskon Bawaan Member Gold (%)", &l.edDiskonGold, "10")
				}),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return InputBerlabel(gtx, t, "Folder Lokasi Backup Database", &l.edFolderBak, `D:\BackupDCPrinting`)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSimpan, "Simpan Pengaturan", TombolPrimer)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnBackup, "Backup Database Sekarang", TombolSekunder)
					}),
				)
			})
		},
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx,
				Label(t, "Pengaturan Aplikasi", t.UkuranJudulBesar, t.WarnaTeks, true).Layout,
			)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				return l.scroll.Layout(gtx, len(baris), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, baris[i])
				})
			})
		}),
	)
}
