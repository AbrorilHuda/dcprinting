//go:build windows

package printing

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modWinspool         = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinterW    = modWinspool.NewProc("OpenPrinterW")
	procClosePrinter    = modWinspool.NewProc("ClosePrinter")
	procStartDocPrinter = modWinspool.NewProc("StartDocPrinterW")
	procEndDocPrinter   = modWinspool.NewProc("EndDocPrinter")
	procStartPage       = modWinspool.NewProc("StartPagePrinter")
	procEndPage         = modWinspool.NewProc("EndPagePrinter")
	procWritePrinter    = modWinspool.NewProc("WritePrinter")
)

type docInfo1 struct {
	pDocName    *uint16
	pOutputFile *uint16
	pDatatype   *uint16
}

// KirimKePrinter mengirim aliran byte ESC/POS mentah ke printer thermal di Windows.
// Mendukung path share/port langsung (misalnya \\PC-KASIR\POS58 atau COM3)
// maupun nama printer yang terdaftar di Windows Spooler (winspool.drv).
func KirimKePrinter(namaPrinter string, data []byte) error {
	nama := strings.TrimSpace(namaPrinter)
	if nama == "" {
		return errors.New("kirim ke printer: nama printer belum diatur")
	}
	if len(data) == 0 {
		return errors.New("kirim ke printer: data cetak kosong")
	}

	upper := strings.ToUpper(nama)
	if strings.HasPrefix(nama, `\\`) || strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT") {
		if err := os.WriteFile(nama, data, 0); err != nil {
			return fmt.Errorf("tulis langsung ke port/share printer %q: %w", nama, err)
		}
		return nil
	}

	return kirimLewatSpooler(nama, data)
}

func kirimLewatSpooler(namaPrinter string, data []byte) error {
	namaUTF16, err := syscall.UTF16PtrFromString(namaPrinter)
	if err != nil {
		return fmt.Errorf("konversi nama printer %q: %w", namaPrinter, err)
	}

	var handle syscall.Handle
	r1, _, errOpen := procOpenPrinterW.Call(
		uintptr(unsafe.Pointer(namaUTF16)),
		uintptr(unsafe.Pointer(&handle)),
		0,
	)
	if r1 == 0 {
		return fmt.Errorf("buka printer %q: %w", namaPrinter, errOpen)
	}
	defer procClosePrinter.Call(uintptr(handle))

	docName, err := syscall.UTF16PtrFromString("dcprinting")
	if err != nil {
		return fmt.Errorf("konversi nama dokumen: %w", err)
	}
	dataType, err := syscall.UTF16PtrFromString("RAW")
	if err != nil {
		return fmt.Errorf("konversi tipe data RAW: %w", err)
	}

	info := docInfo1{
		pDocName:  docName,
		pDatatype: dataType,
	}
	r1, _, errDoc := procStartDocPrinter.Call(
		uintptr(handle),
		1,
		uintptr(unsafe.Pointer(&info)),
	)
	if r1 == 0 {
		return fmt.Errorf("mulai dokumen printer %q: %w", namaPrinter, errDoc)
	}
	defer procEndDocPrinter.Call(uintptr(handle))

	r1, _, errPage := procStartPage.Call(uintptr(handle))
	if r1 == 0 {
		return fmt.Errorf("mulai halaman printer %q: %w", namaPrinter, errPage)
	}
	defer procEndPage.Call(uintptr(handle))

	var tertulis uint32
	r1, _, errWrite := procWritePrinter.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&tertulis)),
	)
	if r1 == 0 {
		return fmt.Errorf("tulis data ke printer %q: %w", namaPrinter, errWrite)
	}
	if int(tertulis) != len(data) {
		return fmt.Errorf("data tercetak tidak lengkap ke %q: %d/%d byte", namaPrinter, tertulis, len(data))
	}
	return nil
}

// SimpanPratinjau menyimpan teks pratinjau nota/SPK ke file teks sebagai
// cadangan saat printer thermal tidak tersedia atau untuk pemeriksaan.
func SimpanPratinjau(pathFile, teks string) error {
	if strings.TrimSpace(pathFile) == "" {
		return errors.New("simpan pratinjau: path file kosong")
	}
	if err := os.WriteFile(pathFile, []byte(teks), 0o644); err != nil {
		return fmt.Errorf("simpan pratinjau ke %q: %w", pathFile, err)
	}
	return nil
}
