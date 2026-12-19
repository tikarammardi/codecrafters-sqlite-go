package main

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
