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

type pilihanProduk struct {
	produk core.Produk
	tarif  []core.Tarif
	klik   widget.Clickable
}

type itemDraft struct {
	item     core.ItemOrder
	btnHapus widget.Clickable
}

type saranPelanggan struct {
	pel  core.Pelanggan
	klik widget.Clickable
}

type layarOrderBaru struct {
	app *App

	scrollKiri widget.List

	// Data pelanggan & sumber
	modeMember        bool
	btnModeUmum       widget.Clickable
	btnModeMember     widget.Clickable
	edCariMember      widget.Editor
	edNamaPelanggan   widget.Editor
	edNomorWA         widget.Editor
	pelangganTerpilih *core.Pelanggan
	btnLepasMember    widget.Clickable
	kataSaranLama     string
	daftarSaran       []saranPelanggan
	sumber            core.SumberOrder
	btnSumberWA       widget.Clickable
	btnSumberDatang   widget.Clickable
	btnSumberTelp     widget.Clickable

	// Pemilihan produk & kalkulator item
	listProduk   widget.List
	daftarProduk []pilihanProduk
	idxProduk    int
	edDeskripsi  widget.Editor
	edPanjangCm  widget.Editor
	edLebarCm    widget.Editor
	edQty        widget.Editor
	btnTambahIt  widget.Clickable
	items        []itemDraft

	// Deadline, mode ditunggu & catatan
	ditunggu        bool
	btnModeAntrean  widget.Clickable
	btnModeDitunggu widget.Clickable
	edDeadlineTgl   widget.Editor
	edDeadlineJam   widget.Editor
	btnDl3Jam       widget.Clickable
	btnDlBesok      widget.Clickable
	edCatatan       widget.Editor

	// Ringkasan kasir (kolom kanan)
	edDiskon       widget.Editor
	edAlasanDiskon widget.Editor
	edDP           widget.Editor
	btnUangPas     widget.Clickable
	btnUang50rb    widget.Clickable
	btnUang100rb   widget.Clickable
	metodeBayar    core.MetodeBayar
	btnMetodeTunai widget.Clickable
	btnMetodeQRIS  widget.Clickable
	btnMetodeTrf   widget.Clickable
	btnSimpan      widget.Clickable
	btnReset       widget.Clickable
}

func baruLayarOrderBaru(app *App) *layarOrderBaru {
	l := &layarOrderBaru{
		app:         app,
		sumber:      core.SumberWA,
		metodeBayar: core.MetodeTunai,
	}
	l.scrollKiri.Axis = layout.Vertical
	l.listProduk.Axis = layout.Horizontal
	for _, ed := range []*widget.Editor{
		&l.edCariMember, &l.edNamaPelanggan, &l.edNomorWA, &l.edDeskripsi,
		&l.edPanjangCm, &l.edLebarCm, &l.edQty,
		&l.edDeadlineTgl, &l.edDeadlineJam,
		&l.edDiskon, &l.edAlasanDiskon, &l.edDP,
	} {
		ed.SingleLine = true
	}
	l.setBawaanForm()
	return l
}

func (l *layarOrderBaru) setBawaanForm() {
	l.modeMember = false
	l.edCariMember.SetText("")
	l.edNamaPelanggan.SetText("")
	l.edNomorWA.SetText("")
	l.pelangganTerpilih = nil
	l.kataSaranLama = ""
	l.daftarSaran = nil
	l.edDeskripsi.SetText("")
	l.edPanjangCm.SetText("100")
	l.edLebarCm.SetText("100")
	l.edQty.SetText("1")
	l.edCatatan.SetText("")
	l.edDiskon.SetText("0")
	l.edAlasanDiskon.SetText("")
	l.edDP.SetText("0")
	l.items = nil
	l.ditunggu = false
	l.sumber = core.SumberWA
	l.metodeBayar = core.MetodeTunai
	l.setDeadline(time.Now().Add(3 * time.Hour))
}

func (l *layarOrderBaru) setDeadline(t time.Time) {
	lok := t.In(time.Local)
	l.edDeadlineTgl.SetText(lok.Format("02/01/2006"))
	l.edDeadlineJam.SetText(lok.Format("15:04"))
}

