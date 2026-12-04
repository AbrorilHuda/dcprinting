package storage

import (
	"fmt"
	"strings"

	"dcprinting/internal/core"
)

const maksPercobaanKodeMember = 10

// SimpanPelanggan menambah pelanggan baru (bila ID == 0) atau memperbarui yang sudah ada.
// Bila pelanggan bertipe Member (selain Reguler) dan belum memiliki KodeMember,
// sistem otomatis membuatkan ID Member acak 8 digit yang unik.
func (db *DB) SimpanPelanggan(p *core.Pelanggan) error {
	nama := strings.TrimSpace(p.Nama)
	if nama == "" {
		return fmt.Errorf("simpan pelanggan: nama wajib diisi")
	}
	if p.DiskonPersen < 0 || p.DiskonPersen > 100 {
		return fmt.Errorf("simpan pelanggan: diskon persen harus 0-100, dapat %d", p.DiskonPersen)
	}
	p.Nama = nama
	if p.TipeMember == "" {
		p.TipeMember = core.MemberReguler
	}
	p.KodeMember = strings.TrimSpace(p.KodeMember)
	if p.TipeMember != core.MemberReguler && p.KodeMember == "" {
		kode, err := db.buatKodeMemberUnik()
		if err != nil {
			return err
		}
		p.KodeMember = kode
	}

	if p.ID == 0 {
		res, err := db.sql.Exec(
			`INSERT INTO pelanggan (kode_member, nama, instansi, nomor_wa, tipe_member, diskon_persen, catatan)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			p.KodeMember, p.Nama, strings.TrimSpace(p.Instansi), strings.TrimSpace(p.NomorWA),
			string(p.TipeMember), p.DiskonPersen, strings.TrimSpace(p.Catatan),
		)
		if err != nil {
			return fmt.Errorf("tambah pelanggan %q: %w", p.Nama, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ambil id pelanggan %q: %w", p.Nama, err)
		}
		p.ID = id
		return nil
	}

	_, err := db.sql.Exec(
		`UPDATE pelanggan
		 SET kode_member = ?, nama = ?, instansi = ?, nomor_wa = ?, tipe_member = ?, diskon_persen = ?, catatan = ?
		 WHERE id = ?`,
		p.KodeMember, p.Nama, strings.TrimSpace(p.Instansi), strings.TrimSpace(p.NomorWA),
		string(p.TipeMember), p.DiskonPersen, strings.TrimSpace(p.Catatan), p.ID,
	)
	if err != nil {
		return fmt.Errorf("perbarui pelanggan %d: %w", p.ID, err)
	}
	return nil
}

// AmbilPelanggan membaca satu data pelanggan berdasarkan ID.
func (db *DB) AmbilPelanggan(id int64) (core.Pelanggan, error) {
	var p core.Pelanggan
	var tipe string
	err := db.sql.QueryRow(
		`SELECT id, kode_member, nama, instansi, nomor_wa, tipe_member, diskon_persen, catatan
		 FROM pelanggan WHERE id = ?`, id,
	).Scan(&p.ID, &p.KodeMember, &p.Nama, &p.Instansi, &p.NomorWA, &tipe, &p.DiskonPersen, &p.Catatan)
	if err != nil {
		return core.Pelanggan{}, fmt.Errorf("ambil pelanggan %d: %w", id, err)
	}
	p.TipeMember = normalisasiTipeMember(tipe)
	return p, nil
}

// CariPelanggan mencari pelanggan berdasarkan potongan ID member, nama, instansi, atau nomor WhatsApp.
// Jika kataKunci kosong, seluruh pelanggan dikembalikan berurutan menurut nama.
func (db *DB) CariPelanggan(kataKunci string) ([]core.Pelanggan, error) {
	pola := "%" + strings.TrimSpace(kataKunci) + "%"
	rows, err := db.sql.Query(
		`SELECT id, kode_member, nama, instansi, nomor_wa, tipe_member, diskon_persen, catatan
		 FROM pelanggan
		 WHERE kode_member LIKE ? OR nama LIKE ? OR instansi LIKE ? OR nomor_wa LIKE ?
		 ORDER BY nama ASC`,
		pola, pola, pola, pola,
	)
	if err != nil {
		return nil, fmt.Errorf("cari pelanggan %q: %w", kataKunci, err)
	}
	defer rows.Close()

	var hasil []core.Pelanggan
	for rows.Next() {
		var p core.Pelanggan
		var tipe string
		if err := rows.Scan(&p.ID, &p.KodeMember, &p.Nama, &p.Instansi, &p.NomorWA, &tipe, &p.DiskonPersen, &p.Catatan); err != nil {
			return nil, fmt.Errorf("baca baris pelanggan: %w", err)
		}
		p.TipeMember = normalisasiTipeMember(tipe)
		hasil = append(hasil, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pelanggan: %w", err)
	}
	return hasil, nil
}

// RingkasanPelanggan menghitung jumlah order tidak batal, total belanja, dan
// sisa piutang terbuka milik satu pelanggan.
func (db *DB) RingkasanPelanggan(pelangganID int64) (core.RingkasanPelanggan, error) {
	var r core.RingkasanPelanggan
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
		 WHERE o.pelanggan_id = ? AND o.status != ?`,
		pelangganID, string(core.StatusBatal),
	).Scan(&r.JumlahOrder, &r.TotalBelanja, &r.TotalPiutang)
	if err != nil {
		return core.RingkasanPelanggan{}, fmt.Errorf("ringkasan pelanggan %d: %w", pelangganID, err)
	}
	return r, nil
}

func (db *DB) buatKodeMemberUnik() (string, error) {
	for i := 0; i < maksPercobaanKodeMember; i++ {
		kode, err := core.BuatIDMemberAcak()
		if err != nil {
			return "", err
		}
		var ada int
		if err := db.sql.QueryRow("SELECT COUNT(1) FROM pelanggan WHERE kode_member = ?", kode).Scan(&ada); err != nil {
			return "", fmt.Errorf("cek keunikan kode member %s: %w", kode, err)
		}
		if ada == 0 {
			return kode, nil
		}
	}
	return "", fmt.Errorf("gagal menghasilkan kode member unik setelah %d percobaan", maksPercobaanKodeMember)
}

// lengkapiKodeMemberLama mengisi ID Member 8 digit secara otomatis untuk pelanggan
// bertipe Member yang sudah ada di database sebelum kolom kode_member ditambahkan.
func (db *DB) lengkapiKodeMemberLama() error {
	rows, err := db.sql.Query(
		"SELECT id FROM pelanggan WHERE tipe_member != ? AND kode_member = ''",
		string(core.MemberReguler),
	)
	if err != nil {
		return fmt.Errorf("cari member tanpa kode: %w", err)
	}
	var daftarID []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("baca id member tanpa kode: %w", err)
		}
		daftarID = append(daftarID, id)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("tutup query member tanpa kode: %w", err)
	}

	for _, id := range daftarID {
		kode, err := db.buatKodeMemberUnik()
		if err != nil {
			return err
		}
		if _, err := db.sql.Exec("UPDATE pelanggan SET kode_member = ? WHERE id = ?", kode, id); err != nil {
			return fmt.Errorf("simpan kode member lama %d: %w", id, err)
		}
	}
	return nil
}

func normalisasiTipeMember(s string) core.TipeMember {
	if strings.TrimSpace(s) == "" {
		return core.MemberReguler
	}
	return core.TipeMember(s)
}
