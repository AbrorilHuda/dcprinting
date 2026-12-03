package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const prefixFileBackup = "dcprinting_"

// BackupDatabase membuat salinan utuh database ke folderTujuan menggunakan
// perintah VACUUM INTO agar aman meskipun database sedang aktif dengan mode WAL.
// Bila maksGenerasi > 0, file backup lama di luar batas tersebut akan dihapus.
func (db *DB) BackupDatabase(folderTujuan string, maksGenerasi int) (string, error) {
	folderTujuan = strings.TrimSpace(folderTujuan)
	if folderTujuan == "" {
		return "", fmt.Errorf("backup database: folder tujuan kosong")
	}
	if err := os.MkdirAll(folderTujuan, 0o755); err != nil {
		return "", fmt.Errorf("buat folder backup %q: %w", folderTujuan, err)
	}

	namaFile := fmt.Sprintf("%s%s.db", prefixFileBackup, time.Now().Format("20060102_150405"))
	pathTujuan := filepath.Join(folderTujuan, namaFile)

	// Escape tanda petik tunggal untuk literal SQL VACUUM INTO.
	pathEscaped := strings.ReplaceAll(pathTujuan, "'", "''")
	if _, err := db.sql.Exec(fmt.Sprintf("VACUUM INTO '%s'", pathEscaped)); err != nil {
		return "", fmt.Errorf("eksekusi VACUUM INTO %q: %w", pathTujuan, err)
	}

	if maksGenerasi > 0 {
		if err := pangkasBackupLama(folderTujuan, maksGenerasi); err != nil {
			return pathTujuan, err
		}
	}
	return pathTujuan, nil
}

func pangkasBackupLama(folderTujuan string, maksGenerasi int) error {
	entri, err := os.ReadDir(folderTujuan)
	if err != nil {
		return fmt.Errorf("baca folder backup %q: %w", folderTujuan, err)
	}

	var daftar []string
	for _, e := range entri {
		if e.IsDir() {
			continue
		}
		nama := e.Name()
		if strings.HasPrefix(nama, prefixFileBackup) && strings.HasSuffix(nama, ".db") {
			daftar = append(daftar, nama)
		}
	}

	if len(daftar) <= maksGenerasi {
		return nil
	}

	// Format nama YYYYMMDD_HHMMSS membuat urutan alfabetis identik dengan urutan kronologis.
	sort.Strings(daftar)
	jumlahHapus := len(daftar) - maksGenerasi
	for _, nama := range daftar[:jumlahHapus] {
		pathHapus := filepath.Join(folderTujuan, nama)
		if err := os.Remove(pathHapus); err != nil {
			return fmt.Errorf("hapus backup lama %q: %w", pathHapus, err)
		}
	}
	return nil
}