func (l *layarOrderBaru) muatProduk() {
	daftar, err := l.app.db.DaftarProduk(true)
	if err != nil {
		l.app.setError("Gagal memuat daftar produk: " + err.Error())
		return
	}
	l.daftarProduk = make([]pilihanProduk, 0, len(daftar))
	for _, p := range daftar {
		tarif, err := l.app.db.DaftarTarifProduk(p.ID)
		if err != nil {
			l.app.setError("Gagal memuat tarif " + p.Nama + ": " + err.Error())
			continue
		}
		l.daftarProduk = append(l.daftarProduk, pilihanProduk{produk: p, tarif: tarif})
	}
	if l.idxProduk >= len(l.daftarProduk) {
		l.idxProduk = 0
	}
}

func (l *layarOrderBaru) produkAktif() *pilihanProduk {
	if len(l.daftarProduk) == 0 || l.idxProduk < 0 || l.idxProduk >= len(l.daftarProduk) {
		return nil
	}
	return &l.daftarProduk[l.idxProduk]
}

func (l *layarOrderBaru) pilihPelanggan(pel core.Pelanggan) {
	salin := pel
	l.pelangganTerpilih = &salin
	l.modeMember = pel.TipeMember != core.MemberReguler || pel.KodeMember != "" || pel.DiskonPersen > 0
	l.edNamaPelanggan.SetText(pel.Nama)
	l.edNomorWA.SetText(pel.NomorWA)
	l.edCariMember.SetText("")
	l.kataSaranLama = ""
	l.daftarSaran = nil
	l.terapkanDiskonMemberOtomatis()
}

func (l *layarOrderBaru) muatSaranMember(kata string) {
	l.daftarSaran = nil
	kata = strings.TrimSpace(kata)
	if len(kata) < 2 {
		return
	}
	hasil, err := l.app.db.CariPelanggan(kata)
	if err != nil {
		return
	}
	for _, pel := range hasil {
		if pel.TipeMember == core.MemberReguler && pel.KodeMember == "" && pel.DiskonPersen == 0 {
			continue
		}
		// Jika kasir mengetik ID Member 8 digit yang persis cocok, langsung pilih otomatis.
		if pel.KodeMember != "" && pel.KodeMember == kata {
			l.pilihPelanggan(pel)
			return
		}
		l.daftarSaran = append(l.daftarSaran, saranPelanggan{pel: pel})
		if len(l.daftarSaran) >= 4 {
			break
		}
	}
}

func (l *layarOrderBaru) terapkanDiskonMemberOtomatis() {
	if l.pelangganTerpilih == nil || l.pelangganTerpilih.DiskonPersen <= 0 {
		return
	}
	var subtotal int64
	for _, d := range l.items {
		subtotal += d.item.Subtotal
	}
	diskon, err := core.HitungDiskonPersen(subtotal, l.pelangganTerpilih.DiskonPersen)
	if err != nil {
		return
	}
	l.edDiskon.SetText(strconv.FormatInt(diskon, 10))
	l.edAlasanDiskon.SetText(fmt.Sprintf("Member %s (%d%%)", l.pelangganTerpilih.TipeMember, l.pelangganTerpilih.DiskonPersen))
}

func (l *layarOrderBaru) tambahItemDariForm() {
	p := l.produkAktif()
	if p == nil {
		l.app.setError("Pilih produk terlebih dahulu")
		return
	}

	qty, err := strconv.Atoi(strings.TrimSpace(l.edQty.Text()))
	if err != nil || qty <= 0 {
		l.app.setError("Jumlah (qty) harus angka lebih dari 0")
		return
	}

	var hargaSatuan, subtotal int64
	var panjangCm, lebarCm int

	switch p.produk.ModelHarga {
	case core.ModelSatuanBertingkat:
		hargaSatuan, subtotal, err = core.HitungHargaBertingkat(qty, p.tarif)
	case core.ModelPerLuas:
		panjangCm, err = strconv.Atoi(strings.TrimSpace(l.edPanjangCm.Text()))
		if err != nil || panjangCm <= 0 {
			l.app.setError("Panjang (cm) harus angka lebih dari 0")
			return
		}
		lebarCm, err = strconv.Atoi(strings.TrimSpace(l.edLebarCm.Text()))
		if err != nil || lebarCm <= 0 {
			l.app.setError("Lebar (cm) harus angka lebih dari 0")
			return
		}
		if len(p.tarif) == 0 {
			l.app.setError("Tarif per m² belum diatur untuk produk ini")
			return
		}
		hargaSatuan, err = core.HitungHargaPerMeter(panjangCm, lebarCm, p.tarif[0].HargaPerM2, p.tarif[0].MinimalCharge)
		if err == nil {
			subtotal, err = core.HitungSubtotalItem(hargaSatuan, qty, 0, "")
		}
	default:
		if len(p.tarif) == 0 {
			l.app.setError("Tarif satuan belum diatur untuk produk ini")
			return
		}
		hargaSatuan = p.tarif[0].HargaSatuan
		subtotal, err = core.HitungHargaPaketAtauJasa(qty, hargaSatuan)
	}

	if err != nil {
		l.app.setError("Gagal menghitung harga: " + err.Error())
		return
	}

	l.items = append(l.items, itemDraft{
		item: core.ItemOrder{
			ProdukID:    p.produk.ID,
			NamaProduk:  p.produk.Nama,
			Deskripsi:   strings.TrimSpace(l.edDeskripsi.Text()),
			PanjangCm:   panjangCm,
			LebarCm:     lebarCm,
			Qty:         qty,
			HargaSatuan: hargaSatuan,
			Subtotal:    subtotal,
		},
	})
	l.edDeskripsi.SetText("")
	l.edQty.SetText("1")
	l.terapkanDiskonMemberOtomatis()
	l.app.setInfo(fmt.Sprintf("Item %s (%s) ditambahkan", p.produk.Nama, core.FormatRupiah(subtotal)))
}

