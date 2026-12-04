package ui

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/widget"

	"dcprinting/internal/core"
	"dcprinting/internal/printing"
)

type layarDetailOrder struct {
	app *App

	order      core.Order
	pelanggan  core.Pelanggan
	pembayaran []core.Pembayaran
	riwayat    []core.RiwayatStatus

	scrollKiri  widget.List
	scrollKanan widget.List

	// Navigasi & aksi folder/WA/cetak
	btnKembali      widget.Clickable
	btnBukaFolder   widget.Clickable
	btnSalinPath    widget.Clickable
	btnWAACC        widget.Clickable
	btnWASiap       widget.Clickable
	btnWABayar      widget.Clickable
	btnCetakNota    widget.Clickable
	btnCetakSPK     widget.Clickable
	btnTutupPreview widget.Clickable

	// Aksi perpindahan status
	edNamaACC     widget.Editor
	edAlasanBatal widget.Editor
	btnKeACC      widget.Clickable
	btnRevisi     widget.Clickable
	btnKeProduksi widget.Clickable
	btnKeSiap     widget.Clickable
	btnKeSelesai  widget.Clickable
	btnBatalOrder widget.Clickable

	// Pembayaran tambahan
	edBayarNominal widget.Editor
	edBayarCatatan widget.Editor
	metodeBayar    core.MetodeBayar
	btnBayarTunai  widget.Clickable
	btnBayarQRIS   widget.Clickable
	btnBayarTrf    widget.Clickable
	btnSimpanBayar widget.Clickable

	// Pratinjau cetak terakhir
	pratinjauCetak string
	sudahCetakNota bool
	sudahCetakSPK  bool
}

func baruLayarDetailOrder(app *App) *layarDetailOrder {
	l := &layarDetailOrder{
		app:         app,
		metodeBayar: core.MetodeTunai,
	}
	l.scrollKiri.Axis = layout.Vertical
	l.scrollKanan.Axis = layout.Vertical
	for _, ed := range []*widget.Editor{&l.edNamaACC, &l.edAlasanBatal, &l.edBayarNominal, &l.edBayarCatatan} {
		ed.SingleLine = true
	}
	return l
}

func (l *layarDetailOrder) muat(orderID int64) {
	ord, err := l.app.db.AmbilOrder(orderID)
	if err != nil {
		l.app.setError("Gagal memuat detail order: " + err.Error())
		return
	}
	l.order = ord
	l.pratinjauCetak = ""
	l.sudahCetakNota = false
	l.sudahCetakSPK = false

	if ord.PelangganID > 0 {
		if pel, err := l.app.db.AmbilPelanggan(ord.PelangganID); err == nil {
			l.pelanggan = pel
		}
	} else {
		l.pelanggan = core.Pelanggan{Nama: ord.NamaPelanggan}
	}

	l.pembayaran, _ = l.app.db.DaftarPembayaran(ord.ID)
	l.riwayat, _ = l.app.db.DaftarRiwayatStatus(ord.ID)

	if l.edNamaACC.Text() == "" {
		l.edNamaACC.SetText(ord.NamaPelanggan)
	}
}

func (l *layarDetailOrder) pindahStatus(ke core.StatusOrder) {
	in := core.InputUbahStatus{
		Waktu:    time.Now().UTC(),
		Pengguna: "Kasir",
		NamaACC:  l.edNamaACC.Text(),
		Catatan:  l.edAlasanBatal.Text(),
	}
	if _, err := l.app.db.UbahStatusOrder(l.order.ID, ke, in); err != nil {
		l.app.setError("Gagal mengubah status: " + err.Error())
		return
	}
	l.edAlasanBatal.SetText("")
	l.muat(l.order.ID)
	l.app.setInfo(fmt.Sprintf("Status order %s diubah menjadi %s", l.order.Nomor, ke))
}

