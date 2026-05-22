package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"strings"
	"sync"
)

const (
	SOURCE_PATH = "storage/financial_data.csv"
	INDEX_PATH  = "storage/index.idx"
	BATCH_SIZE  = 100_000
)

type Entry struct {
	UUID   [36]byte
	Offset int64
}

func main() {
	// Abrir CSV
	csvFile, err := os.Open(SOURCE_PATH)
	if err != nil {
		panic(err)
	}
	defer csvFile.Close()

	// Crear índice
	idxFile, err := os.Create(INDEX_PATH)
	if err != nil {
		panic(err)
	}
	defer idxFile.Close()

	// Canal para enviar batches al writer
	jobs := make(chan []Entry, 8)
	var wg sync.WaitGroup

	// --- Goroutine para escribir el índice ---
	var writerWg sync.WaitGroup
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()
		for batch := range jobs {
			for _, e := range batch {
				_, _ = idxFile.Write(e.UUID[:])
				_ = binary.Write(idxFile, binary.LittleEndian, e.Offset)
			}
		}
	}()

	// --- Leer CSV y enviar batches ---
	reader := bufio.NewReader(csvFile)
	var batch []Entry
	var offset int64

	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		// Crear Entry
		var e Entry
		comma := strings.IndexByte(line, ',')
		if comma == -1 {
			continue
		}
		copy(e.UUID[:], line[:comma])
		e.Offset = offset
		offset += int64(len(line))

		batch = append(batch, e)

		// Si llenamos el batch, enviarlo al canal
		if len(batch) >= BATCH_SIZE {
			sendBatch(batch, jobs, &wg)
			batch = batch[:0]
		}
	}

	// Último batch
	if len(batch) > 0 {
		sendBatch(batch, jobs, &wg)
	}

	// Esperar que todos los batches se envíen
	wg.Wait()
	close(jobs)

	// Esperar que writer termine
	writerWg.Wait()
}

// sendBatch envía un batch al canal usando goroutine segura
func sendBatch(batch []Entry, jobs chan []Entry, wg *sync.WaitGroup) {
	wg.Add(1)
	b := make([]Entry, len(batch))
	copy(b, batch)
	go func(entries []Entry) {
		defer wg.Done()
		jobs <- entries
	}(b)
}
