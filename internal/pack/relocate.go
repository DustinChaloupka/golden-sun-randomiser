package pack

import (
	"encoding/binary"
)

// RelocateGS2 scans a raw GS2 ROM for 32-bit little-endian absolute pointers
// matching 0x08XXXXXX (where XXXXXX < len(gs2)) and changes their high byte from 0x08 to 0x09.
// It returns the relocated ROM bytes and the count of relocated pointers.
func RelocateGS2(gs2 []byte) ([]byte, int, error) {
	rom := make([]byte, len(gs2))
	copy(rom, gs2)

	// Step 1: Scan and mark LZ77 compressed blocks (which represent compressed graphics/tiles)
	// so that we can skip scanning pointers within them.
	isLZ77 := make([]bool, len(rom))
	for start := 0; start < len(rom); {
		if start+4 <= len(rom) && rom[start] == 0x10 {
			if compLen, ok := simulateLZ77(rom, start); ok {
				for k := start; k < start+compLen && k < len(rom); k++ {
					isLZ77[k] = true
				}
				start += compLen
				continue
			}
		}
		start++
	}

	// Step 2: Scan for 32-bit little-endian pointers on 4-byte boundaries.
	count := 0
	for i := 0; i+4 <= len(rom); i += 4 {
		if isLZ77[i] {
			continue
		}

		// Read pointer candidate from the original unmodified ROM data
		v := binary.LittleEndian.Uint32(gs2[i : i+4])
		// Check if it matches 0x08XXXXXX where XXXXXX is inside ROM bounds
		if v >= 0x08000000 && v < 0x08000000+uint32(len(gs2)) {
			offset := v - 0x08000000
			if offset < 0xC0 { // skip GBA header
				continue
			}

			// Heuristic: Check if the destination offset target is not in a padding region of 0xFF
			if offset+4 <= uint32(len(gs2)) {
				if gs2[offset] == 0xFF && gs2[offset+1] == 0xFF && gs2[offset+2] == 0xFF && gs2[offset+3] == 0xFF {
					continue
				}
			}

			// Heuristic: Check structure around the pointer (using original gs2)
			isTable := (i >= 4 && isValidPointerBasic(gs2, i-4)) || (i+8 <= len(gs2) && isValidPointerBasic(gs2, i+4))
			isLoaded := isThumbLoaded(gs2, i) || isARMLoaded(gs2, i)

			if !isTable && !isLoaded {
				// If it's isolated and not structurally referenced, check if we are in a smooth
				// data section (audio PCM samples, sprite tile graphic bytes) using mean difference.
				if isAudioOrTileSection(gs2, i) {
					continue
				}
			}

			// Relocate the pointer: 0x08XXXXXX -> 0x09XXXXXX (write to the output slice)
			newV := v + 0x01000000
			binary.LittleEndian.PutUint32(rom[i:i+4], newV)
			count++
		}
	}

	return rom, count, nil
}

// simulateLZ77 walks a potential LZ77 compressed stream to determine if it is valid.
// It returns the compressed size and true if it successfully decompresses.
func simulateLZ77(data []byte, start int) (int, bool) {
	if start+4 > len(data) {
		return 0, false
	}
	if data[start] != 0x10 {
		return 0, false
	}
	decompSize := int(data[start+1]) | int(data[start+2])<<8 | int(data[start+3])<<16
	if decompSize <= 0 || decompSize > 1024*1024 { // limit to 1MB decompressed size for GBA
		return 0, false
	}

	src := start + 4
	destCount := 0

	for destCount < decompSize {
		if src >= len(data) {
			return 0, false
		}
		flags := data[src]
		src++

		for bit := 7; bit >= 0 && destCount < decompSize; bit-- {
			isCompressed := (flags & (1 << bit)) != 0
			if !isCompressed {
				if src >= len(data) {
					return 0, false
				}
				src++
				destCount++
			} else {
				if src+1 >= len(data) {
					return 0, false
				}
				b1 := data[src]
				b2 := data[src+1]
				src += 2

				length := int(b1>>4) + 3
				offset := (int(b1&0x0F) << 8) | int(b2)
				offset++

				if offset > destCount {
					return 0, false
				}
				destCount += length
			}
		}
	}

	compressedLen := src - start
	if compressedLen <= 4 {
		return 0, false
	}
	return compressedLen, true
}