func (l *layarDetailOrder) tambahPembayaran() {
	nominal := parseInt64Tenang(l.edBayarNominal.Text())
	if nominal <= 0 {
		l.app.setError("Nominal pembayaran harus lebih dari Rp0")
		return
	}

	sisaSebelum := core.HitungSisaBayar(l.order.Total, l.pembayaran)
	kembalian := int64(0)
	jumlahDicatat := nominal
	if l.metodeBayar == core.MetodeTunai && sisaSebelum > 0 && nominal > sisaSebelum {
		k, err := core.HitungKembalian(nominal, sisaSebelum)
		if err == nil {
			kembalian = k
			jumlahDicatat = sisaSebelum
		}
	}

	p := &core.Pembayaran{
		OrderID:      l.order.ID,
		Jumlah:       jumlahDicatat,
		UangDiterima: nominal,
		Kembalian:    kembalian,
		Metode:       l.metodeBayar,
		Waktu:        time.Now().UTC(),
		Catatan:      strings.TrimSpace(l.edBayarCatatan.Text()),
	}
	if err := l.app.db.TambahPembayaran(p); err != nil {
		l.app.setError("Gagal menyimpan pembayaran: " + err.Error())
		return
	}
	l.edBayarNominal.SetText("")
	l.edBayarCatatan.SetText("")
	l.muat(l.order.ID)

	if kembalian > 0 {
		l.app.setInfo(fmt.Sprintf("Pembayaran %s dicatat. Kembalian tunai: %s", core.FormatRupiah(jumlahDicatat), core.FormatRupiah(kembalian)))
	} else {
		l.app.setInfo(fmt.Sprintf("Pembayaran %s (%s) berhasil dicatat", core.FormatRupiah(jumlahDicatat), l.metodeBayar))
	}
}

func (l *layarDetailOrder) kirimWA(jenis core.JenisPesanWA) {
	sisa := core.HitungSisaBayar(l.order.Total, l.pembayaran)
	pesan := core.TemplatePesanWA(jenis, core.DataPesanWA{
		NamaPelanggan: l.order.NamaPelanggan,
		NomorOrder:    l.order.Nomor,
		SisaBayar:     sisa,
	})
	link, err := core.BuatLinkWA(l.pelanggan.NomorWA, pesan)
	if err != nil {
		l.app.setError("Nomor WhatsApp tidak valid: " + err.Error())
		return
	}
	if err := bukaTautanBrowser(link); err != nil {
		l.app.setError("Gagal membuka WhatsApp: " + err.Error())
		return
	}
	l.app.setInfo("Membuka WhatsApp untuk " + l.order.NamaPelanggan)
}

func (l *layarDetailOrder) dataCetak(salinan bool) printing.DataCetak {
	lebarStr, _ := l.app.db.AmbilPengaturan("lebar_nota")
	lebar, _ := strconv.Atoi(strings.TrimSpace(lebarStr))
	if lebar != printing.LebarKertas80mm {
		lebar = printing.LebarKertas58mm
	}

	var namaACC string
	var waktuACC time.Time
	for _, r := range l.riwayat {
		if r.NamaACC != "" {
			namaACC = r.NamaACC
			waktuACC = r.Waktu
		}
	}

	return printing.DataCetak{
		Toko:        l.app.infoTokoDariPengaturan(),
		Order:       l.order,
		Pembayaran:  l.pembayaran,
		Kasir:       "Kasir",
		NomorWA:     l.pelanggan.NomorWA,
		KodeMember:  l.pelanggan.KodeMember,
		TipeMember:  l.pelanggan.TipeMember,
		NamaACC:     namaACC,
		WaktuACC:    waktuACC,
		LebarKertas: lebar,
		Salinan:     salinan,
		LokasiWaktu: time.Local,
	}
}

func (l *layarDetailOrder) cetak(adalahSPK bool) {
	var doc *printing.DokumenESCPOS
	var err error
	if adalahSPK {
		doc, err = printing.BuatSPK(l.dataCetak(l.sudahCetakSPK))
		if err == nil {
			l.sudahCetakSPK = true
		}
	} else {
		doc, err = printing.BuatNota(l.dataCetak(l.sudahCetakNota))
		if err == nil {
			l.sudahCetakNota = true
		}
	}
	if err != nil {
		l.app.setError("Gagal menyusun dokumen cetak: " + err.Error())
		return
	}

	l.pratinjauCetak = doc.Teks()
	namaPrinter, _ := l.app.db.AmbilPengaturan("nama_printer")
	if strings.TrimSpace(namaPrinter) == "" {
		l.app.setInfo("Pratinjau cetak ditampilkan (atur nama printer di Pengaturan untuk cetak langsung)")
		return
	}
	if err := printing.KirimKePrinter(namaPrinter, doc.Bytes()); err != nil {
		l.app.setError("Printer tidak terjangkau (pratinjau tetap tampil): " + err.Error())
		return
	}
	l.app.setInfo("Dokumen berhasil dikirim ke printer " + namaPrinter)
}

