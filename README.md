# Golden Sun Randomiser

Tools for working with Golden Sun (GBA) ROMs.

## gspack — dual-ROM packer

Combines **Golden Sun** (AGSE, 8MB) and **Golden Sun: The Lost Age** (AGFE, 16MB) into a single 32MB cartridge image with non-overlapping slots. The combined ROM still boots GS1; GS2 is stored at file offset `0x1000000` (CPU `0x09000000`) for future relocation work.

### Layout

| Region | File offset | CPU address | Size |
|--------|-------------|-------------|------|
| GS1 | `0x0000000` | `0x08000000` | 8 MB |
| Padding | `0x0800000` | `0x08800000` | 8 MB (`0xFF`) |
| GS2 | `0x1000000` | `0x09000000` | 16 MB |

### Build

```bash
go build -o gspack ./cmd/gspack
```

### Usage

Place your own legally obtained ROM dumps in `roms/` (not committed).

```powershell
go run ./cmd/gspack merge `
  --gs1 "roms/Golden Sun (UE) [!].gba" `
  --gs2 "roms/Golden Sun - The Lost Age (USA, Europe).gba" `
  --out build/golden-sun-dual.gba

go run ./cmd/gspack verify --rom build/golden-sun-dual.gba
go run ./cmd/gspack inspect --rom build/golden-sun-dual.gba
```

### Tests

```bash
go test ./...
go test -tags=integration ./test/integration/...
```

Golden Sun is copyright Nintendo / Camelot Software Planning. This is a fan project.
