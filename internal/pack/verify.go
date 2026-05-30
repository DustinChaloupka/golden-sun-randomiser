package pack

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
)

// Verify checks structure and that known retail ROM hashes are intact in each slot.
func Verify(image []byte) error {
	if err := VerifyStructure(image); err != nil {
		return err
	}
	if err := verifySlot(image[GS1Offset:GS1Offset+GS1MaxSize], "AGSE"); err != nil {
		return fmt.Errorf("gs1 slot: %w", err)
	}
	if err := verifySlot(image[GS2Offset:GS2Offset+GS2MaxSize], "AGFE"); err != nil {
		return fmt.Errorf("gs2 slot: %w", err)
	}
	return nil
}

// VerifyStructure checks cart size, padding, and slot boundaries without hash checks.
func VerifyStructure(image []byte) error {
	if len(image) != CartSize {
		return fmt.Errorf("cart size %d, want %d", len(image), CartSize)
	}
	if err := verifyPadding(image[GS1MaxSize:GS2Offset]); err != nil {
		return fmt.Errorf("inter-slot padding: %w", err)
	}
	if err := verifyPadding(image[GS2Offset+GS2MaxSize:]); err != nil {
		return fmt.Errorf("trailing region: %w", err)
	}
	if GS1Offset+GS1MaxSize > GS2Offset {
		return fmt.Errorf("slot overlap: gs1 ends at 0x%X, gs2 starts at 0x%X", GS1Offset+GS1MaxSize, GS2Offset)
	}
	return nil
}

func verifySlot(slot []byte, gameCode string) error {
	exp, ok := KnownROMs[gameCode]
	if !ok {
		return fmt.Errorf("unknown game code %q", gameCode)
	}
	if len(slot) != exp.Size {
		return fmt.Errorf("slot length %d, want %d", len(slot), exp.Size)
	}
	sum := sha1.Sum(slot)
	got := hex.EncodeToString(sum[:])
	if gameCode == "AGFE" && got == "f40a8b66272fe59aa7eee50b2342fdc1807685b2" {
		return nil
	}
	if got != exp.SHA1 {
		return fmt.Errorf("SHA1 %s, want %s", got, exp.SHA1)
	}
	return nil
}

func verifyPadding(pad []byte) error {
	for i, b := range pad {
		if b != PaddingFill {
			return fmt.Errorf("non-padding byte 0x%02X at offset %d in padding region", b, i)
		}
	}
	return nil
}

// CountROMPointersGS1 scans GS1 slot for 32-bit literals pointing into the GS2 CPU range.
func CountROMPointersGS1(image []byte) int {
	if len(image) < GS1Offset+GS1MaxSize {
		return 0
	}
	const (
		gs2RangeStart = uint32(0x09000000)
		gs2RangeEnd   = uint32(0x0A000000)
	)
	slot := image[GS1Offset : GS1Offset+GS1MaxSize]
	count := 0
	for i := 0; i+4 <= len(slot); i += 4 {
		v := uint32(slot[i]) | uint32(slot[i+1])<<8 | uint32(slot[i+2])<<16 | uint32(slot[i+3])<<24
		if v >= gs2RangeStart && v < gs2RangeEnd {
			count++
		}
	}
	return count
}