func (l *layarOrderBaru) simpanOrder() {
	nama := strings.TrimSpace(l.edNamaPelanggan.Text())
	if len(l.items) == 0 {
		l.app.setError("Tambahkan minimal 1 item pesanan")
		return
	}

	diskon := parseInt64Tenang(l.edDiskon.Text())
	alasanDiskon := strings.TrimSpace(l.edAlasanDiskon.Text())
	uangBayar := parseInt64Tenang(l.edDP.Text())

	daftarItem := make([]core.ItemOrder, len(l.items))
	for i, d := range l.items {
		daftarItem[i] = d.item
	}
	total, err := core.HitungTotalOrder(daftarItem, diskon, alasanDiskon)
	if err != nil {
		l.app.setError("Validasi total/diskon gagal: " + err.Error())
		return
	}

	var deadline time.Time
	if !l.ditunggu {
		deadline, err = parseDeadlineLokal(l.edDeadlineTgl.Text(), l.edDeadlineJam.Text())
		if err != nil {
			l.app.setError("Format deadline tidak valid (gunakan dd/mm/yyyy dan HH:MM)")
			return
		}
	}

	// Validasi pelanggan sesuai mode Umum vs Member.
	var pelangganID int64
	namaTampil := nama
	if l.modeMember {
		if l.pelangganTerpilih == nil {
			l.app.setError("Pilih pelanggan Member terlebih dahulu lewat ID Member / Nama (atau pindah ke Pelanggan Umum)")
			return
		}
		pelangganID = l.pelangganTerpilih.ID
		namaTampil = l.pelangganTerpilih.Nama
	} else if namaTampil == "" {
		namaTampil = "Pelanggan Umum"
	} else {
		pel := &core.Pelanggan{
			Nama:       namaTampil,
			NomorWA:    strings.TrimSpace(l.edNomorWA.Text()),
			TipeMember: core.MemberReguler,
		}
		if err := l.app.db.SimpanPelanggan(pel); err != nil {
			l.app.setError("Gagal menyimpan pelanggan: " + err.Error())
			return
		}
		pelangganID = pel.ID
	}

	// Hitung nominal masuk tagihan dan kembalian untuk pembayaran tunai.
	jumlahDicatat := uangBayar
	var kembalian int64
	if uangBayar > total && total > 0 {
		if l.metodeBayar == core.MetodeTunai {
			k, errK := core.HitungKembalian(uangBayar, total)
			if errK == nil {
				kembalian = k
			}
			jumlahDicatat = total
		} else {
			jumlahDicatat = total
		}
	}

	statusAwal := core.StatusDesain
	hargaTerkunci := false
	if l.ditunggu {
		if jumlahDicatat >= total {
			statusAwal = core.StatusSelesai
			hargaTerkunci = true
		} else {
			statusAwal = core.StatusProduksi
			hargaTerkunci = true
		}
	}

	sekarang := time.Now().UTC()
	ord := &core.Order{
		PelangganID:   pelangganID,
		NamaPelanggan: namaTampil,
		Sumber:        l.sumber,
		Status:        statusAwal,
		Deadline:      deadline,
		Items:         daftarItem,
		Diskon:        diskon,
		AlasanDiskon:  alasanDiskon,
		Total:         total,
		HargaTerkunci: hargaTerkunci,
		Catatan:       strings.TrimSpace(l.edCatatan.Text()),
		DibuatPada:    sekarang,
	}

	if err := l.app.db.BuatOrder(ord, "Kasir"); err != nil {
		l.app.setError("Gagal menyimpan order: " + err.Error())
		return
	}

	// Susun dan buat folder desain otomatis (non-fatal jika folder sharing tidak tersedia).
	ord.FolderPath = core.BuatPathFolderOrder(l.app.folderIndukDesain(), sekarang, ord.Nomor, ord.NamaPelanggan)
	if core.BolehEditLangsung(ord.Status) {
		_ = l.app.db.PerbaruiOrder(ord)
	}
	pesanFolder := ""
	if !l.ditunggu {
		if errFolder := buatFolderDesain(ord.FolderPath); errFolder != nil {
			pesanFolder = " (catatan: folder desain belum dapat dibuat otomatis)"
		}
	}

	// Catat pembayaran awal bila > 0.
	if jumlahDicatat > 0 {
		catBayar := "Pembayaran awal"
		if jumlahDicatat >= total {
			catBayar = "Pelunasan langsung"
		}
		bayar := &core.Pembayaran{
			OrderID:      ord.ID,
			Jumlah:       jumlahDicatat,
			UangDiterima: uangBayar,
			Kembalian:    kembalian,
			Metode:       l.metodeBayar,
			Waktu:        sekarang,
			Catatan:      catBayar,
		}
		if err := l.app.db.TambahPembayaran(bayar); err != nil {
			l.app.setError("Order tersimpan, tetapi gagal mencatat pembayaran: " + err.Error())
			return
		}
	}

	l.setBawaanForm()
	l.app.bukaDetailOrder(ord.ID)
	if kembalian > 0 {
		l.app.setInfo(fmt.Sprintf("Order %s tersimpan. Kembalian tunai: %s%s", ord.Nomor, core.FormatRupiah(kembalian), pesanFolder))
	} else {
		l.app.setInfo(fmt.Sprintf("Order %s berhasil disimpan%s", ord.Nomor, pesanFolder))
	}
}

