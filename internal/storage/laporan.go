package storage

import (
	"fmt"
	"time"

	"dcprinting/internal/core"
)

// RingkasanPendapatanPeriode menghitung omzet (order tidak batal), uang masuk
// aktual per metode bayar, dan piutang pada rentang waktu [mulaiUTC, selesaiUTC).
func (db *DB) RingkasanPendapatanPeriode(mulaiUTC, selesaiUTC time.Time) (core.RingkasanPendapatan, error) {
	mulaiStr := formatWaktuUTC(mulaiUTC)
	selesaiStr := formatWaktuUTC(selesaiUTC)

	var r core.RingkasanPendapatan

	// 1. Omzet, jumlah order, dan piutang dari order yang dibuat pada periode ini (tidak termasuk Batal).
	err := db.sql.QueryRow(
		`SELECT
			COUNT(o.id),
			COALESCE(SUM(o.total), 0),
			COALESCE(SUM(
				MAX(0, o.total - COALESCE((
					SELECT SUM(p.jumlah)
					FROM pembayaran p
					WHERE p.order_id = o.id AND p.dibatalkan = 0
				), 0))
			), 0)
		 FROM orders o
		 WHERE o.status != ? AND o.dibuat_pada >= ? AND o.dibuat_pada < ?`,
		string(core.StatusBatal), mulaiStr, selesaiStr,
	).Scan(&r.JumlahOrder, &r.TotalOmzet, &r.TotalPiutang)
	if err != nil {
		return core.RingkasanPendapatan{}, fmt.Errorf("hitung omzet periode: %w", err)
	}

	// 2. Uang masuk aktual berdasarkan waktu penerimaan pembayaran aktif (termasuk pelunasan order lama).
	rows, err := db.sql.Query(
		`SELECT metode, COALESCE(SUM(jumlah), 0)
		 FROM pembayaran
		 WHERE dibatalkan = 0 AND waktu >= ? AND waktu < ?
		 GROUP BY metode`,
		mulaiStr, selesaiStr,
	)
	if err != nil {
		return core.RingkasanPendapatan{}, fmt.Errorf("hitung uang masuk periode: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var metode string
		var jumlah int64
		if err := rows.Scan(&metode, &jumlah); err != nil {
			return core.RingkasanPendapatan{}, fmt.Errorf("baca uang masuk per metode: %w", err)
		}
		switch core.MetodeBayar(metode) {
		case core.MetodeTunai:
			r.UangMasukTunai += jumlah
		case core.MetodeQRIS:
			r.UangMasukQRIS += jumlah
		case core.MetodeTransfer:
			r.UangMasukTransfer += jumlah
		}
		r.TotalUangMasuk += jumlah
	}
	if err := rows.Err(); err != nil {
		return core.RingkasanPendapatan{}, fmt.Errorf("iterasi uang masuk: %w", err)
	}

	return r, nil
}

// DaftarOrderPeriode mengembalikan seluruh order yang dibuat pada rentang [mulaiUTC, selesaiUTC).
func (db *DB) DaftarOrderPeriode(mulaiUTC, selesaiUTC time.Time) ([]core.Order, error) {
	rows, err := db.sql.Query(
		`SELECT id, nomor, pelanggan_id, nama_pelanggan, sumber, status, deadline, folder_path,
		        diskon, alasan_diskon, total, harga_terkunci, catatan, alasan_batal, dibuat_pada, diubah_pada
		 FROM orders
		 WHERE dibuat_pada >= ? AND dibuat_pada < ?
		 ORDER BY dibuat_pada DESC, id DESC`,
		formatWaktuUTC(mulaiUTC), formatWaktuUTC(selesaiUTC),
	)
	if err != nil {
		return nil, fmt.Errorf("ambil order periode: %w", err)
	}
	defer rows.Close()

	var hasil []core.Order
	for rows.Next() {
		ord, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("baca baris order periode: %w", err)
		}
		hasil = append(hasil, ord)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi order periode: %w", err)
	}
	return hasil, nil
}

// RekapMingguanPerHari menyusun rincian 7 hari (Senin-Minggu) beserta ringkasan total mingguan.
func (db *DB) RekapMingguanPerHari(tanggal time.Time, lok *time.Location) ([]core.BarisRekapPeriode, core.RingkasanPendapatan, error) {
	if lok == nil {
		lok = time.Local
	}
	mulaiMinggu, selesaiMinggu := core.RentangMinggu(tanggal, lok)
	totalMinggu, err := db.RingkasanPendapatanPeriode(mulaiMinggu, selesaiMinggu)
	if err != nil {
		return nil, core.RingkasanPendapatan{}, err
	}

	seninLokal := mulaiMinggu.In(lok)
	baris := make([]core.BarisRekapPeriode, 0, 7)
	for i := 0; i < 7; i++ {
		hari := seninLokal.AddDate(0, 0, i)
		m, s := core.RentangHari(hari, lok)
		ringkas, err := db.RingkasanPendapatanPeriode(m, s)
		if err != nil {
			return nil, core.RingkasanPendapatan{}, err
		}
		label := fmt.Sprintf("%s, %s", core.NamaHariSingkatID(hari.Weekday()), hari.Format("02/01"))
		baris = append(baris, core.BarisRekapPeriode{
			Label:          label,
			Mulai:          m,
			Selesai:        s,
			JumlahOrder:    ringkas.JumlahOrder,
			TotalOmzet:     ringkas.TotalOmzet,
			TotalUangMasuk: ringkas.TotalUangMasuk,
			TotalPiutang:   ringkas.TotalPiutang,
		})
	}
	return baris, totalMinggu, nil
}

// RekapTahunanPerBulan menyusun tabel 12 bulan (Januari-Desember) beserta total 1 tahun penuh.
func (db *DB) RekapTahunanPerBulan(tahun int, lok *time.Location) ([]core.BarisRekapPeriode, core.RingkasanPendapatan, error) {
	if lok == nil {
		lok = time.Local
	}
	mulaiTahun, selesaiTahun := core.RentangTahun(tahun, lok)
	totalTahun, err := db.RingkasanPendapatanPeriode(mulaiTahun, selesaiTahun)
	if err != nil {
		return nil, core.RingkasanPendapatan{}, err
	}

	baris := make([]core.BarisRekapPeriode, 0, 12)
	for b := time.January; b <= time.December; b++ {
		m, s := core.RentangBulan(tahun, b, lok)
		ringkas, err := db.RingkasanPendapatanPeriode(m, s)
		if err != nil {
			return nil, core.RingkasanPendapatan{}, err
		}
		baris = append(baris, core.BarisRekapPeriode{
			Label:          fmt.Sprintf("%s %d", core.NamaBulanID(b), tahun),
			Mulai:          m,
			Selesai:        s,
			JumlahOrder:    ringkas.JumlahOrder,
			TotalOmzet:     ringkas.TotalOmzet,
			TotalUangMasuk: ringkas.TotalUangMasuk,
			TotalPiutang:   ringkas.TotalPiutang,
		})
	}
	return baris, totalTahun, nil
}