func (l *layarDetailOrder) tanganiKlik(gtx layout.Context) {
	if l.btnKembali.Clicked(gtx) {
		l.app.bukaMenu(MenuAntrean)
	}
	if l.btnBukaFolder.Clicked(gtx) {
		if err := bukaFolderWindows(l.order.FolderPath); err != nil {
			l.app.setError(err.Error())
		} else {
			l.app.setInfo("Membuka Windows Explorer: " + l.order.FolderPath)
		}
	}
	if l.btnSalinPath.Clicked(gtx) {
		if strings.TrimSpace(l.order.FolderPath) == "" {
			l.app.setError("Path folder desain belum tersedia")
		} else {
			gtx.Execute(clipboard.WriteCmd{
				Type: "application/text",
				Data: io.NopCloser(strings.NewReader(l.order.FolderPath)),
			})
			l.app.setInfo("Path folder disalin ke clipboard")
		}
	}
	if l.btnTutupPreview.Clicked(gtx) {
		l.pratinjauCetak = ""
	}
	if l.btnWAACC.Clicked(gtx) {
		l.kirimWA(core.PesanACC)
	}
	if l.btnWASiap.Clicked(gtx) {
		l.kirimWA(core.PesanSiapDiambil)
	}
	if l.btnWABayar.Clicked(gtx) {
		l.kirimWA(core.PesanPengingatBayar)
	}
	if l.btnCetakNota.Clicked(gtx) {
		l.cetak(false)
	}
	if l.btnCetakSPK.Clicked(gtx) {
		l.cetak(true)
	}
	if l.btnKeACC.Clicked(gtx) {
		l.pindahStatus(core.StatusMenungguACC)
	}
	if l.btnRevisi.Clicked(gtx) {
		l.pindahStatus(core.StatusDesain)
	}
	if l.btnKeProduksi.Clicked(gtx) {
		l.pindahStatus(core.StatusProduksi)
	}
	if l.btnKeSiap.Clicked(gtx) {
		l.pindahStatus(core.StatusSiapDiambil)
	}
	if l.btnKeSelesai.Clicked(gtx) {
		l.pindahStatus(core.StatusSelesai)
	}
	if l.btnBatalOrder.Clicked(gtx) {
		l.pindahStatus(core.StatusBatal)
	}
	if l.btnBayarTunai.Clicked(gtx) {
		l.metodeBayar = core.MetodeTunai
	}
	if l.btnBayarQRIS.Clicked(gtx) {
		l.metodeBayar = core.MetodeQRIS
	}
	if l.btnBayarTrf.Clicked(gtx) {
		l.metodeBayar = core.MetodeTransfer
	}
	if l.btnSimpanBayar.Clicked(gtx) {
		l.tambahPembayaran()
	}
}

func (l *layarDetailOrder) Layout(gtx layout.Context) layout.Dimensions {
	l.tanganiKlik(gtx)
	t := l.app.tema

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakSM}.Layout(gtx, l.layoutHeader)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, l.layoutStepperStatus)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, l.layoutKolomKiri),
				layout.Rigid(layout.Spacer{Width: t.JarakLG}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return BatasLebar(gtx, t.LebarRingkas, l.layoutKolomKanan)
				}),
			)
		}),
	)
}

func (l *layarDetailOrder) layoutHeader(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	telat := core.ApakahTelat(l.order.Status, l.order.Deadline, time.Now())

	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnKembali, "<- Antrean", TombolSekunder)
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
		layout.Rigid(Label(t, l.order.Nomor, t.UkuranJudulBesar, t.WarnaTeks, true).Layout),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Badge(gtx, t, string(l.order.Status), t.GayaStatus(l.order.Status))
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !telat {
				return layout.Dimensions{}
			}
			return Badge(gtx, t, "TELAT", t.GayaTelat())
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnCetakSPK, "Cetak SPK", TombolSekunder)
		}),
		layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return Tombol(gtx, t, &l.btnCetakNota, "Cetak Nota", TombolPrimer)
		}),
	)
}

func (l *layarDetailOrder) layoutStepperStatus(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	tahap := []core.StatusOrder{
		core.StatusDesain,
		core.StatusMenungguACC,
		core.StatusProduksi,
		core.StatusSiapDiambil,
		core.StatusSelesai,
	}

	idxAktif := -1
	for i, s := range tahap {
		if s == l.order.Status {
			idxAktif = i
			break
		}
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		var anak []layout.FlexChild
		for i, s := range tahap {
			if i > 0 {
				anak = append(anak, layout.Rigid(Label(t, "  ->  ", t.UkuranKecil, t.WarnaGarisInput, true).Layout))
			}
			gaya := GayaBadge{Teks: t.WarnaTeksRedup, Latar: t.WarnaPanel, Garis: t.WarnaGaris}
			label := fmt.Sprintf("%d. %s", i+1, s)
			if i == idxAktif {
				gaya = t.GayaStatus(s)
			} else if idxAktif >= 0 && i < idxAktif {
				gaya = t.GayaLunas()
				label = fmt.Sprintf("✓ %s", s)
			}
			anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Badge(gtx, t, label, gaya)
			}))
		}
		if l.order.Status == core.StatusBatal {
			anak = append(anak,
				layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Badge(gtx, t, "DIBATALKAN: "+l.order.AlasanBatal, t.GayaStatus(core.StatusBatal))
				}),
			)
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, anak...)
	})
}

