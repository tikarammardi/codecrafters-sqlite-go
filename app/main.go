package main

import (
	"bytes"
	"encoding/binary"
	"errors"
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
	/*
			b := data[0]
			value = uint64(b & 0x7f) //0x7f = 0111_1111 in binary (the lower 7 bits are 1, and bit 7 is 0)
			//0x80 = 1000_0000 in binary (only bit 7, the leftmost/most-significant bit, is 1).
			if b&0x80 == 0 { //b & 0x80 == 0 checks whether that top bit is 0 (stop) or 1 (keep reading).
				return value, 1
			}


		0x81 == 1000 0001 (The leading 1 means continue reading.)
		extract: 000 0001

		0x47 == 0100 0111 (The leading 0 means stop reading.)
		extract: 100 0111

		Concat 000 0001 + 100 0111
		    == 000 0001   100 0111
		    == 000 000   1100 0111
		    ==           1100 0111 (This is 199 in decimal.)

	*/

	for i, b := range data {
		if i == 8 {
			value = value<<8 | uint64(b)
			return value, i + 1
		}
		if i < 8 {

			value = (value << 7) | uint64(b&0x7f)
		}
		if b&0x80 == 0 { //b & 0x80 == 0 checks whether that top bit is 0 (stop) or 1 (keep reading).
			return value, i + 1
		}

	}
	return 0, 0

}

func serialTypeSize(serialType uint64) (int, error) {
	switch serialType {
	case 0, 8, 9:
		return 0, nil
	case 1, 2, 3, 4:
		return int(serialType), nil
	case 5:
		return 6, nil
	case 6, 7:
		return 8, nil
	case 10, 11:
		return 0, errors.New("reserved for internal use")
	}

	if serialType%2 == 0 {
		return int((serialType - 12) / 2), nil
	}

	if serialType%2 == 1 {
		return int((serialType - 13) / 2), nil
	}

	return 0, nil
}

func decodeRecord(record []byte) ([][]byte, error) {

	headerSize, headerBytesRead := decodeVarint(record)

	if headerBytesRead == 0 || headerSize == 0 || int(headerSize) > len(record) {
		return nil, errors.New("not enough record")
	}

	pos := headerBytesRead
	var serialTypes []uint64

	for pos < int(headerSize) {
		st, n := decodeVarint(record[pos:])
		if n == 0 {
			return nil, errors.New("error varint in header")
		}
		serialTypes = append(serialTypes, st)
		pos += n
	}

	bodyPos := int(headerSize)
	cols := make([][]byte, 0, len(serialTypes))

	for _, st := range serialTypes {
		size, err := serialTypeSize(st)
		if err != nil {
			return nil, errors.New("serial error")
		}
		if bodyPos < 0 || bodyPos+size > len(record) {
			return nil, errors.New("out of bound")
		}
		cols = append(cols, record[bodyPos:bodyPos+size])
		bodyPos += size
	}

	return cols, nil

}
