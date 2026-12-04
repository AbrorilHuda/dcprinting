package core

import "time"

// RingkasanPendapatan merangkum kinerja penjualan dan arus kas masuk pada satu periode.
type RingkasanPendapatan struct {
	JumlahOrder       int
	TotalOmzet        int64
	UangMasukTunai    int64
	UangMasukQRIS     int64
	UangMasukTransfer int64
	TotalUangMasuk    int64
	TotalPiutang      int64
}

// BarisRekapPeriode merepresentasikan satu baris rincian pada laporan mingguan,
// bulanan, atau rekap 1 tahun (12 bulan).
type BarisRekapPeriode struct {
	Label          string
	Mulai          time.Time
	Selesai        time.Time
	JumlahOrder    int
	TotalOmzet     int64
	TotalUangMasuk int64
	TotalPiutang   int64
}

// RingkasanPelanggan merangkum total transaksi dan sisa piutang satu pelanggan.
type RingkasanPelanggan struct {
	JumlahOrder  int
	TotalBelanja int64
	TotalPiutang int64
}

var namaBulanID = [12]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var namaHariSingkatID = [7]string{
	"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab",
}

// NamaBulanID mengembalikan nama bulan dalam bahasa Indonesia (1 = Januari .. 12 = Desember).
func NamaBulanID(bulan time.Month) string {
	if bulan < time.January || bulan > time.December {
		return ""
	}
	return namaBulanID[bulan-1]
}

// NamaHariSingkatID mengembalikan singkatan nama hari dalam bahasa Indonesia.
func NamaHariSingkatID(hari time.Weekday) string {
	return namaHariSingkatID[hari]
}

// RentangHari mengembalikan batas [mulai, selesai) dalam UTC untuk satu hari kalender lokal.
func RentangHari(tanggal time.Time, lok *time.Location) (mulaiUTC, selesaiUTC time.Time) {
	lok = pastikanLokasi(lok)
	t := tanggal.In(lok)
	awal := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, lok)
	return awal.UTC(), awal.AddDate(0, 0, 1).UTC()
}

// RentangMinggu mengembalikan batas [mulai, selesai) dalam UTC untuk minggu kalender
// Senin 00:00 sampai Senin berikutnya 00:00 waktu lokal.
func RentangMinggu(tanggal time.Time, lok *time.Location) (mulaiUTC, selesaiUTC time.Time) {
	lok = pastikanLokasi(lok)
	t := tanggal.In(lok)
	// Geser ke hari Senin pada minggu yang sama.
	selisihSenin := (int(t.Weekday()) + 6) % 7
	senin := time.Date(t.Year(), t.Month(), t.Day()-selisihSenin, 0, 0, 0, 0, lok)
	return senin.UTC(), senin.AddDate(0, 0, 7).UTC()
}

// RentangBulan mengembalikan batas [mulai, selesai) dalam UTC untuk satu bulan kalender lokal.
func RentangBulan(tahun int, bulan time.Month, lok *time.Location) (mulaiUTC, selesaiUTC time.Time) {
	lok = pastikanLokasi(lok)
	awal := time.Date(tahun, bulan, 1, 0, 0, 0, 0, lok)
	return awal.UTC(), awal.AddDate(0, 1, 0).UTC()
}

// RentangTahun mengembalikan batas [mulai, selesai) dalam UTC untuk satu tahun penuh waktu lokal.
func RentangTahun(tahun int, lok *time.Location) (mulaiUTC, selesaiUTC time.Time) {
	lok = pastikanLokasi(lok)
	awal := time.Date(tahun, time.January, 1, 0, 0, 0, 0, lok)
	return awal.UTC(), awal.AddDate(1, 0, 0).UTC()
}

func pastikanLokasi(lok *time.Location) *time.Location {
	if lok != nil {
		return lok
	}
	return time.Local
}