func (l *layarDetailOrder) layoutKolomKiri(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	bagian := []layout.Widget{
		l.layoutKartuInfoDanFolder,
		l.layoutKartuAksiStatus,
		l.layoutKartuItems,
		l.layoutKartuRiwayat,
	}
	if l.pratinjauCetak != "" {
		bagian = append(bagian, l.layoutKartuPratinjauCetak)
	}
	return l.scrollKiri.Layout(gtx, len(bagian), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, bagian[i])
	})
}

func (l *layarDetailOrder) layoutKartuInfoDanFolder(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	deadlineStr := "-"
	if !l.order.Deadline.IsZero() {
		deadlineStr = l.order.Deadline.In(time.Local).Format("02/01/2006 15:04")
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(Label(t, "INFORMASI ORDER & FOLDER DESAIN", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				infoPel := l.order.NamaPelanggan
				if l.pelanggan.KodeMember != "" {
					infoPel += fmt.Sprintf(" • ID Member %s (%s)", l.pelanggan.KodeMember, l.pelanggan.TipeMember)
				}
				if l.pelanggan.NomorWA != "" {
					infoPel += " (" + l.pelanggan.NomorWA + ")"
				}
				return barisNilai(gtx, t, "Pelanggan", infoPel)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return barisNilai(gtx, t, "Deadline", deadlineStr)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return barisNilai(gtx, t, "Folder Desain", l.order.FolderPath)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnBukaFolder, "Buka Folder", TombolSekunder)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSalinPath, "Salin Path", TombolSekunder)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnWAACC, "WA Minta ACC", TombolHijau)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnWASiap, "WA Siap Ambil", TombolHijau)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnWABayar, "WA Tagih Sisa", TombolSekunder)
					}),
				)
			}),
		)
	})
}

func (l *layarDetailOrder) layoutKartuAksiStatus(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	if l.order.Status == core.StatusSelesai || l.order.Status == core.StatusBatal {
		return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
			return Label(t, "Order sudah berstatus final ("+string(l.order.Status)+").", t.UkuranBody, t.WarnaTeksRedup, false).Layout(gtx)
		})
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, "PERPINDAHAN STATUS & ACC", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
		}

		if l.order.Status == core.StatusMenungguACC {
			anak = append(anak,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return InputBerlabel(gtx, t, "Nama Pelanggan yang Menyetujui (ACC)", &l.edNamaACC, "Nama pelanggan")
				}),
				layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			)
		}

		anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var tombol []layout.FlexChild
			switch l.order.Status {
			case core.StatusDesain:
				tombol = append(tombol,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnKeACC, "Kirim ke Menunggu ACC", TombolPrimer)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnKeProduksi, "Langsung Produksi", TombolSekunder)
					}),
				)
			case core.StatusMenungguACC:
				tombol = append(tombol,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnKeProduksi, "ACC & Mulai Produksi", TombolPrimer)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnRevisi, "Revisi ke Desain", TombolSekunder)
					}),
				)
			case core.StatusProduksi:
				tombol = append(tombol, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnKeSiap, "Tandai Siap Diambil", TombolHijau)
				}))
			case core.StatusSiapDiambil:
				tombol = append(tombol, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return Tombol(gtx, t, &l.btnKeSelesai, "Tandai Selesai (Wajib Lunas)", TombolHijau)
				}))
			}
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, tombol...)
		}))

		anak = append(anak,
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Alasan Pembatalan (wajib jika dibatalkan)", &l.edAlasanBatal, "Alasan batal...")
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnBatalOrder, "Batalkan Order", TombolBahaya)
					}),
				)
			}),
		)

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarDetailOrder) layoutKartuItems(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, fmt.Sprintf("RINCIAN ITEM (%d)", len(l.order.Items)), t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
		}
		for i, it := range l.order.Items {
			subInfo := fmt.Sprintf("%d x %s", it.Qty, core.FormatRupiah(it.HargaSatuan))
			if it.PanjangCm > 0 && it.LebarCm > 0 {
				subInfo = fmt.Sprintf("%dx%d cm • %s", it.PanjangCm, it.LebarCm, subInfo)
			}
			if it.Deskripsi != "" {
				subInfo += " • " + it.Deskripsi
			}
			anak = append(anak,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return barisNilai(gtx, t, fmt.Sprintf("%d. %s (%s)", i+1, it.NamaProduk, subInfo), core.FormatRupiah(it.Subtotal))
				}),
				layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
			)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarDetailOrder) layoutKartuRiwayat(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, "RIWAYAT STATUS", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
		}
		for _, r := range l.riwayat {
			ket := string(r.Ke)
			if r.Dari != "" {
				ket = fmt.Sprintf("%s -> %s", r.Dari, r.Ke)
			}
			if r.NamaACC != "" {
				ket += " (ACC: " + r.NamaACC + ")"
			}
			if r.Catatan != "" {
				ket += " • " + r.Catatan
			}
			waktu := r.Waktu.In(time.Local).Format("02/01 15:04")
			anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return barisNilai(gtx, t, ket, waktu)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarDetailOrder) layoutKartuPratinjauCetak(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(Label(t, "PRATINJAU CETAK THERMAL", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnTutupPreview, "Tutup Pratinjau", TombolSekunder)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return KotakBerbingkai(gtx, t.WarnaPanel, t.WarnaGarisInput, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: t.JarakMD, Bottom: t.JarakMD, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx,
						Label(t, l.pratinjauCetak, t.UkuranKecil, t.WarnaTeks, false).Layout,
					)
				})
			}),
		)
	})
}