func (l *layarOrderBaru) tanganiKlik(gtx layout.Context) {
	if l.btnModeUmum.Clicked(gtx) {
		l.modeMember = false
		l.pelangganTerpilih = nil
		l.daftarSaran = nil
		l.edDiskon.SetText("0")
		l.edAlasanDiskon.SetText("")
	}
	if l.btnModeMember.Clicked(gtx) {
		l.modeMember = true
		l.daftarSaran = nil
		l.kataSaranLama = strings.TrimSpace(l.edCariMember.Text())
	}
	if l.btnSumberWA.Clicked(gtx) {
		l.sumber = core.SumberWA
	}
	if l.btnSumberDatang.Clicked(gtx) {
		l.sumber = core.SumberDatangLangsung
	}
	if l.btnSumberTelp.Clicked(gtx) {
		l.sumber = core.SumberTelepon
	}
	if l.modeMember {
		kata := strings.TrimSpace(l.edCariMember.Text())
		if kata != l.kataSaranLama {
			l.kataSaranLama = kata
			l.muatSaranMember(kata)
		}
	}
	for i := range l.daftarSaran {
		if l.daftarSaran[i].klik.Clicked(gtx) {
			l.pilihPelanggan(l.daftarSaran[i].pel)
			break
		}
	}
	if l.btnLepasMember.Clicked(gtx) {
		l.pelangganTerpilih = nil
		l.edDiskon.SetText("0")
		l.edAlasanDiskon.SetText("")
		l.edCariMember.SetText("")
		l.kataSaranLama = ""
		l.daftarSaran = nil
	}
	for i := range l.daftarProduk {
		if l.daftarProduk[i].klik.Clicked(gtx) {
			l.idxProduk = i
		}
	}
	if l.btnTambahIt.Clicked(gtx) {
		l.tambahItemDariForm()
	}
	for i := len(l.items) - 1; i >= 0; i-- {
		if l.items[i].btnHapus.Clicked(gtx) {
			l.items = append(l.items[:i], l.items[i+1:]...)
			l.terapkanDiskonMemberOtomatis()
		}
	}
	if l.btnModeAntrean.Clicked(gtx) {
		l.ditunggu = false
	}
	if l.btnModeDitunggu.Clicked(gtx) {
		l.ditunggu = true
	}
	if l.btnDl3Jam.Clicked(gtx) {
		l.setDeadline(time.Now().Add(3 * time.Hour))
	}
	if l.btnDlBesok.Clicked(gtx) {
		besok := time.Now().Add(24 * time.Hour)
		l.setDeadline(time.Date(besok.Year(), besok.Month(), besok.Day(), 10, 0, 0, 0, time.Local))
	}
	if l.btnUangPas.Clicked(gtx) {
		var sub int64
		for _, d := range l.items {
			sub += d.item.Subtotal
		}
		tot := sub - parseInt64Tenang(l.edDiskon.Text())
		if tot < 0 {
			tot = 0
		}
		l.edDP.SetText(strconv.FormatInt(tot, 10))
	}
	if l.btnUang50rb.Clicked(gtx) {
		l.edDP.SetText("50000")
	}
	if l.btnUang100rb.Clicked(gtx) {
		l.edDP.SetText("100000")
	}
	if l.btnMetodeTunai.Clicked(gtx) {
		l.metodeBayar = core.MetodeTunai
	}
	if l.btnMetodeQRIS.Clicked(gtx) {
		l.metodeBayar = core.MetodeQRIS
	}
	if l.btnMetodeTrf.Clicked(gtx) {
		l.metodeBayar = core.MetodeTransfer
	}
	if l.btnSimpan.Clicked(gtx) {
		l.simpanOrder()
	}
	if l.btnReset.Clicked(gtx) {
		l.setBawaanForm()
		l.app.setInfo("Formulir order dikosongkan")
	}
}

