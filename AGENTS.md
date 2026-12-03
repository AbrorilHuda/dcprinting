INI PROYEK UNTUK DCPRINTING
 
SEMUA KEBUTUHAN SPEC ADA DI `prd.md`
 
DAN UNTUK REFERENSI UI ADA DI FOLDER `ui_refrensi`
 
Dokumen ini adalah aturan kerja untuk AI agent (dan manusia) yang menulis kode di proyek ini. Baca `PRD.md` sebelum mengerjakan fitur apa pun.
 
## 1. Prinsip Utama: Sederhana, Jangan Over-Engineering
 
Ini aplikasi kasir **satu outlet, dipakai sendiri, satu PC**. Bukan SaaS, bukan sistem terdistribusi.
 
- Pilih solusi **paling sederhana yang jalan**. Kode yang membosankan dan jelas lebih baik daripada kode yang pintar.
- **Jangan menambah fitur yang tidak diminta** di `PRD.md`. Kalau terpikir fitur bagus, tulis sebagai saran, jangan langsung dibuat.
- **Jangan membuat abstraksi lebih dulu.** Buat interface, generic, atau layer baru hanya setelah ada **minimal 2 pemakaian nyata** yang membutuhkannya.
- Hindari pola berat: dependency injection framework, event bus, plugin system, repository berlapis-lapis, ORM. Fungsi biasa dan struct biasa sudah cukup.
- Satu fungsi = satu tugas. Idealnya muat dalam satu layar (sekitar 40 baris).
- Kalau ragu antara "sederhana" dan "fleksibel", pilih **sederhana**.
- Kerjakan **satu perubahan kecil** per langkah, supaya mudah ditinjau dan di-rollback.
 
## 2. Stack (jangan diganti tanpa izin)
 
| Bagian | Pilihan |
|---|---|
| Bahasa | Go |
| UI | Gio (`gioui.org`), native, tanpa webview |
| Database | SQLite lewat `modernc.org/sqlite` (pure Go, tanpa CGO) |
| Platform | Windows 10, 64-bit |
| Cetak | ESC/POS ke printer thermal |
 
Aturan dependency:
 
- Hanya pakai `gioui.org` dan `modernc.org/sqlite` plus library standar Go.
- **Tambah dependency baru hanya setelah minta izin**, dan jelaskan kenapa library standar tidak cukup.
- Tidak boleh memakai CGO.
 
## 3. Struktur Proyek dan Batas Lapisan
 
```
dcprinting/
  main.go
  internal/core/      model, kalkulator harga, status order
  internal/storage/   SQLite, migrasi, query
  internal/printing/  nota dan SPK
  ui/                 theme, komponen, layar (Gio)
  test/               untuk code testing nya
```
 
Aturan ketergantungan (satu arah):
 
- `core` **tidak boleh** mengimpor `storage`, `printing`, maupun `ui`. Isinya logika murni, mudah diuji.
- `storage` boleh mengimpor `core`.
- `printing` boleh mengimpor `core`.
- `ui` boleh mengimpor semuanya, tapi **tidak boleh berisi logika bisnis** (hitung harga, aturan status). Logika itu tinggal dipanggil dari `core`.
 
## 4. Konvensi Kode Go
 
- Format dengan `gofmt`. Jalankan `go vet ./...` sebelum selesai.
- Nama jelas dan panjang lebih baik daripada singkatan (`hitungSisaBayar`, bukan `hsb`).
- Penanganan error: **selalu dicek**, dibungkus dengan konteks singkat:
  `return fmt.Errorf("simpan order %s: %w", nomor, err)`. Jangan `panic` untuk error biasa.
- Hindari variabel global, kecuali konfigurasi yang benar-benar tunggal.
- Hindari goroutine kecuali memang perlu (misalnya backup latar belakang). Jelaskan alasannya di komentar.
- Tidak ada "magic number": beri nama konstanta.
- Satu file satu topik. Jangan membuat file raksasa.
 
### Uang dan waktu (penting)
 
- **Uang selalu `int64` dalam Rupiah.** Tidak boleh `float`.
- Format tampilan `Rp1.250.000` dibuat oleh satu fungsi pembantu saja.
- Waktu disimpan sebagai UTC di database, ditampilkan dengan zona waktu lokal.
 
## 5. Gaya Komentar
 
Tujuan komentar: orang yang baru membuka file langsung paham **kenapa** kode ini ada. Komentar ditulis dalam **bahasa Indonesia**, singkat, dan jujur.
 
**Aturan:**
 
1. Setiap **paket** punya komentar di awal yang menjelaskan tujuannya dalam 1-3 kalimat.
2. Setiap **fungsi dan tipe yang diekspor** punya komentar satu baris yang diawali nama fungsinya (standar Go).
3. Komentar menjelaskan **kenapa**, bukan mengulang apa yang sudah jelas dari kode.
4. Aturan bisnis yang tidak kelihatan dari kode (pembulatan, minimal charge, rentang harga) **wajib** dikomentari.
5. Jangan menaruh komentar basi. Kalau mengubah kode, ubah komentarnya.
6. Hindari komentar yang menjelaskan kode buruk. Perbaiki kodenya.
 
