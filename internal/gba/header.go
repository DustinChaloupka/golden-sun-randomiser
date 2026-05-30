package gba

import (
	"errors"
	"fmt"
)

const (
	headerTitleOffset = 0xA0
	headerGameOffset  = 0xAC
	headerCompOffset  = 0xBD
	headerMinSize     = 0xC0
)

var (
	ErrROMTooSmall      = errors.New("gba: ROM too small for header")
	ErrInvalidChecksum  = errors.New("gba: invalid header complement check")
)

// Header holds fields read from the GBA cartridge header.
type Header struct {
	Title    string
	GameCode string
}

// ParseHeader reads title and game code from a ROM image.
func ParseHeader(rom []byte) (Header, error) {
	if len(rom) < headerMinSize {
		return Header{}, ErrROMTooSmall
	}
	title := string(rom[headerTitleOffset : headerTitleOffset+12])
	game := string(rom[headerGameOffset : headerGameOffset+4])
	return Header{Title: trimNull(title), GameCode: game}, nil
}

// ValidateChecksum verifies the complement check byte at 0xBD.
func ValidateChecksum(rom []byte) error {
	if len(rom) < headerMinSize {
		return ErrROMTooSmall
	}
	var sum int
	for i := 0xA0; i <= 0xBC; i++ {
		sum += int(rom[i])
	}
	sum = (-sum - 0x19) & 0xFF
	if int(rom[headerCompOffset]) != sum {
		return fmt.Errorf("%w: expected 0x%02X, got 0x%02X", ErrInvalidChecksum, sum, rom[headerCompOffset])
	}
	return nil
}

// FixChecksum recomputes and writes the complement check byte.
func FixChecksum(rom []byte) error {
	if len(rom) < headerMinSize {
		return ErrROMTooSmall
	}
	var sum int
	for i := 0xA0; i <= 0xBC; i++ {
		sum += int(rom[i])
	}
	rom[headerCompOffset] = byte((-sum - 0x19) & 0xFF)
	return nil
}

func trimNull(s string) string {
	for i, c := range s {
		if c == 0 {
			return s[:i]
		}
	}
	return s
}