func (l *layarOrderBaru) Layout(gtx layout.Context) layout.Dimensions {
	l.tanganiKlik(gtx)
	t := l.app.tema

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: t.JarakMD}.Layout(gtx,
				Label(t, "Order Baru / Buat SPK Cetak", t.UkuranJudulBesar, t.WarnaTeks, true).Layout,
			)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, l.layoutKolomKiri),
				layout.Rigid(layout.Spacer{Width: t.JarakLG}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return BatasLebar(gtx, t.LebarRingkas, l.layoutRingkasanKasir)
				}),
			)
		}),
	)
}

func (l *layarOrderBaru) layoutKolomKiri(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	bagian := []layout.Widget{
		l.layoutKartuPelanggan,
		l.layoutKartuKalkulatorItem,
		l.layoutKartuDaftarItem,
		l.layoutKartuDeadlineCatatan,
	}
	return l.scrollKiri.Layout(gtx, len(bagian), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Bottom: t.JarakMD}.Layout(gtx, bagian[i])
	})
}

func (l *layarOrderBaru) layoutKartuPelanggan(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(Label(t, "DATA PELANGGAN & SUMBER PESANAN", t.UkuranKecil, t.WarnaPrimer, true).Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnModeUmum, "Pelanggan Umum", pilihVarian(!l.modeMember))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnModeMember, "Pelanggan Member", pilihVarian(l.modeMember))
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
		}

		if l.modeMember {
			if l.pelangganTerpilih != nil {
				pel := l.pelangganTerpilih
				info := fmt.Sprintf("Member Terpilih: %s • %s (%d%%)", pel.Nama, pel.TipeMember, pel.DiskonPersen)
				if pel.Instansi != "" {
					info = fmt.Sprintf("Member Terpilih: %s (%s) • %s (%d%%)", pel.Nama, pel.Instansi, pel.TipeMember, pel.DiskonPersen)
				}
				anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return KotakBerbingkai(gtx, t.WarnaSuksesLatar, t.WarnaSuksesGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, Label(t, info, t.UkuranBody, t.WarnaHijau, true).Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return Tombol(gtx, t, &l.btnLepasMember, "Ganti Member", TombolSekunder)
								}),
							)
						})
					})
				}))
			} else {
				anak = append(anak,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Cari Member (ketik ID Member 8 digit / Nama / WA)", &l.edCariMember, "Ketik minimal 2 karakter atau 8 digit ID Member...")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						kata := strings.TrimSpace(l.edCariMember.Text())
						if len(kata) < 2 {
							return layout.Dimensions{}
						}
						if len(l.daftarSaran) == 0 {
							return layout.Inset{Top: t.JarakXS}.Layout(gtx,
								Label(t, "Member tidak ditemukan.", t.UkuranKecil, t.WarnaTeksRedup, false).Layout,
							)
						}
						var baris []layout.FlexChild
						for i := range l.daftarSaran {
							idx := i
							pel := l.daftarSaran[idx].pel
							teks := fmt.Sprintf("%s • %s (%d%%)", pel.Nama, pel.TipeMember, pel.DiskonPersen)
							if pel.Instansi != "" {
								teks = fmt.Sprintf("%s (%s) • %s (%d%%)", pel.Nama, pel.Instansi, pel.TipeMember, pel.DiskonPersen)
							}
							baris = append(baris, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return Tombol(gtx, t, &l.daftarSaran[idx].klik, teks, TombolSekunder)
								})
							}))
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, baris...)
					}),
				)
			}
		} else {
			anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Nama Pelanggan (opsional)", &l.edNamaPelanggan, "Kosongkan untuk Pelanggan Umum")
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Nomor WhatsApp (opsional)", &l.edNomorWA, "Contoh: 0812-3456-7890")
					}),
				)
			}))
		}

		anak = append(anak,
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(Label(t, "Sumber:", t.UkuranKecil, t.WarnaTeksSekunder, true).Layout),
					layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSumberWA, "WhatsApp", pilihVarian(l.sumber == core.SumberWA))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSumberDatang, "Datang Langsung", pilihVarian(l.sumber == core.SumberDatangLangsung))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnSumberTelp, "Telepon", pilihVarian(l.sumber == core.SumberTelepon))
					}),
				)
			}),
		)

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarOrderBaru) layoutKartuKalkulatorItem(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	pAktif := l.produkAktif()

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(Label(t, "TAMBAH ITEM & KALKULATOR HARGA", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return l.listProduk.Layout(gtx, len(l.daftarProduk), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Inset{Right: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.daftarProduk[i].klik, l.daftarProduk[i].produk.Nama, pilihVarian(l.idxProduk == i))
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var baris []layout.FlexChild
				if pAktif != nil && pAktif.produk.ModelHarga == core.ModelPerLuas {
					baris = append(baris,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return BatasLebar(gtx, 100, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Panjang (cm)", &l.edPanjangCm, "200")
							})
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return BatasLebar(gtx, 100, func(gtx layout.Context) layout.Dimensions {
								return InputBerlabel(gtx, t, "Lebar (cm)", &l.edLebarCm, "100")
							})
						}),
						layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					)
				}
				baris = append(baris,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return BatasLebar(gtx, 80, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Qty", &l.edQty, "1")
						})
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return InputBerlabel(gtx, t, "Spesifikasi / Finishing", &l.edDeskripsi, "Contoh: Mata ayam 4 sudut / Laminasi doff")
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 18}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return Tombol(gtx, t, &l.btnTambahIt, "+ Tambah", TombolPrimer)
						})
					}),
				)
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.End}.Layout(gtx, baris...)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				teksPratinjau := l.pratinjauHargaItem()
				if teksPratinjau == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: t.JarakSM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return KotakBerbingkai(gtx, t.WarnaInfoLatar, t.WarnaInfoGaris, t.RadiusBadge, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: t.JarakXS, Bottom: t.JarakXS, Left: t.JarakSM, Right: t.JarakSM}.Layout(gtx,
							Label(t, teksPratinjau, t.UkuranKecil, t.WarnaPrimer, true).Layout,
						)
					})
				})
			}),
		)
	})
}

