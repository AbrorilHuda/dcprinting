package ui

import (
	"fmt"
	"strconv"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"dcprinting/internal/core"
	"dcprinting/internal/printing"
	"dcprinting/internal/storage"
)

// MenuAktif menentukan layar yang sedang ditampilkan di area konten utama.
type MenuAktif int

const (
	MenuAntrean MenuAktif = iota
	MenuOrderBaru
	MenuDetailOrder
	MenuPelanggan
	MenuProduk
	MenuLaporan
	MenuPengaturan
)

// App adalah koordinator utama seluruh layar Gio dan koneksi ke database lokal.
type App struct {
	tema *Tema
	db   *storage.DB

	menu MenuAktif

	// Tombol navigasi sidebar
	btnMenuAntrean    widget.Clickable
	btnMenuOrderBaru  widget.Clickable
	btnMenuPelanggan  widget.Clickable
	btnMenuProduk     widget.Clickable
	btnMenuLaporan    widget.Clickable
	btnMenuPengaturan widget.Clickable

	// Pesan status singkat di bagian atas layar
	pesanStatus   string
	pesanError    bool
	btnTutupPesan widget.Clickable

	// State tiap layar
	antrean    *layarAntrean
	orderBaru  *layarOrderBaru
	detail     *layarDetailOrder
	pelanggan  *layarPelanggan
	produk     *layarProduk
	laporan    *layarLaporan
	pengaturan *layarPengaturan
}

// BaruApp menyiapkan state UI dan memuat data awal dari database.
func BaruApp(db *storage.DB) *App {
	app := &App{
		tema: BaruTema(),
		db:   db,
		menu: MenuAntrean,
	}
	app.antrean = baruLayarAntrean(app)
	app.orderBaru = baruLayarOrderBaru(app)
	app.detail = baruLayarDetailOrder(app)
	app.pelanggan = baruLayarPelanggan(app)
	app.produk = baruLayarProduk(app)
	app.laporan = baruLayarLaporan(app)
	app.pengaturan = baruLayarPengaturan(app)

	app.antrean.muatUlang()
	app.orderBaru.muatProduk()
	app.pengaturan.muat()
	return app
}

// setInfo menampilkan pesan sukses/informasi di pita atas.
func (a *App) setInfo(pesan string) {
	a.pesanStatus = pesan
	a.pesanError = false
}

// setError menampilkan pesan kesalahan di pita atas.
func (a *App) setError(pesan string) {
	a.pesanStatus = pesan
	a.pesanError = true
}

// bukaMenu memindahkan layar aktif dan menyegarkan data layar tujuan.
func (a *App) bukaMenu(m MenuAktif) {
	a.menu = m
	a.pesanStatus = ""
	switch m {
	case MenuAntrean:
		a.antrean.muatUlang()
	case MenuOrderBaru:
		a.orderBaru.muatProduk()
	case MenuPelanggan:
		a.pelanggan.muatUlang()
	case MenuProduk:
		a.produk.muatUlang()
	case MenuLaporan:
		a.laporan.muatUlang()
	case MenuPengaturan:
		a.pengaturan.muat()
	}
}

// bukaOrderBaruUntukPelanggan membuka layar Order Baru dengan pelanggan member/reguler sudah terpilih.
func (a *App) bukaOrderBaruUntukPelanggan(pel core.Pelanggan) {
	a.bukaMenu(MenuOrderBaru)
	a.orderBaru.setBawaanForm()
	a.orderBaru.pilihPelanggan(pel)
}

// diskonBawaanMember membaca persentase diskon bawaan dari Pengaturan.
func (a *App) diskonBawaanMember(kunci string, bawaan int) int {
	val, err := a.db.AmbilPengaturan(kunci)
	if err != nil || strings.TrimSpace(val) == "" {
		return bawaan
	}
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil || n < 0 || n > 100 {
		return bawaan
	}
	return n
}

// bukaDetailOrder membuka layar Detail Order untuk ID tertentu.
func (a *App) bukaDetailOrder(orderID int64) {
	a.pesanStatus = ""
	a.menu = MenuDetailOrder
	a.detail.muat(orderID)
}

