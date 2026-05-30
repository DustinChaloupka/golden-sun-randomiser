package pack

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
)

// Region describes one contiguous area in the combined cartridge image.
type Region struct {
	Name     string `json:"name"`
	FileOff  int    `json:"file_offset"`
	CPUBase  uint32 `json:"cpu_base"`
	Length   int    `json:"length"`
	SHA1     string `json:"sha1,omitempty"`
	GameCode string `json:"game_code,omitempty"`
}

// Manifest describes the full dual-ROM layout.
type Manifest struct {
	CartSize int      `json:"cart_size"`
	Regions  []Region `json:"regions"`
}

// BuildManifest constructs a manifest from a merged image.
func BuildManifest(image []byte) Manifest {
	return Manifest{
		CartSize: CartSize,
		Regions: []Region{
			{
				Name:     "gs1",
				FileOff:  GS1Offset,
				CPUBase:  ROMBaseCPU,
				Length:   GS1MaxSize,
				SHA1:     hashSlice(image[GS1Offset : GS1Offset+GS1MaxSize]),
				GameCode: "AGSE",
			},
			{
				Name:    "padding",
				FileOff: GS1MaxSize,
				CPUBase: ROMBaseCPU + uint32(GS1MaxSize),
				Length:  GS2Offset - GS1MaxSize,
			},
			{
				Name:     "gs2",
				FileOff:  GS2Offset,
				CPUBase:  GS2CPUBase,
				Length:   GS2MaxSize,
				SHA1:     hashSlice(image[GS2Offset : GS2Offset+GS2MaxSize]),
				GameCode: "AGFE",
			},
		},
	}
}

func hashSlice(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

// WriteJSON writes the manifest as JSON to w.
func (m Manifest) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	return nil
}
