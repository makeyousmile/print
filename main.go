package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	winspool              = syscall.NewLazyDLL("winspool.drv")
	procGetDefaultPrinter = winspool.NewProc("GetDefaultPrinterW")
	procOpenPrinter       = winspool.NewProc("OpenPrinterW")
	procClosePrinter      = winspool.NewProc("ClosePrinter")
	procStartDocPrinter   = winspool.NewProc("StartDocPrinterW")
	procEndDocPrinter     = winspool.NewProc("EndDocPrinter")
	procStartPagePrinter  = winspool.NewProc("StartPagePrinter")
	procEndPagePrinter    = winspool.NewProc("EndPagePrinter")
	procWritePrinter      = winspool.NewProc("WritePrinter")
)

type DOC_INFO_1 struct {
	pDocName    *uint16
	pOutputFile *uint16
	pDataType   *uint16
}

func getDefaultPrinterName() (string, error) {
	var needed uint32

	// Первый вызов: узнать размер буфера
	r1, _, e1 := procGetDefaultPrinter.Call(
		0,
		uintptr(unsafe.Pointer(&needed)),
	)
	if r1 == 0 {
		// ERROR_INSUFFICIENT_BUFFER здесь нормален
		if errno, ok := e1.(syscall.Errno); ok && errno != syscall.ERROR_INSUFFICIENT_BUFFER {
			return "", e1
		}
	}

	if needed == 0 {
		return "", fmt.Errorf("не удалось получить размер имени принтера")
	}

	buf := make([]uint16, needed)
	r1, _, e1 = procGetDefaultPrinter.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&needed)),
	)
	if r1 == 0 {
		return "", e1
	}

	// needed включает нулевой терминатор
	return syscall.UTF16ToString(buf), nil
}

func main() {
	file := "test.txt"
	if len(os.Args) > 1 {
		file = os.Args[1]
	}

	abs, err := filepath.Abs(file)
	if err != nil {
		fmt.Println("Ошибка пути:", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		os.Exit(1)
	}

	printerName, err := getDefaultPrinterName()
	if err != nil {
		fmt.Println("Ошибка получения принтера по умолчанию:", err)
		os.Exit(1)
	}

	pNamePtr, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		fmt.Println("Ошибка имени принтера:", err)
		os.Exit(1)
	}

	var hPrinter syscall.Handle
	r1, _, e1 := procOpenPrinter.Call(
		uintptr(unsafe.Pointer(pNamePtr)),
		uintptr(unsafe.Pointer(&hPrinter)),
		0, // PRINTER_DEFAULTS = nil
	)
	if r1 == 0 {
		fmt.Println("OpenPrinter failed:", e1)
		os.Exit(1)
	}
	defer procClosePrinter.Call(uintptr(hPrinter))

	docNamePtr, _ := syscall.UTF16PtrFromString("Go Raw Text Print Job")
	dataTypePtr, _ := syscall.UTF16PtrFromString("RAW")

	docInfo := DOC_INFO_1{
		pDocName:    docNamePtr,
		pOutputFile: nil,
		pDataType:   dataTypePtr,
	}

	jobID, _, e1 := procStartDocPrinter.Call(
		uintptr(hPrinter),
		1, // DOC_INFO_1
		uintptr(unsafe.Pointer(&docInfo)),
	)
	if jobID == 0 {
		fmt.Println("StartDocPrinter failed:", e1)
		os.Exit(1)
	}
	defer procEndDocPrinter.Call(uintptr(hPrinter))

	r1, _, e1 = procStartPagePrinter.Call(uintptr(hPrinter))
	if r1 == 0 {
		fmt.Println("StartPagePrinter failed:", e1)
		os.Exit(1)
	}
	defer procEndPagePrinter.Call(uintptr(hPrinter))

	var written uint32
	r1, _, e1 = procWritePrinter.Call(
		uintptr(hPrinter),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(uint32(len(data))),
		uintptr(unsafe.Pointer(&written)),
	)
	if r1 == 0 {
		fmt.Println("WritePrinter failed:", e1)
		os.Exit(1)
	}

	fmt.Printf("Отправлено на печать (%s), байт: %d\n", printerName, written)
}
