package siteimage

import "encoding/binary"

// webpSize reads the canvas size from a WebP container. The standard library
// has no WebP decoder, so only the container and frame header are checked.
func webpSize(raw []byte) (width, height int, ok bool) {
	const headerLength = 30
	if len(raw) < headerLength || uint64(binary.LittleEndian.Uint32(raw[4:]))+8 > uint64(len(raw)) {
		return 0, 0, false
	}
	frame := raw[20:]
	switch string(raw[12:16]) {
	case "VP8 ":
		if frame[3] != 0x9d || frame[4] != 0x01 || frame[5] != 0x2a {
			return 0, 0, false
		}
		return int(binary.LittleEndian.Uint16(frame[6:]) & 0x3fff), int(binary.LittleEndian.Uint16(frame[8:]) & 0x3fff), true
	case "VP8L":
		if frame[0] != 0x2f {
			return 0, 0, false
		}
		bits := binary.LittleEndian.Uint32(frame[1:])
		return int(bits&0x3fff) + 1, int(bits>>14&0x3fff) + 1, true
	case "VP8X":
		return uint24(frame[4:]) + 1, uint24(frame[7:]) + 1, true
	default:
		return 0, 0, false
	}
}

func uint24(b []byte) int {
	return int(b[0]) | int(b[1])<<8 | int(b[2])<<16
}
