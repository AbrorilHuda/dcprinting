package printing

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// BuatSPK menyusun dokumen ESC/POS untuk Lembar SPK Produksi (Work Order).
// Sesuai PRD 7.7 dan referensi cetak: SPK TIDAK BOLEH mencantumkan harga sama
// sekali, dan deadline dicetak besar serta tebal agar langsung terbaca operator.
func BuatSPK(data DataCetak) (*DokumenESCPOS, error) {
	if strings.TrimSpace(data.Order.Nomor) == "" {
		return nil, errors.New("buat SPK: nomor order kosong")
	}

	lok := lokasiWaktu(data.LokasiWaktu)
	doc := BaruDokumenESCPOS(data.LebarKertas)

	tulisHeaderSPK(doc, data)
	tulisDeadlineSPK(doc, data.Order.Deadline, lok)
	tulisMetaSPK(doc, data, lok)
	tulisPekerjaanSPK(doc, data)
	tulisCatatanDanFolderSPK(doc, data)
	tulisParafSPK(doc)

	doc.Potong()
	return doc, nil
}

func tulisHeaderSPK(doc *DokumenESCPOS, data DataCetak) {
	if data.Salinan {
		doc.TulisTengah("*** SALINAN SPK ***", true)
	}
	doc.TulisTengah("*** LEMBAR SPK MESIN ***", true)
	if nama := strings.TrimSpace(data.Toko.Nama); nama != "" {
		doc.TulisTengah(strings.ToUpper(nama), true)
	}
	doc.GarisTebal()
}

func tulisDeadlineSPK(doc *DokumenESCPOS, deadline time.Time, lok *time.Location) {
	doc.TulisTengah("TARGET DEADLINE SELESAI:", true)
	if deadline.IsZero() {
		doc.TulisBesarTengah("BELUM DIATUR")
	} else {
		dl := deadline.In(lok)
		doc.TulisBesarTengah(dl.Format("15:04"))
		doc.TulisTengah(dl.Format("02/01/2006"), true)
	}
	doc.GarisTebal()
}

func tulisMetaSPK(doc *DokumenESCPOS, data DataCetak, lok *time.Location) {
	doc.TulisKiriKanan("NO. SPK/ORDER:", "#"+data.Order.Nomor, true)
	if !data.Order.DibuatPada.IsZero() {
		doc.TulisKiriKanan("ORDER MASUK:", formatTanggalJam(data.Order.DibuatPada, lok), false)
	}
	if nama := strings.TrimSpace(data.Order.NamaPelanggan); nama != "" {
		doc.TulisKiriKanan("PELANGGAN:", nama, true)
	}
	if acc := strings.TrimSpace(data.NamaACC); acc != "" {
		teksACC := "[OK] " + acc
		if !data.WaktuACC.IsZero() {
			teksACC += " (" + data.WaktuACC.In(lok).Format("15:04") + ")"
		}
		doc.TulisKiriKanan("STATUS ACC:", teksACC, true)
	}
	doc.GarisTebal()
}

func tulisPekerjaanSPK(doc *DokumenESCPOS, data DataCetak) {
	doc.TulisTengah("RINCIAN PEKERJAAN OPERATOR", true)
	doc.GarisPutus()

	for i, it := range data.Order.Items {
		judul := fmt.Sprintf("JOB %d: %s", i+1, strings.ToUpper(it.NamaProduk))
		qty := fmt.Sprintf("[%d]", it.Qty)
		doc.TulisKiriKanan(judul, qty, true)
		if it.PanjangCm > 0 && it.LebarCm > 0 {
			doc.TulisBaris(fmt.Sprintf("- UKURAN: %d x %d cm", it.PanjangCm, it.LebarCm))
		}
		if desk := strings.TrimSpace(it.Deskripsi); desk != "" {
			doc.TulisBaris("- SPEC  : " + desk)
		}
		doc.GarisPutus()
	}
}

func tulisCatatanDanFolderSPK(doc *DokumenESCPOS, data DataCetak) {
	if catatan := strings.TrimSpace(data.Order.Catatan); catatan != "" {
		doc.TulisTebal("CATATAN KHUSUS WORKSHOP:")
		doc.TulisBaris(catatan)
		doc.GarisPutus()
	}
	if folder := strings.TrimSpace(data.Order.FolderPath); folder != "" {
		doc.TulisTebal("FOLDER FILE DESAIN:")
		doc.TulisBaris(folder)
		doc.GarisPutus()
	}
}

func tulisParafSPK(doc *DokumenESCPOS) {
	doc.TulisTebal("PARAF OPERATOR & QC:")
	doc.TulisTengah("SETTING | CETAK | FINISHING/QC", false)
	doc.BarisKosong()
	doc.TulisTengah("[     ] | [   ] | [          ]", false)
	doc.GarisPutus()
	doc.TulisTengah("LEMBAR KERJA INTERNAL PRODUKSI", false)
}
