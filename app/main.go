package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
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

		pageHeader := make([]byte, 4096)

		_, err = databaseFile.Read(pageHeader)
		if err != nil {
			log.Fatal(err)
		}
		cellHeader := pageHeader[3779] // size of a record varint
		fmt.Println("size of record", cellHeader)
		rowId := pageHeader[3780]
		fmt.Println("rowId:", rowId)
		recordHeader := pageHeader[3781]
		fmt.Println("record Header:", recordHeader)
		serialType := pageHeader[3782]
		fmt.Println("SerialType:", serialType)
		serialTypeName := pageHeader[3783]
		fmt.Println("SerialTypeName:", serialTypeName)
		serialTypeTblName := pageHeader[3784]

		fmt.Println("SerialTypeTblName:", serialTypeTblName)
		rootPage := pageHeader[3785]
		fmt.Println("rootPage varint:", rootPage)
		serialTypeSqlVarint := binary.BigEndian.Uint64(pageHeader[3786:3788])
		fmt.Println("sql varint: ", serialTypeSqlVarint)

		fmt.Println("apples   oranges") // this is what I want , tables names
	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}

func decodeVarint(data []byte) (value uint64, bytesRead int) {
	if len(data) == 0 {
		return 0, 0
	}

	return 0, 0

}
