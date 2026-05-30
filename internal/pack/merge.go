package pack

import (
	"fmt"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/gba"
)

// Merge combines GS1 and GS2 ROM images into a 32MB dual-slot cartridge image.
func Merge(gs1, gs2 []byte) ([]byte, Manifest, error) {
	if err := validateInputROM(gs1, "AGSE", GS1MaxSize); err != nil {
		return nil, Manifest{}, fmt.Errorf("gs1: %w", err)
	}
	if err := validateInputROM(gs2, "AGFE", GS2MaxSize); err != nil {
		return nil, Manifest{}, fmt.Errorf("gs2: %w", err)
	}

	relocatedGS2, _, err := RelocateGS2(gs2)
	if err != nil {
		return nil, Manifest{}, fmt.Errorf("relocate gs2: %w", err)
	}

	image := make([]byte, CartSize)
	for i := range image {
		image[i] = PaddingFill
	}
	copy(image[GS1Offset:], gs1)
	copy(image[GS2Offset:], relocatedGS2)

	manifest := BuildManifest(image)
	if err := VerifyStructure(image); err != nil {
		return nil, Manifest{}, err
	}
	return image, manifest, nil
}

func validateInputROM(rom []byte, wantGame string, wantSize int) error {
	if len(rom) != wantSize {
		return fmt.Errorf("unexpected size %d, want %d", len(rom), wantSize)
	}
	h, err := gba.ParseHeader(rom)
	if err != nil {
		return err
	}
	if h.GameCode != wantGame {
		return fmt.Errorf("game code %q, want %q", h.GameCode, wantGame)
	}
	return gba.ValidateChecksum(rom)
}
