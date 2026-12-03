# PRD dcprinting: Sistem Kasir dan Manajemen Order Percetakan

Versi 0.1 (draft) · Desember 2026 · Pemilik produk: demtimcod · Pemakaian: internal, satu outlet

## 1. Ringkasan

**dcprinting** adalah aplikasi desktop Windows untuk mengelola order, harga, pembayaran, dan antrean produksi di satu percetakan. Aplikasi berjalan lokal (tanpa internet), ditulis dengan **Go** dan antarmuka native **Gio** (tanpa webview), dengan database **SQLite**. File desain pelanggan tetap disimpan di folder sharing Windows dan dikaitkan otomatis ke nomor order.

Tujuan utamanya: mengganti pencatatan manual (chat WhatsApp, editor, dan kasir yang terpisah) dengan satu alur yang tercatat, mulai dari pesanan masuk sampai lunas dan diambil.

## 2. Latar Belakang dan Masalah

Alur saat ini:

1. Pelanggan mengirim pesanan dan file lewat WhatsApp.
2. Admin depan mengerjakan desain di editor.
3. Setelah desain disetujui, transaksi dicatat di admin-kasir.
4. File editan disimpan di folder sharing jaringan Windows.

Masalah yang ingin diselesaikan:

- Order, file desain, dan pembayaran tidak terhubung satu sama lain.
- Status pengerjaan dan deadline tidak terlihat jelas, sehingga order mudah telat.
- Perhitungan harga (satuan bertingkat, per m², paket) rawan salah hitung.
- DP, sisa bayar, dan piutang sulit dilacak.
- Persetujuan (ACC) desain oleh pelanggan tidak tercatat, sehingga rawan sengketa saat komplain.

## 3. Tujuan dan Bukan Tujuan

### Tujuan

- Setiap order memiliki nomor, status, deadline, folder desain, dan riwayat pembayaran.
- Harga dihitung otomatis dan konsisten sesuai aturan produk.
- Kasir dan admin dapat bekerja cepat dengan keyboard.
- Aplikasi ringan (puluhan MB RAM), startup cepat, dan tetap jalan tanpa internet.
- Data aman lewat backup otomatis.

### Bukan Tujuan (versi 1)

- Bukan SaaS atau multi-outlet.
- Tidak ada integrasi WhatsApp otomatis (API atau bot). Hanya tombol click-to-chat.
- Tidak ada aplikasi mobile atau portal pelanggan.
- Tidak ada manajemen stok bahan lengkap (menyusul di fase berikutnya).
- Tidak ada pembayaran QRIS terintegrasi. QRIS hanya dicatat sebagai metode bayar.

## 4. Pengguna dan Peran

| Peran | Tugas utama |
| --- | --- |
| Admin depan | Menerima chat WA, membuat order, mengerjakan desain, meminta ACC |
| Kasir | Menghitung harga, menerima DP dan pelunasan, mencetak nota |
| Produksi | Melihat antrean, mengubah status produksi |
| Owner | Mengatur produk dan harga, melihat laporan |

Versi 1 diasumsikan dipakai di **satu PC** dengan satu akun (peran bisa digabung). Pemisahan login per peran dan penggunaan beberapa PC dibahas di bagian Pertanyaan Terbuka.

## 5. Alur Utama

`Chat WA → Order dibuat (folder otomatis) → Desain → Menunggu ACC → Hitung harga + DP → Produksi → Siap Diambil → Lunas dan Selesai`

Catatan alur:

- Order boleh dibuat sebelum harga final, lalu harga dikunci setelah ACC.
- Order dapat kembali dari **Menunggu ACC** ke **Desain** bila ada revisi, dan setiap perpindahan tercatat.
- Pelunasan bisa terjadi di tahap mana pun, tetapi order baru boleh ditandai **Selesai** setelah lunas.

## 6. Ruang Lingkup

### MVP (wajib)

1. Order baru dengan item dan kalkulator harga.
2. Antrean order dengan status dan deadline.
3. Detail order dan perubahan status.
4. DP, pelunasan, dan riwayat pembayaran.
5. Folder desain otomatis per order dan tombol Buka Folder.
6. Cetak nota dan SPK (printer thermal).
7. Tombol WhatsApp dengan template pesan.
8. Data pelanggan sederhana.
9. Backup database otomatis.

### Fase 2