func isValidPointerBasic(rom []byte, i int) bool {
	if i < 0 || i+4 > len(rom) {
		return false
	}
	v := binary.LittleEndian.Uint32(rom[i : i+4])
	if v < 0x08000000 || v >= 0x08000000+uint32(len(rom)) {
		return false
	}
	offset := v - 0x08000000
	if offset < 0xC0 {
		return false
	}
	return true
}

// isThumbLoaded checks if the pointer at ptrOffset is loaded by a Thumb PC-relative LDR instruction.
func isThumbLoaded(rom []byte, ptrOffset int) bool {
	// Search backwards up to 1024 bytes (Thumb load range)
	for instOffset := ptrOffset - 2; instOffset >= ptrOffset-1024 && instOffset >= 0; instOffset -= 2 {
		pc := uint32(instOffset &^ 2) + 4
		if uint32(ptrOffset) < pc {
			continue
		}
		diff := uint32(ptrOffset) - pc
		if diff%4 != 0 {
			continue
		}
		imm := diff / 4
		if imm > 255 {
			continue
		}
		lowByte := rom[instOffset]
		highByte := rom[instOffset+1]
		// LDR rX, [pc, #offset] -> highByte is 0x48 | rrr (rrr = 0..7), lowByte is imm
		if int(lowByte) == int(imm) && (highByte >= 0x48 && highByte <= 0x4F) {
			return true
		}
	}
	return false
}

// isARMLoaded checks if the pointer at ptrOffset is loaded by an ARM PC-relative LDR instruction.
func isARMLoaded(rom []byte, ptrOffset int) bool {
	if ptrOffset%4 != 0 {
		return false
	}
	// Search backwards up to 4096 bytes (ARM load range)
	for instOffset := ptrOffset - 4; instOffset >= ptrOffset-4096 && instOffset >= 0; instOffset -= 4 {
		pc := uint32(instOffset) + 8
		if uint32(ptrOffset) >= pc {
			diff := uint32(ptrOffset) - pc
			if diff < 4096 {
				b0 := rom[instOffset]
				b1 := rom[instOffset+1]
				b2 := rom[instOffset+2]
				b3 := rom[instOffset+3]
				if b2 == 0x9F && b3 == 0xE5 {
					imm := uint32(b0) | uint32(b1&0x0F)<<8
					if imm == diff {
						return true
					}
				}
			}
		} else {
			diff := pc - uint32(ptrOffset)
			if diff < 4096 {
				b0 := rom[instOffset]
				b1 := rom[instOffset+1]
				b2 := rom[instOffset+2]
				b3 := rom[instOffset+3]
				if b2 == 0x1F && b3 == 0xE5 {
					imm := uint32(b0) | uint32(b1&0x0F)<<8
					if imm == diff {
						return true
					}
				}
			}
		}
	}
	return false
}

// isAudioOrTileSection computes mean absolute differences to spot audio/graphics data.
func isAudioOrTileSection(rom []byte, ptrOffset int) bool {
	start := ptrOffset - 32
	end := ptrOffset + 32
	if start < 0 {
		start = 0
	}
	if end > len(rom) {
		end = len(rom)
	}
	if end-start <= 4 {
		return false
	}

	diffSum := 0
	for k := start + 1; k < end; k++ {
		diff := int(rom[k]) - int(rom[k-1])
		if diff < 0 {
			diff = -diff
		}
		diffSum += diff
	}

	meanDiff := float64(diffSum) / float64(end-start-1)
	return meanDiff < 12.0
}