// infoTokoDariPengaturan membaca identitas toko dari tabel pengaturan untuk cetak nota/SPK.
func (a *App) infoTokoDariPengaturan() printing.InfoToko {
	nama, _ := a.db.AmbilPengaturan("nama_toko")
	alamat, _ := a.db.AmbilPengaturan("alamat_toko")
	telp, _ := a.db.AmbilPengaturan("telepon_toko")
	if strings.TrimSpace(nama) == "" {
		nama = "DCPRINTING"
	}
	return printing.InfoToko{Nama: nama, Alamat: alamat, Telepon: telp}
}

// folderIndukDesain membaca folder induk penyimpanan file desain dari pengaturan.
func (a *App) folderIndukDesain() string {
	path, _ := a.db.AmbilPengaturan("folder_induk")
	if strings.TrimSpace(path) == "" {
		return `D:\OrderDCPrinting`
	}
	return path
}

// Layout merender seluruh jendela aplikasi (sidebar kiri 220dp + kanvas kanan).
func (a *App) Layout(gtx layout.Context) layout.Dimensions {
	a.tanganiShortcutGlobal(gtx)
	a.tanganiKlikSidebar(gtx)

	return LatarPolos(gtx, a.tema.WarnaCanvas, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return BatasLebar(gtx, a.tema.LebarSidebar, a.layoutSidebar)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return GarisVertikal(gtx, a.tema)
			}),
			layout.Flexed(1, a.layoutKonten),
		)
	})
}

func (a *App) tanganiShortcutGlobal(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(key.Filter{Name: "N", Required: key.ModCtrl})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			a.bukaMenu(MenuOrderBaru)
		}
	}
	event.Op(gtx.Ops, a)
}

func (a *App) tanganiKlikSidebar(gtx layout.Context) {
	if a.btnMenuAntrean.Clicked(gtx) {
		a.bukaMenu(MenuAntrean)
	}
	if a.btnMenuOrderBaru.Clicked(gtx) {
		a.bukaMenu(MenuOrderBaru)
	}
	if a.btnMenuPelanggan.Clicked(gtx) {
		a.bukaMenu(MenuPelanggan)
	}
	if a.btnMenuProduk.Clicked(gtx) {
		a.bukaMenu(MenuProduk)
	}
	if a.btnMenuLaporan.Clicked(gtx) {
		a.bukaMenu(MenuLaporan)
	}
	if a.btnMenuPengaturan.Clicked(gtx) {
		a.bukaMenu(MenuPengaturan)
	}
}

func (a *App) layoutSidebar(gtx layout.Context) layout.Dimensions {
	return LatarPolos(gtx, a.tema.WarnaKartu, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top: a.tema.JarakLG, Bottom: a.tema.JarakLG,
			Left: a.tema.JarakMD, Right: a.tema.JarakMD,
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: a.tema.JarakSM, Bottom: a.tema.JarakLG}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(Label(a.tema, "DCPRINTING", a.tema.UkuranJudul, a.tema.WarnaPrimer, true).Layout),
							layout.Rigid(Label(a.tema, "Kasir & Order Percetakan", a.tema.UkuranKecil, a.tema.WarnaTeksRedup, false).Layout),
						)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Bottom: a.tema.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return GarisHorizontal(gtx, a.tema)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: a.tema.JarakSM, Bottom: a.tema.JarakSM}.Layout(gtx,
						Label(a.tema, "MENU OPERASIONAL", a.tema.UkuranLabel, a.tema.WarnaTeksRedup, true).Layout,
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					aktif := a.menu == MenuAntrean || a.menu == MenuDetailOrder
					return SidebarItem(gtx, a.tema, &a.btnMenuAntrean, "Antrean Order", aktif, a.antrean.jumlahAktif)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return SidebarItem(gtx, a.tema, &a.btnMenuOrderBaru, "Order Baru  [Ctrl+N]", a.menu == MenuOrderBaru, 0)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return SidebarItem(gtx, a.tema, &a.btnMenuPelanggan, "Pelanggan", a.menu == MenuPelanggan, 0)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return SidebarItem(gtx, a.tema, &a.btnMenuProduk, "Produk & Harga", a.menu == MenuProduk, 0)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return SidebarItem(gtx, a.tema, &a.btnMenuLaporan, "Laporan Pendapatan", a.menu == MenuLaporan, 0)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return SidebarItem(gtx, a.tema, &a.btnMenuPengaturan, "Pengaturan", a.menu == MenuPengaturan, 0)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: a.tema.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return GarisHorizontal(gtx, a.tema)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: a.tema.JarakSM, Left: a.tema.JarakSM}.Layout(gtx,
						Label(a.tema, "Lokal • SQLite WAL", a.tema.UkuranKecil, a.tema.WarnaTeksRedup, false).Layout,
					)
				}),
			)
		})
	})
}