func (l *layarDetailOrder) layoutKolomKanan(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	terbayar := core.TotalTerbayar(l.pembayaran)
	sisa := core.HitungSisaBayar(l.order.Total, l.pembayaran)

	bagian := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(Label(t, "RINGKASAN PEMBAYARAN", t.UkuranSubjudul, t.WarnaTeks, true).Layout),
					layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, "Total Tagihan", core.FormatRupiah(l.order.Total))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, "Sudah Dibayar", core.FormatRupiah(terbayar))
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if sisa == 0 {
							return Badge(gtx, t, "LUNAS", t.GayaLunas())
						}
						return KotakBerbingkai(gtx, t.WarnaPeringatanBg, t.WarnaPeringatanGrs, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return barisNilai(gtx, t, "Sisa Bayar", core.FormatRupiah(sisa))
							})
						})
					}),
				)
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			nominalKetik := parseInt64Tenang(l.edBayarNominal.Text())
			var kembalianLive int64
			if l.metodeBayar == core.MetodeTunai && sisa > 0 && nominalKetik > sisa {
				kembalianLive, _ = core.HitungKembalian(nominalKetik, sisa)
			}
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(Label(t, "TERIMA DP / PELUNASAN", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Nominal Diterima (Rp)", &l.edBayarNominal, "Contoh: 50000")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if kembalianLive <= 0 {
							return layout.Dimensions{}
						}
						return layout.Inset{Top: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return KotakBerbingkai(gtx, t.WarnaSuksesLatar, t.WarnaSuksesGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: t.JarakXS, Bottom: t.JarakXS, Left: t.JarakSM, Right: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return barisNilai(gtx, t, "Kembalian Tunai", core.FormatRupiah(kembalianLive))
								})
							})
						})
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Catatan Pembayaran", &l.edBayarCatatan, "Contoh: Pelunasan")
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.btnBayarTunai, "Tunai", pilihVarian(l.metodeBayar == core.MetodeTunai))
							}),
							layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.btnBayarQRIS, "QRIS", pilihVarian(l.metodeBayar == core.MetodeQRIS))
							}),
							layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.btnBayarTrf, "Transfer", pilihVarian(l.metodeBayar == core.MetodeTransfer))
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSimpanBayar, "Catat Pembayaran", TombolPrimer)
					}),
				)
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
				anak := []layout.FlexChild{
					layout.Rigid(Label(t, "RIWAYAT PEMBAYARAN", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
				}
				if len(l.pembayaran) == 0 {
					anak = append(anak, layout.Rigid(Label(t, "Belum ada pembayaran.", t.UkuranKecil, t.WarnaTeksRedup, false).Layout))
				}
				for _, p := range l.pembayaran {
					ket := fmt.Sprintf("%s (%s)", p.Metode, p.Waktu.In(time.Local).Format("02/01 15:04"))
					if p.Kembalian > 0 {
						ket += fmt.Sprintf(" • Kembali %s", core.FormatRupiah(p.Kembalian))
					}
					if p.Dibatalkan {
						ket += " [BATAL]"
					}
					anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, ket, core.FormatRupiah(p.Jumlah))
					}))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
			})
		},
	}

	return l.scrollKanan.Layout(gtx, len(bagian), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, bagian[i])
	})
}
