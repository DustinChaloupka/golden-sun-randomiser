package pack

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSaveHeader_SerializeAndParse(t *testing.T) {
	var h SaveHeader
	copy(h.Magic[:], HeaderMagic)
	h.Slot = 2
	h.Checksum = 0x1234
	h.Priority = 0x5678
	copy(h.Unused[:], []byte{0xAA, 0xBB, 0xCC, 0xDD})

	buf := make([]byte, 16)
	h.Serialize(buf)

	parsed, err := ParseHeader(buf)
	if err != nil {
		t.Fatalf("ParseHeader failed: %v", err)
	}

	if string(parsed.Magic[:]) != HeaderMagic {
		t.Errorf("magic got %q, want %q", string(parsed.Magic[:]), HeaderMagic)
	}
	if parsed.Slot != 2 {
		t.Errorf("slot got %d, want 2", parsed.Slot)
	}
	if parsed.Checksum != 0x1234 {
		t.Errorf("checksum got 0x%04X, want 0x1234", parsed.Checksum)
	}
	if parsed.Priority != 0x5678 {
		t.Errorf("priority got 0x%04X, want 0x5678", parsed.Priority)
	}
	if !bytes.Equal(parsed.Unused[:], []byte{0xAA, 0xBB, 0xCC, 0xDD}) {
		t.Errorf("unused got %v, want [170 187 204 221]", parsed.Unused)
	}
}

func TestFindActiveSlotGS1_Priority(t *testing.T) {
	saveData := make([]byte, SaveSize)

	// Write slot 1 save in section 3 with priority 100
	payload3 := make([]byte, GS1PayloadSize)
	payload3[0] = 0x99
	copy(payload3[100:105], []byte("hello"))
	cs3 := CalculateChecksum(payload3)
	h3 := SaveHeader{Slot: 1, Checksum: cs3, Priority: 100}
	copy(h3.Magic[:], HeaderMagic)
	h3.Serialize(saveData[3*SectionSize : 3*SectionSize+16])
	copy(saveData[3*SectionSize+16:4*SectionSize], payload3)

	// Write slot 1 save in section 7 with priority 120 (newer)
	payload7 := make([]byte, GS1PayloadSize)
	payload7[0] = 0xAA
	copy(payload7[100:105], []byte("world"))
	cs7 := CalculateChecksum(payload7)
	h7 := SaveHeader{Slot: 1, Checksum: cs7, Priority: 120}
	copy(h7.Magic[:], HeaderMagic)
	h7.Serialize(saveData[7*SectionSize : 7*SectionSize+16])
	copy(saveData[7*SectionSize+16:8*SectionSize], payload7)

	// Write slot 1 save in section 9 with priority 10 (older)
	payload9 := make([]byte, GS1PayloadSize)
	payload9[0] = 0x55
	cs9 := CalculateChecksum(payload9)
	h9 := SaveHeader{Slot: 1, Checksum: cs9, Priority: 10}
	copy(h9.Magic[:], HeaderMagic)
	h9.Serialize(saveData[9*SectionSize : 9*SectionSize+16])
	copy(saveData[9*SectionSize+16:10*SectionSize], payload9)

	// Search for active slot 1
	gotPayload, gotIdx, gotPriority, err := FindActiveSlotGS1(saveData, 1)
	if err != nil {
		t.Fatalf("FindActiveSlotGS1 failed: %v", err)
	}

	if gotIdx != 7 {
		t.Errorf("got index %d, want 7", gotIdx)
	}
	if gotPriority != 120 {
		t.Errorf("got priority %d, want 120", gotPriority)
	}
	if gotPayload[0] != 0xAA || string(gotPayload[100:105]) != "world" {
		t.Errorf("returned payload mismatch")
	}
}

func TestFindActiveSlotGS2_WraparoundSections(t *testing.T) {
	saveData := make([]byte, SaveSize)

	// Write slot 0 save starting in section 14 (should wrap to section 15, then section 0 of GS2 region)
	// That means section indexes in GS2 region: 14, 15, 0
	targetSec := 14
	targetOff := GS2RegionOffset + targetSec*SectionSize

	payload := make([]byte, GS2PayloadSize)
	payload[0] = 0x11
	payload[GS1PayloadSize] = 0x22
	payload[GS1PayloadSize+SectionSize] = 0x33
	cs := CalculateChecksum(payload)

	h := SaveHeader{Slot: 0, Checksum: cs, Priority: 50}
	copy(h.Magic[:], HeaderMagic)

	// Write header + part 1 to section 14
	h.Serialize(saveData[targetOff : targetOff+16])
	copy(saveData[targetOff+16:targetOff+SectionSize], payload[0:GS1PayloadSize])

	// Part 2 goes to section 15
	sec1Off := GS2RegionOffset + 15*SectionSize
	copy(saveData[sec1Off:sec1Off+SectionSize], payload[GS1PayloadSize:GS1PayloadSize+SectionSize])

	// Part 3 wraps modulo 16 to section 0
	sec2Off := GS2RegionOffset + 0*SectionSize
	copy(saveData[sec2Off:sec2Off+SectionSize], payload[GS1PayloadSize+SectionSize:GS2PayloadSize])

	// Find slot
	gotPayload, gotIdx, gotPriority, err := FindActiveSlotGS2(saveData, 0)
	if err != nil {
		t.Fatalf("FindActiveSlotGS2 failed: %v", err)
	}

	if gotIdx != 14 {
		t.Errorf("got index %d, want 14", gotIdx)
	}
	if gotPriority != 50 {
		t.Errorf("got priority %d, want 50", gotPriority)
	}
	if gotPayload[0] != 0x11 || gotPayload[GS1PayloadSize] != 0x22 || gotPayload[GS1PayloadSize+SectionSize] != 0x33 {
		t.Errorf("returned payload mismatch")
	}
}

