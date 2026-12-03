// Package printing menyusun dokumen cetak Nota Kasir dan SPK Produksi dalam
// format perintah ESC/POS (serta pratinjau teks polos) untuk printer thermal
// 58 mm dan 80 mm.
package printing

import (
	"bytes"
	"strings"
)

// Konstanta lebar kertas thermal yang didukung (dalam milimeter).
const (
	LebarKertas58mm = 58
	LebarKertas80mm = 80

	kolom58mm = 32
	kolom80mm = 48
)

// Urutan byte standar ESC/POS untuk printer thermal umum (Epson, Xprinter, dll.).
var (
	cmdInit         = []byte{0x1B, 0x40}
	cmdAlignKiri    = []byte{0x1B, 0x61, 0x00}
	cmdAlignTengah  = []byte{0x1B, 0x61, 0x01}
	cmdAlignKanan   = []byte{0x1B, 0x61, 0x02}
	cmdBoldAktif    = []byte{0x1B, 0x45, 0x01}
	cmdBoldMati     = []byte{0x1B, 0x45, 0x00}
	cmdUkuranNormal = []byte{0x1D, 0x21, 0x00}
	cmdUkuranBesar  = []byte{0x1D, 0x21, 0x11} // 2x lebar dan 2x tinggi
	cmdPotongKertas = []byte{0x1D, 0x56, 0x42, 0x00}
)

// DokumenESCPOS menampung aliran byte ESC/POS sekaligus salinan teks polos
// untuk pratinjau layar dan pengujian otomatis.
type DokumenESCPOS struct {
	lebarKolom int
	raw        bytes.Buffer
	teks       strings.Builder
}

// BaruDokumenESCPOS membuat dokumen cetak baru sesuai lebar kertas (58 atau 80 mm).
// Nilai selain 80 mm otomatis memakai 58 mm (32 kolom) sebagai bawaan aman.
func BaruDokumenESCPOS(lebarKertasMm int) *DokumenESCPOS {
	kolom := kolom58mm
	if lebarKertasMm == LebarKertas80mm {
		kolom = kolom80mm
	}
	d := &DokumenESCPOS{lebarKolom: kolom}
	d.raw.Write(cmdInit)
	return d
}

// LebarKolom mengembalikan jumlah karakter per baris untuk dokumen ini.
func (d *DokumenESCPOS) LebarKolom() int {
	return d.lebarKolom
}

// TulisBaris menulis satu atau lebih baris rata kiri dengan pembungkusan kata otomatis.
func (d *DokumenESCPOS) TulisBaris(teks string) {
	d.raw.Write(cmdAlignKiri)
	for _, baris := range bungkusTeks(teks, d.lebarKolom) {
		d.raw.WriteString(baris + "\n")
		d.teks.WriteString(baris + "\n")
	}
}

// TulisTebal menulis baris rata kiri dengan huruf tebal.
func (d *DokumenESCPOS) TulisTebal(teks string) {
	d.raw.Write(cmdAlignKiri)
	d.raw.Write(cmdBoldAktif)
	for _, baris := range bungkusTeks(teks, d.lebarKolom) {
		d.raw.WriteString(baris + "\n")
		d.teks.WriteString(baris + "\n")
	}
	d.raw.Write(cmdBoldMati)
}

// TulisTengah menulis teks rata tengah (opsional tebal).
func (d *DokumenESCPOS) TulisTengah(teks string, tebal bool) {
	d.raw.Write(cmdAlignTengah)
	if tebal {
		d.raw.Write(cmdBoldAktif)
	}
	for _, baris := range bungkusTeks(teks, d.lebarKolom) {
		d.raw.WriteString(baris + "\n")
		d.teks.WriteString(rataTengahTeks(baris, d.lebarKolom) + "\n")
	}
	if tebal {
		d.raw.Write(cmdBoldMati)
	}
	d.raw.Write(cmdAlignKiri)
}

// TulisBesarTengah menulis teks ukuran 2x (lebar & tinggi) tebal di tengah,
// dipakai untuk menonjolkan deadline pada lembar SPK.
func (d *DokumenESCPOS) TulisBesarTengah(teks string) {
	d.raw.Write(cmdAlignTengah)
	d.raw.Write(cmdBoldAktif)
	d.raw.Write(cmdUkuranBesar)

	lebarBesar := d.lebarKolom / 2
	for _, baris := range bungkusTeks(teks, lebarBesar) {
		d.raw.WriteString(baris + "\n")
		d.teks.WriteString(rataTengahTeks(baris, d.lebarKolom) + "\n")
	}

	d.raw.Write(cmdUkuranNormal)
	d.raw.Write(cmdBoldMati)
	d.raw.Write(cmdAlignKiri)
}

