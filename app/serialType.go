package main

import "errors"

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