func TestSyncSave_FullWorkflow(t *testing.T) {
	saveData := make([]byte, SaveSize)

	// 1. Prepare a GS1 slot 0 save state
	gs1Payload := make([]byte, GS1PayloadSize)
	// Setup character Isaac (index 0 at PCOffset 0x520)
	isaacStart := PCOffset
	copy(gs1Payload[isaacStart:isaacStart+6], []byte("Isaac\x00"))
	gs1Payload[isaacStart+0xF] = 28 // Level 28
	binary.LittleEndian.PutUint32(gs1Payload[isaacStart+0x124:isaacStart+0x128], 150000) // Exp 150,000

	// Set some items
	gs1Payload[isaacStart+0xD8] = 0x01 // Item 1 (e.g. Long Sword)
	gs1Payload[isaacStart+0xD9] = 0x02 // Equipped

	// Set collected Djinn in Isaac's character block:
	// Let's set Flint (Venus Djinn 0) -> offset 0xF8 -> value 1 (Set)
	gs1Payload[isaacStart+0xF8] = 1
	// Let's set Sleet (Mercury Djinn 1) -> offset 0xF8 + 8 + 1 = 0x101 -> value 2 (Standby)
	gs1Payload[isaacStart+0xF8+8+1] = 2

	// Setup Coins (4 bytes at offset 0x14)
	binary.LittleEndian.PutUint32(gs1Payload[0x14:0x18], 98765)
	// Setup Play Time (4 bytes at offset 0x10)
	binary.LittleEndian.PutUint32(gs1Payload[0x10:0x14], 360000) // 100 hours

	// Write GS1 slot 0
	err := WriteSlotGS1(saveData, 0, gs1Payload, 10)
	if err != nil {
		t.Fatalf("WriteSlotGS1 failed: %v", err)
	}

	// 2. Perform synchronization
	err = SyncSave(saveData, 0, 0)
	if err != nil {
		t.Fatalf("SyncSave failed: %v", err)
	}

	// 3. Verify the synchronized GS2 slot 0 state
	gs2Payload, gotIdx, gotPriority, err := FindActiveSlotGS2(saveData, 0)
	if err != nil {
		t.Fatalf("FindActiveSlotGS2 failed: %v", err)
	}

	if gotIdx != 0 {
		t.Errorf("got GS2 index %d, want 0", gotIdx)
	}
	if gotPriority != 1 { // Should be initialized with priority 1
		t.Errorf("got GS2 priority %d, want 1", gotPriority)
	}

	// Verify Felix defaults are intact
	if string(gs2Payload[0xA50:0xA56]) != "Felix\x00" {
		t.Errorf("Felix name missing or corrupted")
	}

	// Verify Isaac was copied successfully
	if string(gs2Payload[isaacStart:isaacStart+6]) != "Isaac\x00" {
		t.Errorf("Isaac name mismatch: got %q", string(gs2Payload[isaacStart:isaacStart+6]))
	}
	if gs2Payload[isaacStart+0xF] != 28 {
		t.Errorf("Isaac level mismatch: got %d, want 28", gs2Payload[isaacStart+0xF])
	}
	if binary.LittleEndian.Uint32(gs2Payload[isaacStart+0x124:isaacStart+0x128]) != 150000 {
		t.Errorf("Isaac exp mismatch")
	}

	// Verify Coins mapped to Isaac's party coins offset 0x4CC
	gotCoins := binary.LittleEndian.Uint32(gs2Payload[0x4CC:0x4D0])
	if gotCoins != 98765 {
		t.Errorf("coins got %d, want 98765", gotCoins)
	}

	// Verify Play Time mapped to offset 0x10
	gotPlayTime := binary.LittleEndian.Uint32(gs2Payload[0x10:0x14])
	if gotPlayTime != 360000 {
		t.Errorf("play time got %d, want 360000", gotPlayTime)
	}

	// Verify Link / Password flags set in storybook (44, 45, 47)
	if !GetFlag(gs2Payload, 44) || !GetFlag(gs2Payload, 45) || !GetFlag(gs2Payload, 47) {
		t.Errorf("GBA Link/Password flags not set correctly")
	}

	// Verify collected GS1 Djinn flags mapped correctly to 0x800 - 0x81B
	// Flint (Venus Djinn 0) -> flag 0x800 (should be true)
	if !GetFlag(gs2Payload, 0x800) {
		t.Errorf("Flint (flag 0x800) not set")
	}
	// Sleet (Mercury Djinn 1) -> flag 0x807 + 1 = 0x808 (should be true)
	if !GetFlag(gs2Payload, 0x808) {
		t.Errorf("Sleet (flag 0x808) not set")
	}
	// Granite (Venus Djinn 1) -> flag 0x801 (should be false)
	if GetFlag(gs2Payload, 0x801) {
		t.Errorf("Granite (flag 0x801) should not be set")
	}

	// Verify Six event flags (0x820 - 0x825) are all set to true
	for i := 0; i < 6; i++ {
		if !GetFlag(gs2Payload, 0x820+i) {
			t.Errorf("GS1 transfer event flag 0x%03X not set", 0x820+i)
		}
	}

	// Verify internal checksum
	expectedInternalCS := CalculateInternalChecksumGS2(gs2Payload)
	gotInternalCS := binary.LittleEndian.Uint16(gs2Payload[0x2C:0x2E])
	if gotInternalCS != expectedInternalCS {
		t.Errorf("internal checksum got 0x%04X, want 0x%04X", gotInternalCS, expectedInternalCS)
	}
}
