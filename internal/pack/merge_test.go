package pack_test

import (
	"bytes"
	"testing"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/gba"
	"github.com/DustinChaloupka/golden-sun-randomiser/internal/pack"
)

func TestMergeSyntheticROMs(t *testing.T) {
	gs1 := makeSyntheticROM(t, "Golden_Sun_A", "AGSE", pack.GS1MaxSize, 0x11)
	gs2 := makeSyntheticROM(t, "GOLDEN_SUN_B", "AGFE", pack.GS2MaxSize, 0x22)

	image, manifest, err := pack.Merge(gs1, gs2)
	if err != nil {
		t.Fatal(err)
	}
	if len(image) != pack.CartSize {
		t.Fatalf("image size %d, want %d", len(image), pack.CartSize)
	}
	if !bytes.Equal(image[pack.GS1Offset:pack.GS1Offset+pack.GS1MaxSize], gs1) {
		t.Error("gs1 slot mismatch")
	}
	if !bytes.Equal(image[pack.GS2Offset:pack.GS2Offset+pack.GS2MaxSize], gs2) {
		t.Error("gs2 slot mismatch")
	}
	for i := pack.GS1MaxSize; i < pack.GS2Offset; i++ {
		if image[i] != pack.PaddingFill {
			t.Fatalf("padding at 0x%X = 0x%02X, want 0xFF", i, image[i])
		}
	}
	if len(manifest.Regions) != 3 {
		t.Fatalf("regions = %d, want 3", len(manifest.Regions))
	}
}

func TestMergeRejectsWrongSize(t *testing.T) {
	gs1 := makeSyntheticROM(t, "Golden_Sun_A", "AGSE", pack.GS1MaxSize, 0x11)
	gs2 := makeSyntheticROM(t, "GOLDEN_SUN_B", "AGFE", pack.GS2MaxSize, 0x22)
	_, _, err := pack.Merge(gs1[:100], gs2)
	if err == nil {
		t.Fatal("expected error for short gs1")
	}
}

func TestMergeRejectsWrongGameCode(t *testing.T) {
	gs1 := makeSyntheticROM(t, "Golden_Sun_A", "XXXX", pack.GS1MaxSize, 0x11)
	gs2 := makeSyntheticROM(t, "GOLDEN_SUN_B", "AGFE", pack.GS2MaxSize, 0x22)
	_, _, err := pack.Merge(gs1, gs2)
	if err == nil {
		t.Fatal("expected error for wrong game code")
	}
}

func makeSyntheticROM(t *testing.T, title, game string, size int, fill byte) []byte {
	t.Helper()
	rom := make([]byte, size)
	for i := range rom {
		rom[i] = fill
	}
	if len(title) > 12 {
		title = title[:12]
	}
	copy(rom[0xA0:], []byte(title))
	copy(rom[0xAC:], []byte(game))
	rom[0] = 0x7F // GBA opcode area stub
	if err := gba.FixChecksum(rom); err != nil {
		t.Fatal(err)
	}
	return rom
}
