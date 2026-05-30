// Package pack handles combined ROM packing, verification, and save game synchronization.
package pack

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// SaveSize is the total size of the shared SRAM/Flash save file (128KB).
	SaveSize = 128 * 1024

	// GS1RegionOffset is the start of the GS1 save region (first 64KB).
	GS1RegionOffset = 0

	// GS2RegionOffset is the start of the GS2 save region (second 64KB).
	GS2RegionOffset = 64 * 1024

	// RegionSize is the size of each game's save region (64KB).
	RegionSize = 64 * 1024

	// SectionSize is the size of a single wear-leveling save section (4KB).
	SectionSize = 4096

	// HeaderMagic is the 7-byte identifier at the start of valid save sections.
	HeaderMagic = "CAMELOT"

	// GS1PayloadSize is the size of the save payload in GS1 (4080 bytes).
	GS1PayloadSize = SectionSize - 16

	// GS2PayloadSize is the size of the save payload in GS2 (12272 bytes).
	GS2PayloadSize = 3*SectionSize - 16

	// PCBlockSize is the size of a character data block (332 bytes).
	PCBlockSize = 0x14C

	// PCOffset is the start offset of PC data blocks in the save payload (0x520).
	PCOffset = 0x520

	// NumGS1PCs is the number of playable characters in GS1 (4: Isaac, Garet, Ivan, Mia).
	NumGS1PCs = 4

	// FlagStartOffset is the start offset of the Storybook Flag List in the save payload.
	FlagStartOffset = 0x40
)

// SaveHeader represents the 16-byte header at the start of a wear-leveling section.
type SaveHeader struct {
	Magic    [7]byte
	Slot     byte   // In-game slot (0, 1, or 2)
	Checksum uint16 // 16-bit sum of the payload bytes
	Priority uint16 // Priority value for wear leveling
	Unused   [4]byte
}

// ParseHeader reads the SaveHeader from a 16-byte buffer.
func ParseHeader(data []byte) (SaveHeader, error) {
	if len(data) < 16 {
		return SaveHeader{}, errors.New("header data too short")
	}
	var h SaveHeader
	copy(h.Magic[:], data[0:7])
	h.Slot = data[7]
	h.Checksum = binary.LittleEndian.Uint16(data[8:10])
	h.Priority = binary.LittleEndian.Uint16(data[10:12])
	copy(h.Unused[:], data[12:16])
	return h, nil
}

// Serialize writes the SaveHeader into a 16-byte buffer.
func (h SaveHeader) Serialize(data []byte) {
	copy(data[0:7], h.Magic[:])
	data[7] = h.Slot
	binary.LittleEndian.PutUint16(data[8:10], h.Checksum)
	binary.LittleEndian.PutUint16(data[10:12], h.Priority)
	copy(data[12:16], h.Unused[:])
}

// CalculateChecksum computes the 16-bit sum of all bytes in the payload.
func CalculateChecksum(payload []byte) uint16 {
	var sum uint32
	for _, b := range payload {
		sum += uint32(b)
	}
	return uint16(sum)
}

// CalculateInternalChecksumGS2 computes the GS2-specific internal checksum over RAM range 02000040-02000F60.
func CalculateInternalChecksumGS2(payload []byte) uint16 {
	var sum uint32
	// Sum bytes from 0x40 to 0xF5F (which is 0xF60 - 1)
	for i := 0x40; i < 0xF60 && i < len(payload); i++ {
		sum += uint32(payload[i])
	}
	return uint16(sum)
}