- Laporan harian dan bulanan (omzet, piutang, produk terlaris, order telat).
- Pengaturan produk dan harga lewat layar (di MVP boleh lewat data awal).
- Stok bahan dan pemakaian otomatis.
- Pratinjau gambar dari folder desain.
- Login dan peran.

### Fase 3 (opsional)

- Mode server-klien untuk beberapa PC.
- Integrasi WhatsApp otomatis.
- Ekspor laporan ke Excel atau PDF.

## 7. Kebutuhan Fungsional

### 7.1 Order

- Nomor order otomatis berformat `ORD-0001`, berurutan, tidak boleh duplikat.
- Data order: pelanggan, sumber (WA, Datang Langsung, Telepon), item, catatan, deadline (tanggal dan jam), status, total, dan pembayaran.
- Satu order dapat memiliki banyak item.
- Order dapat diedit selama belum berstatus Produksi. Setelah itu, perubahan harga atau item harus tercatat sebagai penyesuaian.
- Pembatalan order mewajibkan alasan, dan order tidak dihapus permanen.

### 7.2 Harga dan Kalkulator

Aplikasi mendukung beberapa model harga. Produk dan tarif nyata ditetapkan owner, daftar di bawah adalah **asumsi awal** yang perlu dikonfirmasi.

| Model | Contoh produk | Aturan hitung |
| --- | --- | --- |
| Satuan bertingkat | Print, fotokopi, jilid, laminating | Harga per lembar tergantung rentang jumlah (misalnya 1-10, 11-50, 51+) |
| Per luas (m²) | Banner, spanduk, stiker vinyl | Panjang × lebar × harga per m², dengan minimal charge dan pembulatan |
| Paket atau custom | Kartu nama, undangan, brosur | Harga berdasarkan kombinasi bahan, ukuran, jumlah, dan finishing |
| Jasa | Desain, edit file, ongkir | Harga tetap atau per jam |

Aturan umum:

- Semua uang disimpan sebagai **bilangan bulat Rupiah** (tanpa floating point).
- Diskon dapat diberikan per item atau per order, dan wajib punya alasan singkat.
- Setelah order berstatus Produksi, harga terkunci dan tidak berubah meskipun tarif produk berubah.
- Seluruh logika harga memiliki unit test, terutama untuk batas rentang dan pembulatan.

### 7.3 Status Order

| Status | Arti | Warna |
| --- | --- | --- |
| Desain | Sedang didesain atau dicek filenya | Abu-abu |
| Menunggu ACC | Menunggu persetujuan pelanggan | Kuning |
| Produksi | Sedang dicetak atau difinishing | Biru |
| Siap Diambil | Selesai dan menunggu pelanggan | Hijau |
| Selesai | Sudah diambil dan lunas | Abu-abu gelap |
| Batal | Dibatalkan dengan alasan | Merah muda |

Tanda **Telat** (merah) muncul otomatis bila deadline terlewat dan status belum Siap Diambil. Setiap perubahan status mencatat waktu dan pengguna. Saat ACC, dicatat siapa yang menyetujui (nama pelanggan) dan kapan.

### 7.4 Pembayaran

- Metode: Tunai, QRIS, Transfer.
- Mendukung DP, pelunasan bertahap, dan pembayaran penuh.
- Sisa bayar dihitung otomatis dan tampil menonjol di antrean dan detail order.
- Pembayaran tidak dihapus, hanya dibatalkan dengan catatan (koreksi tercatat).
- Piutang pelanggan langganan dapat dilihat dari daftar order belum lunas.
- Kembalian dihitung untuk pembayaran tunai.

### 7.5 Folder Desain

