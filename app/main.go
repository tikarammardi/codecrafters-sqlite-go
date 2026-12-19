package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	// Available if you need it!
	// "github.com/xwb1989/sqlparser"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	databaseFilePath := os.Args[1]
	command := os.Args[2]

	switch command {
	case ".dbinfo":
		databaseFile, err := os.Open(databaseFilePath)
		if err != nil {
			log.Fatal(err)
		}

		header := make([]byte, 105)

		_, err = databaseFile.Read(header)
		if err != nil {
			log.Fatal(err)
		}

		var pageSize uint16
		if err := binary.Read(bytes.NewReader(header[16:18]), binary.BigEndian, &pageSize); err != nil {
			fmt.Println("Failed to read integer:", err)
			return
		}
		// You can use print statements as follows for debugging, they'll be visible when running tests.
		fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

		// TODO: Uncomment the code below to pass the first stage
		fmt.Printf("database page size: %v", pageSize)
		tables := binary.BigEndian.Uint16(header[103:105])
		fmt.Printf("\nnumber of tables: %v", tables)
	case ".tables":

		databaseFile, err := os.Open(databaseFilePath)
		if err != nil {
			log.Fatal(err)
		}
		defer databaseFile.Close()
		header := make([]byte, 100)

		_, err = databaseFile.Read(header)
		if err != nil {
			log.Fatal(err)
		}
		_, err = databaseFile.Seek(0, 0)
		if err != nil {
			return
		}

		pageSize := int(binary.BigEndian.Uint16(header[16:18]))
		page := make([]byte, pageSize)
		if _, err := io.ReadFull(databaseFile, page); err != nil {
			log.Fatal(err)
		}

		cellCount := binary.BigEndian.Uint16(page[103:105])
		var tables []string
		for i := 0; i < int(cellCount); i++ {
			ptrPos := 108 + i*2 // 	(100 + 8-byte leaf header + i*2).
			cellOffSet := binary.BigEndian.Uint16(page[ptrPos : ptrPos+2])

			cell := page[cellOffSet:]

			payloadSize, n1 := decodeVarint(cell)

			_, n2 := decodeVarint(cell[n1:])

			recordStart := n1 + n2

			record := cell[recordStart : recordStart+int(payloadSize)]

			cols, err := decodeRecord(record)
			if err != nil {
				log.Fatal(err)
			}

			if len(cols) >= 3 && string(cols[0]) == "table" {
				tables = append(tables, string(cols[2]))
			}
		}

		tables = excludeTable(tables, "sqlite_sequence")

		fmt.Println(strings.Join(tables, " "))

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}