// FindActiveSlotGS1 searches the GS1 region for the active section matching the slot.
func FindActiveSlotGS1(saveData []byte, slot int) (payload []byte, sectionIdx int, priority uint16, err error) {
	if len(saveData) < GS2RegionOffset {
		return nil, -1, 0, errors.New("save data too small for GS1 region")
	}

	bestIdx := -1
	var bestPriority uint16
	var bestPayload []byte

	for i := 0; i < 16; i++ {
		offset := i * SectionSize
		headerBytes := saveData[offset : offset+16]
		h, err := ParseHeader(headerBytes)
		if err != nil || string(h.Magic[:]) != HeaderMagic || int(h.Slot) != slot {
			continue
		}

		payloadBytes := saveData[offset+16 : offset+SectionSize]
		checksum := CalculateChecksum(payloadBytes)
		if checksum != h.Checksum {
			continue // Invalid checksum
		}

		// Find highest priority section. GBA handles priority subtraction for wraparound:
		// (priority_A - priority_B) > 0 means A is newer.
		if bestIdx == -1 || int16(h.Priority-bestPriority) > 0 {
			bestIdx = i
			bestPriority = h.Priority
			// Make a copy of the payload
			bestPayload = make([]byte, len(payloadBytes))
			copy(bestPayload, payloadBytes)
		}
	}

	if bestIdx == -1 {
		return nil, -1, 0, fmt.Errorf("active GS1 slot %d not found", slot)
	}
	return bestPayload, bestIdx, bestPriority, nil
}

// FindActiveSlotGS2 searches the GS2 region for the active sections matching the slot.
func FindActiveSlotGS2(saveData []byte, slot int) (payload []byte, sectionIdx int, priority uint16, err error) {
	if len(saveData) < SaveSize {
		return nil, -1, 0, errors.New("save data too small for GS2 region")
	}

	bestIdx := -1
	var bestPriority uint16
	var bestPayload []byte

	for i := 0; i < 15; i++ {
		offset := GS2RegionOffset + i*SectionSize
		headerBytes := saveData[offset : offset+16]
		h, err := ParseHeader(headerBytes)
		if err != nil || string(h.Magic[:]) != HeaderMagic || int(h.Slot) != slot {
			continue
		}

		// Load three sections wrapping modulo 16
		payloadBytes := make([]byte, GS2PayloadSize)
		// First section payload (from offset+16 to end of section)
		copy(payloadBytes[0:GS1PayloadSize], saveData[offset+16:offset+SectionSize])

		// Second section payload
		sec1Idx := (i + 1) % 16
		sec1Off := GS2RegionOffset + sec1Idx*SectionSize
		copy(payloadBytes[GS1PayloadSize:GS1PayloadSize+SectionSize], saveData[sec1Off:sec1Off+SectionSize])

		// Third section payload
		sec2Idx := (i + 2) % 16
		sec2Off := GS2RegionOffset + sec2Idx*SectionSize
		copy(payloadBytes[GS1PayloadSize+SectionSize:GS2PayloadSize], saveData[sec2Off:sec2Off+SectionSize])

		checksum := CalculateChecksum(payloadBytes)
		if checksum != h.Checksum {
			continue // Invalid checksum
		}

		if bestIdx == -1 || int16(h.Priority-bestPriority) > 0 {
			bestIdx = i
			bestPriority = h.Priority
			bestPayload = payloadBytes
		}
	}

	if bestIdx == -1 {
		return nil, -1, 0, fmt.Errorf("active GS2 slot %d not found", slot)
	}
	return bestPayload, bestIdx, bestPriority, nil
}

// WriteSlotGS1 writes the GS1 payload to the specified slot, updating headers and invalidating duplicate sections.
func WriteSlotGS1(saveData []byte, slot int, payload []byte, priority uint16) error {
	if len(payload) != GS1PayloadSize {
		return fmt.Errorf("invalid GS1 payload size: got %d, want %d", len(payload), GS1PayloadSize)
	}

	// We'll write to the slot's default section index (slot % 16)
	targetSec := slot % 16
	targetOff := targetSec * SectionSize

	// Construct header
	var h SaveHeader
	copy(h.Magic[:], HeaderMagic)
	h.Slot = byte(slot)
	h.Checksum = CalculateChecksum(payload)
	h.Priority = priority

	// Invalidate any other sections with this slot ID in GS1 region
	for i := 0; i < 16; i++ {
		if i == targetSec {
			continue
		}
		offset := i * SectionSize
		headerBytes := saveData[offset : offset+16]
		existingHeader, err := ParseHeader(headerBytes)
		if err == nil && string(existingHeader.Magic[:]) == HeaderMagic && int(existingHeader.Slot) == slot {
			// Zero out the magic of other sections to prevent them from being scanned
			for j := 0; j < 16; j++ {
				saveData[offset+j] = 0
			}
		}
	}

	// Write header and payload
	headerBytes := make([]byte, 16)
	h.Serialize(headerBytes)
	copy(saveData[targetOff:targetOff+16], headerBytes)
	copy(saveData[targetOff+16:targetOff+SectionSize], payload)

	return nil
}

