package main

import "errors"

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
	if pos != int(headerSize) {
		return nil, errors.New("record header size mismatch")
	}

	bodyPos := int(headerSize)
	cols := make([][]byte, 0, len(serialTypes))

	for _, st := range serialTypes {
		size, err := serialTypeSize(st)
		if err != nil {
			return nil, err
		}
		if bodyPos < 0 || bodyPos+size > len(record) {
			return nil, errors.New("out of bound")
		}
		cols = append(cols, record[bodyPos:bodyPos+size])
		bodyPos += size
	}

	return cols, nil

}
