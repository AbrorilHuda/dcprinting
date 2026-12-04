package printing

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"dcprinting/internal/core"
)

// InfoToko menyimpan identitas outlet yang tampil di bagian atas nota dan SPK.
type InfoToko struct {
	Nama    string
	Alamat  string
	Telepon string
}

// DataCetak mengumpulkan seluruh informasi yang dibutuhkan untuk mencetak Nota atau SPK.
type DataCetak struct {
	Toko        InfoToko
	Order       core.Order
	Pembayaran  []core.Pembayaran
	Kasir       string
	NomorWA     string
	KodeMember  string
	TipeMember  core.TipeMember
	NamaACC     string
	WaktuACC    time.Time
	LebarKertas int
	Salinan     bool
	LokasiWaktu *time.Location
}

// BuatNota menyusun dokumen ESC/POS untuk Nota Kasir (dengan rincian harga,
// pembayaran DP/pelunasan, dan sisa bayar) sesuai referensi cetak dan PRD 7.7.
func BuatNota(data DataCetak) (*DokumenESCPOS, error) {
	if strings.TrimSpace(data.Order.Nomor) == "" {
		return nil, errors.New("buat nota: nomor order kosong")
	}

	lok := lokasiWaktu(data.LokasiWaktu)
	doc := BaruDokumenESCPOS(data.LebarKertas)

	tulisHeaderNota(doc, data)
	tulisMetaNota(doc, data, lok)
	tulisItemNota(doc, data.Order.Items)
	tulisRingkasanBayarNota(doc, data, lok)
	tulisFooterNota(doc, data, lok)

	doc.Potong()
	return doc, nil
}

func tulisHeaderNota(doc *DokumenESCPOS, data DataCetak) {
	if data.Salinan {
		doc.TulisTengah("*** SALINAN NOTA ***", true)
	}
	namaToko := strings.TrimSpace(data.Toko.Nama)
	if namaToko == "" {
		namaToko = "DCPRINTING"
	}
	doc.TulisTengah(strings.ToUpper(namaToko), true)
	if alamat := strings.TrimSpace(data.Toko.Alamat); alamat != "" {
		doc.TulisTengah(alamat, false)
	}
	if telp := strings.TrimSpace(data.Toko.Telepon); telp != "" {
		doc.TulisTengah("Telp/WA: "+telp, false)
	}
	doc.GarisPutus()
}

func tulisMetaNota(doc *DokumenESCPOS, data DataCetak, lok *time.Location) {
	doc.TulisKiriKanan("NO. ORDER:", "#"+data.Order.Nomor, true)
	if !data.Order.DibuatPada.IsZero() {
		doc.TulisKiriKanan("TANGGAL:", formatTanggalJam(data.Order.DibuatPada, lok), false)
	}
	if kasir := strings.TrimSpace(data.Kasir); kasir != "" {
		doc.TulisKiriKanan("KASIR:", kasir, false)
	}
	if nama := strings.TrimSpace(data.Order.NamaPelanggan); nama != "" {
		doc.TulisKiriKanan("PELANGGAN:", nama, true)
	}
	if kode := strings.TrimSpace(data.KodeMember); kode != "" {
		infoMember := kode
		if data.TipeMember != "" {
			infoMember = fmt.Sprintf("%s (%s)", kode, data.TipeMember)
		}
		doc.TulisKiriKanan("ID MEMBER:", infoMember, true)
	}
	if wa := strings.TrimSpace(data.NomorWA); wa != "" {
		doc.TulisKiriKanan("NO. WA:", wa, false)
	}
	doc.GarisPutus()
}

