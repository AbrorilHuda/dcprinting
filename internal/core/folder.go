package core

import (
	"fmt"
	"strings"
	"time"
)

// BuatPathFolderOrder menyusun path folder desain untuk sebuah order sesuai pola
// di PRD 7.5: <folderInduk>\<YYYY-MM>\<NomorOrder>_<NamaPelanggan>.
// Karakter yang dilarang pada nama folder Windows dibersihkan otomatis.
func BuatPathFolderOrder(folderInduk string, waktuBuat time.Time, nomorOrder, namaPelanggan string) string {
	induk := strings.TrimRight(strings.TrimSpace(folderInduk), `\/`)
	bulan := waktuBuat.Format("2006-01")
	namaFolder := strings.TrimSpace(nomorOrder)

	namaBersih := bersihkanNamaFolder(namaPelanggan)
	if namaBersih != "" {
		namaFolder = fmt.Sprintf("%s_%s", namaFolder, namaBersih)
	}

	if induk == "" {
		return fmt.Sprintf(`%s\%s`, bulan, namaFolder)
	}
	return fmt.Sprintf(`%s\%s\%s`, induk, bulan, namaFolder)
}

// bersihkanNamaFolder menghapus karakter yang tidak diizinkan Windows pada nama folder
// dan mengganti spasi berurutan dengan garis bawah agar path rapi.
func bersihkanNamaFolder(nama string) string {
	const terlarang = `\/:*?"<>|`

	var b strings.Builder
	spasiTerakhir := false
	for _, r := range strings.TrimSpace(nama) {
		if strings.ContainsRune(terlarang, r) {
			continue
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if !spasiTerakhir && b.Len() > 0 {
				b.WriteByte('_')
				spasiTerakhir = true
			}
			continue
		}
		b.WriteRune(r)
		spasiTerakhir = false
	}

	// Windows melarang nama folder berakhiran titik atau spasi.
	return strings.TrimRight(b.String(), "._")
}