func (a *App) layoutKonten(gtx layout.Context) layout.Dimensions {
	if a.btnTutupPesan.Clicked(gtx) {
		a.pesanStatus = ""
	}
	return layout.Inset{
		Top: a.tema.JarakLG, Bottom: a.tema.JarakLG,
		Left: a.tema.JarakLG, Right: a.tema.JarakLG,
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.pesanStatus == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Bottom: a.tema.JarakMD}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return Pemberitahuan(gtx, a.tema, a.pesanStatus, a.pesanError, &a.btnTutupPesan)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				switch a.menu {
				case MenuOrderBaru:
					return a.orderBaru.Layout(gtx)
				case MenuDetailOrder:
					return a.detail.Layout(gtx)
				case MenuPelanggan:
					return a.pelanggan.Layout(gtx)
				case MenuProduk:
					return a.produk.Layout(gtx)
				case MenuLaporan:
					return a.laporan.Layout(gtx)
				case MenuPengaturan:
					return a.pengaturan.Layout(gtx)
				default:
					return a.antrean.Layout(gtx)
				}
			}),
		)
	})
}

// SeedDataAwal mengisi produk dan tarif contoh apabila tabel produk masih kosong,
// sehingga aplikasi langsung dapat diuji untuk ketiga model harga di PRD.
func SeedDataAwal(db *storage.DB) error {
	daftar, err := db.DaftarProduk(false)
	if err != nil {
		return fmt.Errorf("cek produk awal: %w", err)
	}
	if len(daftar) > 0 {
		return nil
	}

	// 1. Produk satuan bertingkat: Print A4 Warna
	p1 := &core.Produk{
		Nama: "Print A4 Warna", Kategori: "Print",
		ModelHarga: core.ModelSatuanBertingkat, Satuan: "lembar", Aktif: true,
	}
	if err := db.SimpanProduk(p1); err != nil {
		return err
	}
	for _, t := range []core.Tarif{
		{ProdukID: p1.ID, QtyMin: 1, QtyMax: 10, HargaSatuan: 1500},
		{ProdukID: p1.ID, QtyMin: 11, QtyMax: 50, HargaSatuan: 1000},
		{ProdukID: p1.ID, QtyMin: 51, QtyMax: 0, HargaSatuan: 750},
	} {
		tr := t
		if err := db.SimpanTarif(&tr); err != nil {
			return err
		}
	}

	// 2. Produk per luas (m²): Banner Flexi 280gr
	p2 := &core.Produk{
		Nama: "Banner Flexi 280gr", Kategori: "Outdoor",
		ModelHarga: core.ModelPerLuas, Satuan: "m²", Aktif: true,
	}
	if err := db.SimpanProduk(p2); err != nil {
		return err
	}
	if err := db.SimpanTarif(&core.Tarif{
		ProdukID: p2.ID, QtyMin: 1, HargaPerM2: 25000, MinimalCharge: 15000,
	}); err != nil {
		return err
	}

	// 3. Produk paket: Kartu Nama (1 Box = 100 lbr)
	p3 := &core.Produk{
		Nama: "Kartu Nama Art Carton", Kategori: "Paket",
		ModelHarga: core.ModelPaket, Satuan: "box", Aktif: true,
	}
	if err := db.SimpanProduk(p3); err != nil {
		return err
	}
	if err := db.SimpanTarif(&core.Tarif{
		ProdukID: p3.ID, QtyMin: 1, HargaSatuan: 35000,
	}); err != nil {
		return err
	}

	// 4. Jasa: Desain / Setting File
	p4 := &core.Produk{
		Nama: "Jasa Desain / Setting", Kategori: "Jasa",
		ModelHarga: core.ModelJasa, Satuan: "paket", Aktif: true,
	}
	if err := db.SimpanProduk(p4); err != nil {
		return err
	}
	if err := db.SimpanTarif(&core.Tarif{
		ProdukID: p4.ID, QtyMin: 1, HargaSatuan: 25000,
	}); err != nil {
		return err
	}

	_ = unit.Dp(0)
	return nil
}