- Saat order dibuat, aplikasi membuat folder otomatis di folder sharing, dengan pola `\\PC-SERVER\Order\2026-12\ORD-0013_NamaPelanggan\` (alamat dapat diatur).
- Path disimpan pada data order.
- Tombol **Buka Folder** membuka Windows Explorer ke folder tersebut, dan tombol **Copy Path** menyalin path.
- Jika folder tidak dapat diakses, aplikasi menampilkan pesan yang jelas dan order tetap bisa disimpan.
- Aplikasi tidak mengunggah atau menyalin file desain ke dalam database.

### 7.6 WhatsApp (click-to-chat)

- Tombol membuka `wa.me/<nomor>?text=<pesan>` di browser atau aplikasi WhatsApp.
- Template pesan: desain siap untuk ACC, pesanan siap diambil, pengingat sisa bayar.
- Nomor dinormalisasi ke format internasional Indonesia (62...).

### 7.7 Cetak

- **Nota**: nomor order, tanggal, pelanggan, rincian item, total, DP, sisa bayar. Lebar kertas 58 mm atau 80 mm (dapat diatur).
- **SPK**: rincian produksi (ukuran, bahan, jumlah, finishing, deadline yang besar dan tebal), tanpa harga.
- Cetak langsung ke printer thermal (ESC/POS), dengan cadangan berupa cetak lewat printer Windows.
- Cetak ulang diperbolehkan dan ditandai sebagai salinan.

### 7.8 Pelanggan

- Data: nama, nomor WhatsApp, catatan.
- Pencarian cepat saat membuat order, dengan pelengkapan otomatis dari pelanggan yang ada.
- Riwayat order per pelanggan dan fitur duplikasi order untuk cetak ulang.

### 7.9 Backup dan Keamanan Data

- Backup otomatis file database ke lokasi kedua (drive lain atau flashdisk) secara terjadwal, minimal harian dan saat aplikasi ditutup.
- Menyimpan beberapa generasi backup (misalnya 14 terakhir).
- Fitur pemulihan dari backup lewat layar pengaturan.
- Database memakai mode WAL dan transaksi untuk mencegah data rusak saat listrik padam.

## 8. Desain Antarmuka

Desain visual dibuat di Google Stitch dan diterjemahkan ke Gio secara manual. Acuan gaya:

- Layar target 1366×768, tema terang, gaya datar dan padat (tanpa bayangan berat atau blur).
- Font Inter, warna utama biru `#1D4ED8`, radius sudut 6 px.
- Sidebar kiri 220 px: Antrean Order, Order Baru, Pelanggan, Produk & Harga, Laporan, Pengaturan.
- Warna status konsisten di seluruh aplikasi (lihat 7.3).
- Prioritas keyboard: urutan Tab logis, Enter untuk simpan, Ctrl+N untuk order baru, Ctrl+F untuk mencari.

### Layar MVP

| Layar | Isi utama |
| --- | --- |
| Antrean Order | Papan 4 kolom (Desain, Menunggu ACC, Produksi, Siap Diambil) dan tampilan tabel, filter tanggal, pencarian |
| Order Baru | Form pelanggan, tabel item, bantuan hitung per m², deadline, folder desain, ringkasan total, DP, metode bayar |
| Detail Order | Stepper status, item, ACC, folder, riwayat pembayaran, aksi cetak dan WA |
| Pembayaran | Input DP atau pelunasan, kembalian, pratinjau nota |
| Pelanggan | Daftar, pencarian, riwayat |

## 9. Model Data (garis besar)

| Entitas | Atribut utama |
| --- | --- |
| Pelanggan | id, nama, nomor WA, catatan |
| Produk | id, nama, kategori, model harga, satuan, aktif |
| Tarif | id, produk, rentang jumlah atau harga per m², minimal charge, berlaku mulai |
| Order | id, nomor, pelanggan, sumber, status, deadline, folder\_path, total, diskon, catatan, dibuat, diubah |
| ItemOrder | id, order, produk, deskripsi, ukuran, qty, harga satuan, subtotal |
| Pembayaran | id, order, jumlah, metode, waktu, catatan, dibatalkan |
| RiwayatStatus | id, order, dari, ke, waktu, catatan (termasuk data ACC) |
| Pengaturan | kunci, nilai (folder induk, lebar nota, nama printer, lokasi backup) |

## 10. Arsitektur dan Teknologi

| Aspek | Keputusan |
| --- | --- |
| Bahasa | Go |
| UI | Gio (native, digambar GPU, tanpa webview), tanpa compiler C di Windows |
| Database | SQLite lewat `modernc.org/sqlite` (pure Go) |
| Cetak | ESC/POS langsung ke printer thermal |
| Platform | Windows 10 Pro (64-bit) |
| Jaringan | Lokal, tanpa internet. Folder desain lewat path UNC |
| Distribusi | Satu berkas `.exe` dibangun dengan `-H windowsgui` |

Struktur proyek:

```
dcprinting/
  main.go
  internal/core/      (model, kalkulator harga, status)
  internal/storage/   (SQLite, migrasi)
  internal/printing/  (nota dan SPK)
  ui/                 (theme, komponen, layar)
```