func (l *layarOrderBaru) pratinjauHargaItem() string {
	p := l.produkAktif()
	if p == nil {
		return ""
	}
	qty, err := strconv.Atoi(strings.TrimSpace(l.edQty.Text()))
	if err != nil || qty <= 0 {
		return "Masukkan Qty > 0 untuk melihat perkiraan harga"
	}

	switch p.produk.ModelHarga {
	case core.ModelSatuanBertingkat:
		satuan, sub, err := core.HitungHargaBertingkat(qty, p.tarif)
		if err != nil {
			return "Tarif belum cocok: " + err.Error()
		}
		return fmt.Sprintf("Perkiraan otomatis: %d %s × %s = %s", qty, p.produk.Satuan, core.FormatRupiah(satuan), core.FormatRupiah(sub))
	case core.ModelPerLuas:
		pCm, errP := strconv.Atoi(strings.TrimSpace(l.edPanjangCm.Text()))
		lCm, errL := strconv.Atoi(strings.TrimSpace(l.edLebarCm.Text()))
		if errP != nil || errL != nil || pCm <= 0 || lCm <= 0 || len(p.tarif) == 0 {
			return "Isi Panjang & Lebar (cm) untuk hitung otomatis per m²"
		}
		satuan, err := core.HitungHargaPerMeter(pCm, lCm, p.tarif[0].HargaPerM2, p.tarif[0].MinimalCharge)
		if err != nil {
			return err.Error()
		}
		sub, err := core.HitungSubtotalItem(satuan, qty, 0, "")
		if err != nil {
			return err.Error()
		}
		return fmt.Sprintf("Perkiraan otomatis: %d×%d cm (%s/lbr) × %d = %s", pCm, lCm, core.FormatRupiah(satuan), qty, core.FormatRupiah(sub))
	default:
		if len(p.tarif) == 0 {
			return ""
		}
		sub, err := core.HitungHargaPaketAtauJasa(qty, p.tarif[0].HargaSatuan)
		if err != nil {
			return err.Error()
		}
		return fmt.Sprintf("Perkiraan otomatis: %d %s × %s = %s", qty, p.produk.Satuan, core.FormatRupiah(p.tarif[0].HargaSatuan), core.FormatRupiah(sub))
	}
}

