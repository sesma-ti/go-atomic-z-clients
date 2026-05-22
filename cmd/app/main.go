package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"syscall"

	"sesma.com/internal/io"
)

const (
	SOURCE_PATH = "storage/financial_data.csv"
	INDEX_PATH  = "storage/index.idx"
	RECORD_SIZE = 44
)

func main() {
	reqUUID := "6e2a861a-18bf-4c22-8945-832cfee04b49"

	idxOS, _ := os.Open(INDEX_PATH)
	defer idxOS.Close()
	idxFI, _ := idxOS.Stat()
	idx, _ := syscall.Mmap(
		int(idxOS.Fd()),
		0,
		int(idxFI.Size()),
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	defer syscall.Munmap(idx)

	srcOS, _ := os.Open(SOURCE_PATH)
	defer srcOS.Close()
	srcFI, _ := srcOS.Stat()
	src, _ := syscall.Mmap(
		int(srcOS.Fd()),
		0,
		int(srcFI.Size()),
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	defer syscall.Munmap(src)

	// last := len(idx) - RECORD_SIZE
	// fmt.Println("Último UUID en índice:", string(idx[last:last+36]))

	var foundOffset uint64
	found := false

	for i := 0; i < len(idx); i += RECORD_SIZE {
		uuidBytes := idx[i : i+36]
		if strings.TrimSpace(string(uuidBytes)) == reqUUID {
			foundOffset = binary.LittleEndian.Uint64(idx[i+36 : i+RECORD_SIZE])
			found = true
			break
		}
	}

	if !found {
		fmt.Println("UUID no encontrado")
		return
	}

	start := int(foundOffset)
	end := start
	for end < len(src) && src[end] != '\n' {
		end++
	}

	line := string(src[start:end])

	c := io.NewClientFromCSVLine(reqUUID, line)

	fmt.Println("Registro encontrado: ", c)
}
