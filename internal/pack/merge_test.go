package pack_test

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"os"
	"path/filepath"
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

func TestRelocateGS2_Basic(t *testing.T) {
	rom := make([]byte, 1024)
	rom[0] = 0x7F
	copy(rom[0xA0:], []byte("TEST"))
	copy(rom[0xAC:], []byte("AGFE"))
	gba.FixChecksum(rom)

	ptrOffset := 0x100
	binary.LittleEndian.PutUint32(rom[ptrOffset:ptrOffset+4], 0x08000200)
	binary.LittleEndian.PutUint32(rom[ptrOffset+4:ptrOffset+8], 0x08000300)

	relocated, count, err := pack.RelocateGS2(rom)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 relocated pointers, got %d", count)
	}

	val := binary.LittleEndian.Uint32(relocated[ptrOffset : ptrOffset+4])
	if val != 0x09000200 {
		t.Errorf("expected relocated pointer 0x09000200, got 0x%08X", val)
	}
}

func TestRelocateGS2_LZ77(t *testing.T) {
	rom := make([]byte, 1024)
	rom[0] = 0x7F
	copy(rom[0xA0:], []byte("TEST"))
	copy(rom[0xAC:], []byte("AGFE"))
	gba.FixChecksum(rom)

	lzStart := 0x100
	rom[lzStart] = 0x10
	rom[lzStart+1] = 0x08
	rom[lzStart+2] = 0x00
	rom[lzStart+3] = 0x00
	rom[lzStart+4] = 0x00 // Flags
	binary.LittleEndian.PutUint32(rom[lzStart+5:lzStart+9], 0x08000080)
	rom[lzStart+9] = 0x11
	rom[lzStart+10] = 0x22
	rom[lzStart+11] = 0x33
	rom[lzStart+12] = 0x44

	relocated, count, err := pack.RelocateGS2(rom)
	if err != nil {
		t.Fatal(err)
	}
	val := binary.LittleEndian.Uint32(relocated[lzStart+5 : lzStart+9])
	if val != 0x08000080 {
		t.Errorf("pointer inside LZ77 block was relocated: got 0x%08X, want 0x08000080", val)
	}
	if count != 0 {
		t.Errorf("expected 0 relocated pointers, got %d", count)
	}
}

func TestRelocateGS2_AudioHeuristic(t *testing.T) {
	rom := make([]byte, 1024)
	rom[0] = 0x7F
	copy(rom[0xA0:], []byte("TEST"))
	copy(rom[0xAC:], []byte("AGFE"))
	gba.FixChecksum(rom)

	ptrOffset := 0x200
	binary.LittleEndian.PutUint32(rom[ptrOffset:ptrOffset+4], 0x080000C0)

	for k := ptrOffset - 32; k < ptrOffset+32; k++ {
		if k >= 0 && k < len(rom) && (k < ptrOffset || k >= ptrOffset+4) {
			rom[k] = byte(k % 5)
		}
	}

	relocated, count, err := pack.RelocateGS2(rom)
	if err != nil {
		t.Fatal(err)
	}
	val := binary.LittleEndian.Uint32(relocated[ptrOffset : ptrOffset+4])
	if val != 0x080000C0 {
		t.Errorf("pointer in audio-like area was relocated: got 0x%08X, want 0x080000C0", val)
	}
	if count != 0 {
		t.Errorf("expected 0 relocated pointers, got %d", count)
	}
}

func TestRelocateGS2_StructuralOverrule(t *testing.T) {
	rom := make([]byte, 1024)
	rom[0] = 0x7F
	copy(rom[0xA0:], []byte("TEST"))
	copy(rom[0xAC:], []byte("AGFE"))
	gba.FixChecksum(rom)

	ptrOffset := 0x200
	binary.LittleEndian.PutUint32(rom[ptrOffset:ptrOffset+4], 0x080000C0)

	rom[0x1FC] = 0x00
	rom[0x1FD] = 0x48

	for k := ptrOffset - 32; k < ptrOffset+32; k++ {
		if k >= 0 && k < len(rom) && (k < ptrOffset || k >= ptrOffset+4) && k != 0x1FC && k != 0x1FD {
			rom[k] = byte(k % 5)
		}
	}

	relocated, count, err := pack.RelocateGS2(rom)
	if err != nil {
		t.Fatal(err)
	}
	val := binary.LittleEndian.Uint32(relocated[ptrOffset : ptrOffset+4])
	if val != 0x090000C0 {
		t.Errorf("pointer with instruction load was not relocated: got 0x%08X, want 0x090000C0", val)
	}
	if count != 1 {
		t.Errorf("expected 1 relocated pointer, got %d", count)
	}
}

func TestPrintRelocatedHash(t *testing.T) {
	root := "../../"
	gs2Path := filepath.Join(root, "roms", "Golden Sun - The Lost Age (USA, Europe).gba")
	data, err := os.ReadFile(gs2Path)
	if err != nil {
		t.Skip("real GS2 ROM not found, skipping hash print test")
	}

	relocated, count, err := pack.RelocateGS2(data)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum(relocated)
	t.Logf("----- GS2 RELOCATED SHA1: %x -----", sum)
	t.Logf("----- Relocated Pointers Count: %d -----", count)
}
