// Package core berisi logika bisnis murni untuk dcprinting: model data,
// kalkulator harga, aturan status order, pembayaran, dan utilitas format.
// Paket ini tidak boleh mengimpor storage, printing, maupun ui.
package core

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// SumberOrder menandakan asal masuknya pesanan.
type SumberOrder string

const (
	SumberWA             SumberOrder = "WA"
	SumberDatangLangsung SumberOrder = "Datang Langsung"
	SumberTelepon        SumberOrder = "Telepon"
)

// StatusOrder menandakan tahapan pengerjaan order.
type StatusOrder string

const (
	StatusDesain      StatusOrder = "Desain"
	StatusMenungguACC StatusOrder = "Menunggu ACC"
	StatusProduksi    StatusOrder = "Produksi"
	StatusSiapDiambil StatusOrder = "Siap Diambil"
	StatusSelesai     StatusOrder = "Selesai"
	StatusBatal       StatusOrder = "Batal"
)

// ModelHarga menentukan cara perhitungan harga suatu produk.
type ModelHarga string

const (
	ModelSatuanBertingkat ModelHarga = "Satuan Bertingkat"
	ModelPerLuas          ModelHarga = "Per Luas"
	ModelPaket            ModelHarga = "Paket"
	ModelJasa             ModelHarga = "Jasa"
)

// MetodeBayar menandakan cara pembayaran yang diterima kasir.
type MetodeBayar string

const (
	MetodeTunai    MetodeBayar = "Tunai"
	MetodeQRIS     MetodeBayar = "QRIS"
	MetodeTransfer MetodeBayar = "Transfer"
)

// TipeMember menandakan golongan keanggotaan pelanggan untuk penentuan diskon.
type TipeMember string

const (
	MemberReguler  TipeMember = "Reguler"
	MemberSilver   TipeMember = "Silver"
	MemberGold     TipeMember = "Gold"
	MemberInstansi TipeMember = "Instansi"
)

// Pelanggan menyimpan data dasar pelanggan percetakan beserta info keanggotaan.
type Pelanggan struct {
	ID           int64
	KodeMember   string
	Nama         string
	Instansi     string
	NomorWA      string
	TipeMember   TipeMember
	DiskonPersen int
	Catatan      string
}

// Produk merepresentasikan jenis produk atau jasa yang dijual.
type Produk struct {
	ID         int64
	Nama       string
	Kategori   string
	ModelHarga ModelHarga
	Satuan     string
	Aktif      bool
}

// Tarif menyimpan aturan harga untuk satu produk.
// Untuk ModelSatuanBertingkat, QtyMin dan QtyMax menentukan rentang (QtyMax == 0 berarti tanpa batas atas).
// Untuk ModelPerLuas, HargaPerM2 dan MinimalCharge digunakan.
// Untuk ModelPaket dan ModelJasa, HargaSatuan digunakan.
type Tarif struct {
	ID            int64
	ProdukID      int64
	QtyMin        int
	QtyMax        int
	HargaSatuan   int64
	HargaPerM2    int64
	MinimalCharge int64
	BerlakuMulai  time.Time
}

// Order merepresentasikan satu pesanan pelanggan dari masuk hingga selesai.
type Order struct {
	ID            int64
	Nomor         string
	PelangganID   int64
	NamaPelanggan string
	Sumber        SumberOrder
	Status        StatusOrder
	Deadline      time.Time
	FolderPath    string
	Items         []ItemOrder
	Diskon        int64
	AlasanDiskon  string
	Total         int64
	HargaTerkunci bool
	Catatan       string
	AlasanBatal   string
	DibuatPada    time.Time
	DiubahPada    time.Time
}

// ItemOrder merepresentasikan satu baris produk dalam sebuah order.
type ItemOrder struct {
	ID           int64
	OrderID      int64
	ProdukID     int64
	NamaProduk   string
	Deskripsi    string
	PanjangCm    int
	LebarCm      int
	Qty          int
	HargaSatuan  int64
	Diskon       int64
	AlasanDiskon string
	Subtotal     int64
}

// Pembayaran mencatat satu transaksi penerimaan uang (DP atau pelunasan) untuk order.
// Pembayaran tidak dihapus permanen; pembatalan ditandai dengan Dibatalkan = true.
// Untuk pembayaran Tunai yang melebihi tagihan, Jumlah mencatat nominal yang masuk
// ke tagihan, sedangkan UangDiterima dan Kembalian menyimpan rincian uang kasir.
type Pembayaran struct {
	ID           int64
	OrderID      int64
	Jumlah       int64
	UangDiterima int64
	Kembalian    int64
	Metode       MetodeBayar
	Waktu        time.Time
	Catatan      string
	Dibatalkan   bool
	AlasanBatal  string
}

// RiwayatStatus mencatat setiap perpindahan status order beserta waktu dan pelakunya.
type RiwayatStatus struct {
	ID       int64
	OrderID  int64
	Dari     StatusOrder
	Ke       StatusOrder
	Waktu    time.Time
	Pengguna string
	NamaACC  string
	Catatan  string
}

// FormatNomorOrder membentuk nomor order berurutan dengan pola ORD-0001.
// ASUMSI: Nomor order berurutan terus tanpa reset bulanan (lihat Pertanyaan Terbuka #7 di PRD.md).
func FormatNomorOrder(urut int) (string, error) {
	if urut <= 0 {
		return "", fmt.Errorf("nomor urut order harus lebih dari 0, dapat %d", urut)
	}
	return fmt.Sprintf("ORD-%04d", urut), nil
}

// BuatIDMemberAcak menghasilkan ID Member berupa 8 digit angka acak (10000000-99999999).
func BuatIDMemberAcak() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(90_000_000))
	if err != nil {
		return "", fmt.Errorf("buat ID member acak: %w", err)
	}
	return fmt.Sprintf("%08d", n.Int64()+10_000_000), nil
}
