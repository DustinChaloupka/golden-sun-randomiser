package gba_test

import (
	"testing"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/gba"
)

func TestParseHeader(t *testing.T) {
	rom := makeFakeROM(t, "Golden_Sun_A", "AGSE")
	h, err := gba.ParseHeader(rom)
	if err != nil {
		t.Fatal(err)
	}
	if h.Title != "Golden_Sun_A" {
		t.Errorf("title = %q, want Golden_Sun_A", h.Title)
	}
	if h.GameCode != "AGSE" {
		t.Errorf("game code = %q, want AGSE", h.GameCode)
	}
}

func TestValidateChecksum(t *testing.T) {
	rom := makeFakeROM(t, "TEST", "ABCD")
	if err := gba.ValidateChecksum(rom); err != nil {
		t.Fatal(err)
	}
	rom[0xA0] ^= 0xFF
	if err := gba.ValidateChecksum(rom); err == nil {
		t.Fatal("expected checksum error after mutation")
	}
}

func TestFixChecksum(t *testing.T) {
	rom := make([]byte, 0xC0)
	copy(rom[0xA0:], []byte("Golden_Sun_A"))
	copy(rom[0xAC:], []byte("AGSE"))
	rom[0xA0] ^= 0x01
	if err := gba.FixChecksum(rom); err != nil {
		t.Fatal(err)
	}
	if err := gba.ValidateChecksum(rom); err != nil {
		t.Fatal(err)
	}
}

func TestParseHeaderTooSmall(t *testing.T) {
	_, err := gba.ParseHeader([]byte{0})
	if err != gba.ErrROMTooSmall {
		t.Fatalf("got %v, want ErrROMTooSmall", err)
	}
}

func makeFakeROM(t *testing.T, title, game string) []byte {
	t.Helper()
	rom := make([]byte, 0xC0)
	if len(title) > 12 {
		title = title[:12]
	}
	copy(rom[0xA0:], []byte(title))
	copy(rom[0xAC:], []byte(game))
	if err := gba.FixChecksum(rom); err != nil {
		t.Fatal(err)
	}
	return rom
}