// TulisKiriKanan menyusun teks kiri dan kanan dalam satu baris sesuai lebar kolom.
// Jika gabungan teks melebihi lebar kolom, bagian kanan diletakkan pada baris berikutnya.
func (d *DokumenESCPOS) TulisKiriKanan(kiri, kanan string, tebal bool) {
	d.raw.Write(cmdAlignKiri)
	if tebal {
		d.raw.Write(cmdBoldAktif)
	}

	panjangTotal := len(kiri) + len(kanan)
	if panjangTotal+1 <= d.lebarKolom {
		spasi := d.lebarKolom - panjangTotal
		baris := kiri + strings.Repeat(" ", spasi) + kanan
		d.raw.WriteString(baris + "\n")
		d.teks.WriteString(baris + "\n")
	} else {
		for _, b := range bungkusTeks(kiri, d.lebarKolom) {
			d.raw.WriteString(b + "\n")
			d.teks.WriteString(b + "\n")
		}
		d.raw.Write(cmdAlignKanan)
		d.raw.WriteString(kanan + "\n")
		d.raw.Write(cmdAlignKiri)
		pad := d.lebarKolom - len(kanan)
		if pad < 0 {
			pad = 0
		}
		d.teks.WriteString(strings.Repeat(" ", pad) + kanan + "\n")
	}

	if tebal {
		d.raw.Write(cmdBoldMati)
	}
}

// GarisPutus menggambar garis pemisah tipis sepanjang lebar kertas.
func (d *DokumenESCPOS) GarisPutus() {
	garis := strings.Repeat("-", d.lebarKolom)
	d.raw.Write(cmdAlignKiri)
	d.raw.WriteString(garis + "\n")
	d.teks.WriteString(garis + "\n")
}

// GarisTebal menggambar garis pemisah tebal sepanjang lebar kertas.
func (d *DokumenESCPOS) GarisTebal() {
	garis := strings.Repeat("=", d.lebarKolom)
	d.raw.Write(cmdAlignKiri)
	d.raw.WriteString(garis + "\n")
	d.teks.WriteString(garis + "\n")
}

// BarisKosong menambahkan satu baris kosong sebagai jarak antar bagian.
func (d *DokumenESCPOS) BarisKosong() {
	d.raw.WriteString("\n")
	d.teks.WriteString("\n")
}

// Potong menggulung kertas beberapa baris lalu mengirim perintah potong kertas.
func (d *DokumenESCPOS) Potong() {
	d.raw.WriteString("\n\n\n")
	d.raw.Write(cmdPotongKertas)
}

// Bytes mengembalikan aliran byte ESC/POS mentah siap kirim ke printer thermal.
func (d *DokumenESCPOS) Bytes() []byte {
	hasil := make([]byte, d.raw.Len())
	copy(hasil, d.raw.Bytes())
	return hasil
}

// Teks mengembalikan representasi teks polos dokumen untuk pratinjau layar.
func (d *DokumenESCPOS) Teks() string {
	return d.teks.String()
}

func bungkusTeks(teks string, lebar int) []string {
	if lebar <= 0 {
		return []string{teks}
	}
	teks = strings.TrimRight(teks, "\r\n")
	if teks == "" {
		return []string{""}
	}

	var hasil []string
	for _, paragraf := range strings.Split(teks, "\n") {
		sisa := strings.TrimSpace(paragraf)
		if sisa == "" {
			hasil = append(hasil, "")
			continue
		}
		for len(sisa) > lebar {
			potong := strings.LastIndex(sisa[:lebar+1], " ")
			if potong <= 0 {
				potong = lebar
			}
			hasil = append(hasil, strings.TrimSpace(sisa[:potong]))
			sisa = strings.TrimSpace(sisa[potong:])
		}
		if sisa != "" {
			hasil = append(hasil, sisa)
		}
	}
	return hasil
}

func rataTengahTeks(baris string, lebar int) string {
	if len(baris) >= lebar {
		return baris
	}
	kiri := (lebar - len(baris)) / 2
	return strings.Repeat(" ", kiri) + baris
}