Prinsip: lapisan `core` tidak bergantung pada UI maupun database, sehingga mudah diuji dan bisa dipakai ulang bila kelak dibuat mode server-klien.

## 11. Kebutuhan Non-Fungsional

- **Performa**: aplikasi terbuka kurang dari 2 detik, penggunaan RAM di bawah sekitar 150 MB.
- **Keandalan**: data tidak hilang saat listrik padam, dengan transaksi atomik dan backup.
- **Kegunaan**: kasir terlatih dapat membuat order sederhana kurang dari 1 menit.
- **Ketahanan**: aplikasi tetap bekerja bila folder sharing atau printer tidak tersedia, dengan pesan kesalahan yang jelas.
- **Lokalisasi**: seluruh teks dalam bahasa Indonesia, format Rupiah `Rp1.250.000`, tanggal `dd/mm/yyyy`, zona waktu lokal.
- **Perawatan**: logika harga dan status memiliki unit test, dan migrasi database terversi.
- **Ruang disk**: ukuran aplikasi dan toolchain kecil karena disk C: terbatas. Cache dan proyek diletakkan di drive lain.

## 12. Risiko dan Mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Salah hitung harga | Kerugian langsung | Unit test, harga terkunci setelah ACC, pembulatan seragam |
| Database rusak atau hilang | Kehilangan data transaksi | WAL, backup otomatis ke lokasi kedua, uji pemulihan |
| Gio memiliki widget terbatas dan API berubah antar versi | Pengerjaan UI lebih lama | Bangun komponen sendiri, kunci versi di `go.mod`, mulai dari layar sederhana |
| Folder sharing tidak terjangkau | Tombol folder gagal | Penanganan kesalahan jelas, path tetap tersimpan |
| Beberapa PC memakai satu SQLite lewat network share | Database korup | Tidak didukung di v1. Bila perlu multi-PC, gunakan mode server (Fase 3) |
| Printer thermal berbeda perintah | Cetak berantakan | Uji dengan printer asli sejak awal, sediakan cetak cadangan |

## 13. Roadmap

| Tahap | Isi | Hasil |
| --- | --- | --- |
| 0 | Setup Go dan Gio, jendela percobaan, kerangka proyek | Jendela tampil di Windows |
| 1 | `core`: model, kalkulator harga, status, unit test | Logika harga teruji |
| 2 | `storage`: skema SQLite, migrasi, simpan dan ambil order | Data tersimpan |
| 3 | UI: theme dan komponen, Antrean Order, Order Baru | Order dapat dibuat |
| 4 | Detail order, pembayaran, folder desain otomatis | Alur lengkap sampai lunas |
| 5 | Cetak nota dan SPK, tombol WA | Siap dipakai harian |
| 6 | Backup otomatis dan uji coba paralel dengan cara lama | MVP rilis |
| 7 | Laporan, pengaturan harga, stok (Fase 2) | Fitur lanjutan |

## 14. Kriteria Penerimaan MVP

- Order baru dengan 3 jenis produk berbeda (satuan, per m², paket) dapat dibuat dengan total yang benar.
- Status dapat berpindah sepanjang alur, dan riwayatnya tercatat.
- DP dan pelunasan memperbarui sisa bayar dengan benar, dan order lunas dapat diselesaikan.
- Folder order terbentuk otomatis dan dapat dibuka dari aplikasi.
- Nota dan SPK tercetak benar di printer thermal outlet.
- Backup berjalan otomatis dan pemulihan berhasil diuji.
- Aplikasi dipakai minimal satu minggu paralel dengan cara lama tanpa selisih data.

## 15. Pertanyaan Terbuka

1. Berapa PC yang dipakai (admin dan kasir satu PC atau terpisah)? Ini menentukan perlunya mode server-klien.
2. Daftar produk dan tarif sebenarnya, termasuk rentang harga bertingkat, minimal charge, dan aturan pembulatan.
3. Apakah perlu login dan hak akses per peran sejak awal?
4. Lebar kertas dan merek printer thermal yang dipakai (58 mm atau 80 mm).
5. Apakah perlu pelacakan stok bahan di MVP atau cukup di Fase 2?
6. Lokasi pasti folder sharing dan drive untuk backup.
7. Format nomor order yang diinginkan (berurutan terus atau reset per bulan).
