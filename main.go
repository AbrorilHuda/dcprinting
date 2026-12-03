// Command dcprinting menjalankan aplikasi desktop kasir dan manajemen order
// percetakan berbasis Go, Gio (native), dan SQLite lokal.
package main

import (
	"fmt"
	"os"
	"strings"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	"dcprinting/internal/storage"
	"dcprinting/ui"
)

const (
	namaFileDB         = "dcprinting.db"
	maksGenerasiBackup = 14
)

func main() {
	db, err := storage.Buka(namaFileDB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal membuka database: %v\n", err)
		os.Exit(1)
	}
	if err := ui.SeedDataAwal(db); err != nil {
		fmt.Fprintf(os.Stderr, "gagal mengisi data awal produk: %v\n", err)
		_ = db.Tutup()
		os.Exit(1)
	}

	aplikasi := ui.BaruApp(db)

	go func() {
		defer tutupDenganBackup(db)

		w := new(app.Window)
		w.Option(
			app.Title("dcprinting — Kasir & Order Percetakan"),
			app.Size(unit.Dp(1366), unit.Dp(768)),
		)

		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				tutupDenganBackup(db)
				os.Exit(0)
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				aplikasi.Layout(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()

	app.Main()
}

// tutupDenganBackup menjalankan backup otomatis ke folder tujuan (bila diatur)
// sebelum menutup database saat aplikasi keluar (PRD 7.9).
func tutupDenganBackup(db *storage.DB) {
	if folder, err := db.AmbilPengaturan("lokasi_backup"); err == nil && strings.TrimSpace(folder) != "" {
		_, _ = db.BackupDatabase(folder, maksGenerasiBackup)
	}
	_ = db.Tutup()
}