func (l *layarOrderBaru) layoutKartuDaftarItem(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, fmt.Sprintf("RINCIAN ITEM PESANAN (%d)", len(l.items)), t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
		}
		if len(l.items) == 0 {
			anak = append(anak, layout.Rigid(Label(t, "Belum ada item. Pilih produk di atas lalu klik + Tambah.", t.UkuranBody, t.WarnaTeksRedup, false).Layout))
		}
		for i := range l.items {
			idx := i
			it := l.items[idx].item
			rincian := fmt.Sprintf("%d x %s", it.Qty, core.FormatRupiah(it.HargaSatuan))
			if it.PanjangCm > 0 && it.LebarCm > 0 {
				rincian = fmt.Sprintf("%dx%d cm • %s", it.PanjangCm, it.LebarCm, rincian)
			}
			if it.Deskripsi != "" {
				rincian += " • " + it.Deskripsi
			}
			anak = append(anak,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: t.JarakXS, Bottom: t.JarakXS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(Label(t, fmt.Sprintf("%d. %s", idx+1, it.NamaProduk), t.UkuranBody, t.WarnaTeks, true).Layout),
									layout.Rigid(Label(t, rincian, t.UkuranKecil, t.WarnaTeksRedup, false).Layout),
								)
							}),
							layout.Rigid(Label(t, core.FormatRupiah(it.Subtotal), t.UkuranBody, t.WarnaTeks, true).Layout),
							layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return Tombol(gtx, t, &l.items[idx].btnHapus, "Hapus", TombolSekunder)
							}),
						)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
			)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarOrderBaru) layoutKartuDeadlineCatatan(gtx layout.Context) layout.Dimensions {
	t := l.app.tema
	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		anak := []layout.FlexChild{
			layout.Rigid(Label(t, "MODE PENGERJAAN, DEADLINE & CATATAN", t.UkuranKecil, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnModeAntrean, "Antrean / Pakai Deadline", pilihVarian(!l.ditunggu))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnModeDitunggu, "Ditunggu / Langsung Selesai", pilihVarian(l.ditunggu))
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
		}

		if l.ditunggu {
			anak = append(anak, layout.Rigid(Label(t, "Order ditunggu pelanggan: tanpa deadline ambil. Jika dibayar lunas, langsung berstatus Selesai.", t.UkuranKecil, t.WarnaHijau, true).Layout))
		} else {
			anak = append(anak, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return BatasLebar(gtx, 130, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Tanggal (dd/mm/yyyy)", &l.edDeadlineTgl, "03/12/2026")
						})
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return BatasLebar(gtx, 90, func(gtx layout.Context) layout.Dimensions {
							return InputBerlabel(gtx, t, "Jam (HH:MM)", &l.edDeadlineJam, "16:30")
						})
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakMD}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnDl3Jam, "+3 Jam", TombolSekunder)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakSM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnDlBesok, "Besok 10:00", TombolSekunder)
					}),
				)
			}))
		}

		anak = append(anak,
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Catatan Khusus Operator / Finishing", &l.edCatatan, "Catatan cetak atau pengambilan...")
			}),
		)

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, anak...)
	})
}