func tulisItemNota(doc *DokumenESCPOS, items []core.ItemOrder) {
	doc.TulisKiriKanan("ITEM / SPESIFIKASI", "SUBTOTAL", true)
	doc.GarisTebal()

	for i, it := range items {
		doc.TulisTebal(fmt.Sprintf("%d. %s", i+1, it.NamaProduk))
		if it.PanjangCm > 0 && it.LebarCm > 0 {
			doc.TulisBaris(fmt.Sprintf("   Ukuran: %d x %d cm", it.PanjangCm, it.LebarCm))
		}
		if desk := strings.TrimSpace(it.Deskripsi); desk != "" {
			doc.TulisBaris("   " + desk)
		}
		rincianQty := fmt.Sprintf("   %d x %s", it.Qty, core.FormatRupiah(it.HargaSatuan))
		doc.TulisKiriKanan(rincianQty, core.FormatRupiah(it.Subtotal), false)
		if it.Diskon > 0 {
			doc.TulisKiriKanan("   Diskon item", "-"+core.FormatRupiah(it.Diskon), false)
		}
	}
	doc.GarisPutus()
}

func tulisRingkasanBayarNota(doc *DokumenESCPOS, data DataCetak, lok *time.Location) {
	var subtotalKotor int64
	for _, it := range data.Order.Items {
		subtotalKotor += it.Subtotal
	}

	doc.TulisKiriKanan(fmt.Sprintf("Subtotal (%d item):", len(data.Order.Items)), core.FormatRupiah(subtotalKotor), false)
	if data.Order.Diskon > 0 {
		labelDiskon := "Diskon:"
		if alasan := strings.TrimSpace(data.Order.AlasanDiskon); alasan != "" {
			labelDiskon = fmt.Sprintf("Diskon (%s):", alasan)
		}
		doc.TulisKiriKanan(labelDiskon, "-"+core.FormatRupiah(data.Order.Diskon), false)
	}

	doc.GarisTebal()
	doc.TulisKiriKanan("TOTAL TAGIHAN:", core.FormatRupiah(data.Order.Total), true)
	doc.GarisPutus()

	for _, p := range data.Pembayaran {
		if p.Dibatalkan {
			continue
		}
		label := fmt.Sprintf("BAYAR (%s):", p.Metode)
		nominalTampil := p.Jumlah
		if p.Metode == core.MetodeTunai && p.UangDiterima > p.Jumlah {
			nominalTampil = p.UangDiterima
		}
		doc.TulisKiriKanan(label, core.FormatRupiah(nominalTampil), false)
		if p.Kembalian > 0 {
			doc.TulisKiriKanan("KEMBALIAN:", core.FormatRupiah(p.Kembalian), true)
		}
		if !p.Waktu.IsZero() {
			doc.TulisBaris("  " + formatTanggalJam(p.Waktu, lok))
		}
	}

	sisa := core.HitungSisaBayar(data.Order.Total, data.Pembayaran)
	doc.GarisPutus()
	if sisa == 0 {
		doc.TulisTengah("STATUS: LUNAS", true)
	} else {
		doc.TulisTengah("SISA TAGIHAN PELUNASAN:", true)
		doc.TulisTengah(core.FormatRupiah(sisa), true)
		doc.TulisTengah("Wajib dilunasi saat pengambilan", false)
	}
}

func tulisFooterNota(doc *DokumenESCPOS, data DataCetak, lok *time.Location) {
	if data.Order.Status == core.StatusSelesai {
		doc.GarisPutus()
		doc.TulisTengah("TERIMA KASIH", true)
		doc.TulisTengah("Pesanan telah diterima. Semoga memuaskan!", false)
		return
	}

	if !data.Order.Deadline.IsZero() {
		doc.GarisPutus()
		doc.TulisTengah("DEADLINE ESTIMASI AMBIL:", true)
		doc.TulisTengah(formatTanggalJam(data.Order.Deadline, lok), true)
	}
	doc.GarisPutus()
	doc.TulisTengah("TERIMA KASIH", true)
	doc.TulisTengah("Simpan nota ini untuk syarat pengambilan.", false)
}

func lokasiWaktu(lok *time.Location) *time.Location {
	if lok != nil {
		return lok
	}
	return time.Local
}

func formatTanggalJam(t time.Time, lok *time.Location) string {
	return t.In(lok).Format("02/01/2006 15:04")
}