**Penanda yang boleh dipakai:**
 
- `// TODO:` pekerjaan yang jelas dan akan dikerjakan.
- `// CATATAN:` hal penting yang mudah terlewat.
- `// ASUMSI:` keputusan sementara yang perlu dikonfirmasi (lihat Pertanyaan Terbuka di `PRD.md`).
 
**Contoh yang baik:**
 
```go
// HitungHargaPerMeter menghitung harga bahan yang dijual per m² (banner, stiker).
// Luas di bawah minimal tetap ditagih sebesar minimal agar rugi bahan tertutup.
func HitungHargaPerMeter(panjangCm, lebarCm int, hargaPerM2, minimal int64) int64 {
	luasMm2 := int64(panjangCm) * int64(lebarCm) * 100
	// Dibulatkan ke atas ke Rp100 terdekat. ASUMSI: aturan pembulatan belum dikonfirmasi.
	harga := (luasMm2*hargaPerM2 + 1_000_000 - 1) / 1_000_000
	if harga < minimal {
		return minimal
	}
	return bulatkanKeAtasRatusan(harga)
}
```
 
**Contoh yang buruk:**
 
```go
// i dijumlah 1
i++
```
 
## 6. Testing
 
- Semua logika di `core` (harga, status, pembayaran) **wajib punya unit test**, terutama batas rentang, pembulatan, dan minimal charge.
- Pakai table-driven test bawaan Go (`testing`). Tanpa framework tambahan.
- Setiap bug yang diperbaiki sebaiknya ditambahkan satu test yang mencegahnya muncul lagi.
- `storage`: uji dengan database SQLite sementara (`:memory:` atau file di folder temp).
- UI tidak wajib diuji otomatis di versi 1.
 
## 7. Aturan UI (Gio)
 
- Acuan tampilan ada di folder `ui_refrensi`. Ikuti desainnya, tapi **boleh disederhanakan** bila Gio sulit mewujudkannya. Hindari bayangan berlapis, blur, dan animasi berat.
- Semua warna, ukuran font, jarak, dan radius ada di **satu file `ui/theme.go`**. Jangan menulis angka warna di layar lain.
- Buat komponen kecil yang dipakai ulang (`StatusBadge`, `OrderCard`, `SidebarItem`, dan sebagainya). Jangan menyalin-tempel blok tampilan.
- Seluruh teks UI dalam **bahasa Indonesia**.
- Utamakan keyboard: urutan Tab logis, Enter untuk simpan, Ctrl+N order baru.
- Target layar **1366x768**.
- Versi Gio dikunci di `go.mod`. Jangan upgrade tanpa alasan karena API-nya sering berubah.
 
## 8. Data dan Keamanan
 
- Semua perubahan skema lewat **migrasi bertahap bernomor** di `internal/storage`. Jangan mengubah skema secara manual.
- Aktifkan mode WAL dan pakai transaksi untuk operasi yang mengubah lebih dari satu tabel.
- **Jangan menghapus data transaksi secara permanen.** Pakai penanda batal atau koreksi (lihat `PRD.md`).
- Jangan menyimpan file desain di database. Cukup simpan path folder-nya.
- Jangan menaruh data pelanggan nyata atau path asli di kode atau test. Pakai data contoh.
 
## 9. Perintah Umum
 
```powershell
go run .                                   # jalankan
go test ./...                              # semua test
go vet ./...                               # cek kode
gofmt -l .                                 # cek format
go build -ldflags "-H windowsgui" -o dcprinting.exe   # build tanpa jendela konsol
```
 
## 10. Cara Agent Bekerja
 
1. Baca `PRD.md` dan bagian yang relevan di `ui_refrensi` sebelum menulis kode.
2. Bila permintaan ambigu atau bertabrakan dengan PRD, **tanya dulu**, jangan menebak.
3. Kerjakan perubahan **kecil dan terfokus**. Jangan merombak file yang tidak terkait.
4. Setelah selesai, pastikan `go build`, `go vet`, dan `go test ./...` lolos.
5. Jelaskan singkat apa yang diubah dan kenapa, dalam bahasa Indonesia.
6. Jangan memindahkan, mengganti nama, atau menghapus file besar tanpa diminta.
 
## 11. Yang Tidak Boleh Dilakukan
 
- Memakai webview, Electron, atau Tauri.
- Menambah ORM, framework web, atau library besar.
- Membuat server, API, atau fitur jaringan di versi 1 (aplikasi ini lokal).
- Menggunakan `float` untuk uang.
- Menaruh logika bisnis di dalam kode UI.
- Mengabaikan error dengan `_ = err`.
- Menambah fitur di luar `PRD.md` tanpa persetujuan.
 