// WriteSlotGS2 writes the GS2 payload to the specified slot, updating headers and invalidating duplicate sections.
func WriteSlotGS2(saveData []byte, slot int, payload []byte, priority uint16) error {
	if len(payload) != GS2PayloadSize {
		return fmt.Errorf("invalid GS2 payload size: got %d, want %d", len(payload), GS2PayloadSize)
	}

	// We'll use starting section = slot * 3 (Slot 0 -> 0, Slot 1 -> 3, Slot 2 -> 6)
	targetSec := (slot * 3) % 15
	targetOff := GS2RegionOffset + targetSec*SectionSize

	// Construct header
	var h SaveHeader
	copy(h.Magic[:], HeaderMagic)
	h.Slot = byte(slot)
	h.Checksum = CalculateChecksum(payload)
	h.Priority = priority

	// Invalidate any other sections with this slot ID in GS2 starting sections (0 to 14)
	for i := 0; i < 15; i++ {
		if i == targetSec {
			continue
		}
		offset := GS2RegionOffset + i*SectionSize
		headerBytes := saveData[offset : offset+16]
		existingHeader, err := ParseHeader(headerBytes)
		if err == nil && string(existingHeader.Magic[:]) == HeaderMagic && int(existingHeader.Slot) == slot {
			// Zero out the magic of other sections
			for j := 0; j < 16; j++ {
				saveData[offset+j] = 0
			}
		}
	}

	// Write header and payload parts
	headerBytes := make([]byte, 16)
	h.Serialize(headerBytes)
	copy(saveData[targetOff:targetOff+16], headerBytes)
	copy(saveData[targetOff+16:targetOff+SectionSize], payload[0:GS1PayloadSize])

	sec1Idx := (targetSec + 1) % 16
	sec1Off := GS2RegionOffset + sec1Idx*SectionSize
	copy(saveData[sec1Off:sec1Off+SectionSize], payload[GS1PayloadSize:GS1PayloadSize+SectionSize])

	sec2Idx := (targetSec + 2) % 16
	sec2Off := GS2RegionOffset + sec2Idx*SectionSize
	copy(saveData[sec2Off:sec2Off+SectionSize], payload[GS1PayloadSize+SectionSize:GS2PayloadSize])

	return nil
}

// GetFlag sets or gets story flags.
func GetFlag(payload []byte, flag int) bool {
	byteOffset := FlagStartOffset + (flag / 8)
	bitOffset := flag % 8
	if byteOffset >= len(payload) {
		return false
	}
	return (payload[byteOffset] & (1 << bitOffset)) != 0
}

// SetFlag sets the status of a story flag in the payload.
func SetFlag(payload []byte, flag int, value bool) {
	byteOffset := FlagStartOffset + (flag / 8)
	bitOffset := flag % 8
	if byteOffset >= len(payload) {
		return
	}
	if value {
		payload[byteOffset] |= (1 << bitOffset)
	} else {
		payload[byteOffset] &= ^(1 << bitOffset)
	}
}

