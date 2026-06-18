package gaxis

import "errors"

var errInvalidColorSpec = errors.New("invalid color spec")

func parseHexByte(s string) (uint8, error) {
	if len(s) != 2 {
		return 0, errInvalidColorSpec
	}
	hi := hexVal(s[0])
	lo := hexVal(s[1])
	if hi < 0 || lo < 0 {
		return 0, errInvalidColorSpec
	}
	return uint8(hi<<4 | lo), nil
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}
