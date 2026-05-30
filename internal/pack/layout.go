package pack

const (
	CartSize   = 32 * 1024 * 1024 // 0x2000000
	SlotSize   = 16 * 1024 * 1024 // 0x1000000
	GS1Offset  = 0
	GS1MaxSize = 8 * 1024 * 1024 // 0x800000
	GS2Offset  = SlotSize        // 0x1000000
	GS2MaxSize = 16 * 1024 * 1024 // 0x1000000
	PaddingFill = 0xFF

	ROMBaseCPU = 0x08000000
	GS2CPUBase = ROMBaseCPU + GS2Offset // 0x09000000
)

// ROMExpectation holds known size and SHA1 for a retail ROM.
type ROMExpectation struct {
	Size int
	SHA1 string
}

var KnownROMs = map[string]ROMExpectation{
	"AGSE": {Size: GS1MaxSize, SHA1: "5c4695205413df7db52b9a184815a07783999971"},
	"AGFE": {Size: GS2MaxSize, SHA1: "b500663220cb9bf56b9f8e8c0c544f1d6fa3a824"},
}