func (l *layarOrderBaru) layoutRingkasanKasir(gtx layout.Context) layout.Dimensions {
	t := l.app.tema

	var subtotal int64
	for _, d := range l.items {
		subtotal += d.item.Subtotal
	}
	diskon := parseInt64Tenang(l.edDiskon.Text())
	total := subtotal - diskon
	if total < 0 {
		total = 0
	}
	uangBayar := parseInt64Tenang(l.edDP.Text())
	sisa := total - uangBayar
	if sisa < 0 {
		sisa = 0
	}
	var kembalian int64
	if l.metodeBayar == core.MetodeTunai && uangBayar > total && total > 0 {
		kembalian, _ = core.HitungKembalian(uangBayar, total)
	}

	return Kartu(gtx, t, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(Label(t, "RINGKASAN KASIR", t.UkuranSubjudul, t.WarnaTeks, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return barisNilai(gtx, t, fmt.Sprintf("Subtotal (%d item)", len(l.items)), core.FormatRupiah(subtotal))
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Diskon Order (Rp)", &l.edDiskon, "0")
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Alasan Diskon (wajib bila diskon > 0)", &l.edAlasanDiskon, "Contoh: Langganan / Promo")
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return GarisHorizontal(gtx, t) }),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(Label(t, "TOTAL TAGIHAN", t.UkuranKecil, t.WarnaTeksRedup, true).Layout),
			layout.Rigid(Label(t, core.FormatRupiah(total), t.UkuranJudulBesar, t.WarnaPrimer, true).Layout),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return InputBerlabel(gtx, t, "Uang Bayar / DP (Rp)", &l.edDP, "0")
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakXS}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnUangPas, "Uang Pas", TombolSekunder)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnUang50rb, "50rb", TombolSekunder)
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnUang100rb, "100rb", TombolSekunder)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnMetodeTunai, "Tunai", pilihVarian(l.metodeBayar == core.MetodeTunai))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnMetodeQRIS, "QRIS", pilihVarian(l.metodeBayar == core.MetodeQRIS))
					}),
					layout.Rigid(layout.Spacer{Width: t.JarakXS}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return Tombol(gtx, t, &l.btnMetodeTrf, "Transfer", pilihVarian(l.metodeBayar == core.MetodeTransfer))
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakMD}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if kembalian > 0 {
					return KotakBerbingkai(gtx, t.WarnaSuksesLatar, t.WarnaSuksesGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return barisNilai(gtx, t, "Kembalian Tunai", core.FormatRupiah(kembalian))
						})
					})
				}
				if sisa == 0 && total > 0 {
					return KotakBerbingkai(gtx, t.WarnaSuksesLatar, t.WarnaSuksesGaris, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return barisNilai(gtx, t, "Status Pembayaran", "LUNAS")
						})
					})
				}
				return KotakBerbingkai(gtx, t.WarnaPeringatanBg, t.WarnaPeringatanGrs, t.RadiusKartu, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: t.JarakSM, Bottom: t.JarakSM, Left: t.JarakMD, Right: t.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return barisNilai(gtx, t, "Sisa Tagihan", core.FormatRupiah(sisa))
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakLG}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnSimpan, "Simpan Order", TombolPrimer)
			}),
			layout.Rigid(layout.Spacer{Height: t.JarakSM}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return Tombol(gtx, t, &l.btnReset, "Kosongkan Form", TombolSekunder)
			}),
		)
	})
}

func barisNilai(gtx layout.Context, t *Tema, kiri, kanan string) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(Label(t, kiri, t.UkuranBody, t.WarnaTeksSekunder, false).Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
		layout.Rigid(Label(t, kanan, t.UkuranBody, t.WarnaTeks, true).Layout),
	)
}

func pilihVarian(aktif bool) VarianTombol {
	if aktif {
		return TombolPrimer
	}
	return TombolSekunder
}

func parseInt64Tenang(s string) int64 {
	s = strings.NewReplacer(".", "", ",", "", " ", "", "Rp", "", "rp", "").Replace(strings.TrimSpace(s))
	if s == "" {
		return 0
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func parseDeadlineLokal(tgl, jam string) (time.Time, error) {
	gabung := strings.TrimSpace(tgl) + " " + strings.TrimSpace(jam)
	t, err := time.ParseInLocation("02/01/2006 15:04", gabung, time.Local)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}