// SyncSave reads the active GS1 save slot from saveData, parses character levels, stats,
// Djinn, and story flags, and updates the active GS2 save slot with this information.
// If the GS2 slot does not exist, a default clean GS2 save state is initialized first.
func SyncSave(saveData []byte, gs1Slot int, gs2Slot int) error {
	// 1. Find and load GS1 active slot
	gs1Payload, _, _, err := FindActiveSlotGS1(saveData, gs1Slot)
	if err != nil {
		return fmt.Errorf("failed to read GS1 slot: %w", err)
	}

	// 2. Find and load GS2 active slot or create a default one
	gs2Payload, _, gs2Priority, err := FindActiveSlotGS2(saveData, gs2Slot)
	if err != nil {
		// Create a clean default payload for GS2
		gs2Payload = make([]byte, GS2PayloadSize)
		// Give some default starting values for Felix, Jenna, etc.
		// Felix name (Felix\x00) at offset 0xA50 (Felix is index 4, which starts at 0x520 + 4*0x14C = 0xA50)
		copy(gs2Payload[0xA50:0xA56], []byte("Felix\x00"))
		gs2Payload[0xA5F] = 5 // Jenna starts around level 5
		copy(gs2Payload[0xB9C:0xBA2], []byte("Jenna\x00"))
		gs2Payload[0xBEF] = 5 // Jenna level
		gs2Priority = 1
	} else {
		// Increment priority to make sure the game loads the newly written state
		gs2Priority++
	}

	// 3. Sync character data blocks (Isaac, Garet, Ivan, Mia)
	// These reside from offset 0x520 to 0x520 + 4*0x14C in both GS1 and GS2 payloads
	copy(gs2Payload[PCOffset:PCOffset+NumGS1PCs*PCBlockSize], gs1Payload[PCOffset:PCOffset+NumGS1PCs*PCBlockSize])

	// 4. Sync Coins
	// GS1 coins = 4 bytes at offset 0x14
	// GS2 Isaac's party coins = 4 bytes at offset 0x4CC
	gs1Coins := binary.LittleEndian.Uint32(gs1Payload[0x14:0x18])
	binary.LittleEndian.PutUint32(gs2Payload[0x4CC:0x4D0], gs1Coins)

	// 5. Sync Play Time (4 bytes at offset 0x10)
	gs1PlayTime := binary.LittleEndian.Uint32(gs1Payload[0x10:0x14])
	binary.LittleEndian.PutUint32(gs2Payload[0x10:0x14], gs1PlayTime)

	// 6. Set GBA Link/Password Transfer Flags
	// 44 = Link, 45 = Password, 47 = Updated
	SetFlag(gs2Payload, 44, true)
	SetFlag(gs2Payload, 45, true)
	SetFlag(gs2Payload, 47, true)

	// 7. Map collected GS1 Djinn to the global GS2 Djinn flags (0x800 - 0x81B)
	// Scan the Djinn lists of the 4 GS1 characters to determine which have been collected
	// Each character block has a 32-byte Djinn array at offset 0xF8.
	// Within the 32-byte array, each of the 4 elements has 8 bytes.
	// If the byte value is > 0, it means that specific Djinn has been collected.
	for element := 0; element < 4; element++ {
		for djinnIdx := 0; djinnIdx < 7; djinnIdx++ {
			collected := false
			for pcIdx := 0; pcIdx < NumGS1PCs; pcIdx++ {
				pcStart := PCOffset + pcIdx*PCBlockSize
				djinnByteOffset := pcStart + 0xF8 + (element * 8) + djinnIdx
				if gs1Payload[djinnByteOffset] > 0 {
					collected = true
					break
				}
			}

			// Map to GS2 storybook flags 0x800-0x81B (28 flags total)
			globalFlag := 0x800 + (element * 7) + djinnIdx
			SetFlag(gs2Payload, globalFlag, collected)
		}
	}

	// 8. Set the Six Transferred Event Flags (0x820-0x825)
	// We set these all to true (completed) by default as it is a sync of a completed GS1 game.
	for i := 0; i < 6; i++ {
		SetFlag(gs2Payload, 0x820+i, true)
	}

	// 9. Update the internal RAM checksum at 0x2C
	internalChecksum := CalculateInternalChecksumGS2(gs2Payload)
	binary.LittleEndian.PutUint16(gs2Payload[0x2C:0x2E], internalChecksum)

	// 10. Write the updated payload back to the GS2 slot
	return WriteSlotGS2(saveData, gs2Slot, gs2Payload, gs2Priority)
}
