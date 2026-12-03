//go:build windows

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// buatFolderDesain membuat folder desain order secara otomatis.
// Jika folder jaringan tidak terjangkau, mengembalikan error tanpa menggagalkan penyimpanan order.
func buatFolderDesain(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("buat folder desain %q: %w", path, err)
	}
	return nil
}

// bukaFolderWindows membuka Windows Explorer pada path folder desain order.
func bukaFolderWindows(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("path folder desain kosong")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("folder %q tidak dapat diakses: %w", path, err)
	}
	if err := exec.Command("explorer.exe", path).Start(); err != nil {
		return fmt.Errorf("buka Windows Explorer: %w", err)
	}
	return nil
}

// bukaTautanBrowser membuka tautan WhatsApp (wa.me) di browser bawaan Windows.
func bukaTautanBrowser(tautan string) error {
	if strings.TrimSpace(tautan) == "" {
		return fmt.Errorf("tautan kosong")
	}
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", tautan).Start(); err != nil {
		return fmt.Errorf("buka tautan di browser: %w", err)
	}
	return nil
}
