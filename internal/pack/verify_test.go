package pack_test

import (
	"testing"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/pack"
)

func TestVerifyStructureRejectsBadPadding(t *testing.T) {
	image := make([]byte, pack.CartSize)
	for i := range image {
		image[i] = pack.PaddingFill
	}
	image[pack.GS1MaxSize] = 0x00
	if err := pack.VerifyStructure(image); err == nil {
		t.Fatal("expected padding error")
	}
}

func TestVerifyStructureRejectsWrongSize(t *testing.T) {
	if err := pack.VerifyStructure([]byte{0}); err == nil {
		t.Fatal("expected size error")
	}
}

func TestCountROMPointersGS1(t *testing.T) {
	image := make([]byte, pack.CartSize)
	// Place a little-endian pointer to 0x09000000 in GS1 slot.
	image[pack.GS1Offset] = 0x00
	image[pack.GS1Offset+1] = 0x00
	image[pack.GS1Offset+2] = 0x00
	image[pack.GS1Offset+3] = 0x09
	n := pack.CountROMPointersGS1(image)
	if n < 1 {
		t.Fatalf("expected at least 1 pointer in GS2 range, got %d", n)
	}
}
