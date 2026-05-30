package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/pack"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "merge":
		os.Exit(runMerge(os.Args[2:]))
	case "verify":
		os.Exit(runVerify(os.Args[2:]))
	case "inspect":
		os.Exit(runInspect(os.Args[2:]))
	case "sync-save":
		os.Exit(runSyncSave(os.Args[2:]))
	case "help", "-h", "--help":
		usage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `gspack - combine Golden Sun and The Lost Age into one 32MB ROM

Usage:
  gspack merge  --gs1 <path> --gs2 <path> --out <path>
  gspack verify --rom <path>
  gspack inspect --rom <path> [--json] [--manifest-out <path>]
  gspack sync-save --save <path> [--gs1-slot <0-2>] [--gs2-slot <0-2>]

`)
}

func runMerge(args []string) int {
	fs := flag.NewFlagSet("merge", flag.ExitOnError)
	gs1Path := fs.String("gs1", "", "path to Golden Sun (AGSE) ROM")
	gs2Path := fs.String("gs2", "", "path to Golden Sun: The Lost Age (AGFE) ROM")
	outPath := fs.String("out", "", "output combined ROM path")
	_ = fs.Parse(args)

	if *gs1Path == "" || *gs2Path == "" || *outPath == "" {
		fmt.Fprintln(os.Stderr, "merge requires --gs1, --gs2, and --out")
		return 2
	}

	gs1, err := os.ReadFile(*gs1Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read gs1: %v\n", err)
		return 1
	}
	gs2, err := os.ReadFile(*gs2Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read gs2: %v\n", err)
		return 1
	}

	image, manifest, err := pack.Merge(gs1, gs2)
	if err != nil {
		fmt.Fprintf(os.Stderr, "merge: %v\n", err)
		return 1
	}
	if err := pack.Verify(image); err != nil {
		fmt.Fprintf(os.Stderr, "verify: %v\n", err)
		return 1
	}
	if dir := filepath.Dir(*outPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
			return 1
		}
	}
	if err := os.WriteFile(*outPath, image, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d bytes)\n", *outPath, len(image))
	for _, r := range manifest.Regions {
		fmt.Fprintf(os.Stderr, "  %-8s file=0x%07X cpu=0x%08X len=0x%X\n", r.Name, r.FileOff, r.CPUBase, r.Length)
	}
	return 0
}

func runVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	romPath := fs.String("rom", "", "combined ROM path")
	_ = fs.Parse(args)

	if *romPath == "" {
		fmt.Fprintln(os.Stderr, "verify requires --rom")
		return 2
	}
	data, err := os.ReadFile(*romPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read: %v\n", err)
		return 1
	}
	if err := pack.Verify(data); err != nil {
		fmt.Fprintf(os.Stderr, "verify failed: %v\n", err)
		return 1
	}
	fmt.Fprintln(os.Stderr, "OK: combined ROM verified")
	return 0
}

func runInspect(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	romPath := fs.String("rom", "", "combined ROM path")
	jsonOut := fs.Bool("json", false, "print manifest as JSON to stdout")
	manifestPath := fs.String("manifest-out", "", "write manifest JSON to file")
	_ = fs.Parse(args)

	if *romPath == "" {
		fmt.Fprintln(os.Stderr, "inspect requires --rom")
		return 2
	}
	data, err := os.ReadFile(*romPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read: %v\n", err)
		return 1
	}
	if err := pack.VerifyStructure(data); err != nil {
		fmt.Fprintf(os.Stderr, "structure: %v\n", err)
		return 1
	}
	manifest := pack.BuildManifest(data)
	pointers := pack.CountROMPointersGS1(data)

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(manifest); err != nil {
			fmt.Fprintf(os.Stderr, "json: %v\n", err)
			return 1
		}
	} else {
		fmt.Fprintf(os.Stderr, "cart size: %d bytes\n", manifest.CartSize)
		for _, r := range manifest.Regions {
			fmt.Fprintf(os.Stderr, "  %-8s file=0x%07X cpu=0x%08X len=0x%X sha1=%s\n",
				r.Name, r.FileOff, r.CPUBase, r.Length, r.SHA1)
		}
		fmt.Fprintf(os.Stderr, "GS1 literal pointers into GS2 CPU range (0x09000000-0x09FFFFFF): %d\n", pointers)
		if err := pack.Verify(data); err != nil {
			fmt.Fprintf(os.Stderr, "hash verify: %v (structure OK)\n", err)
		} else {
			fmt.Fprintln(os.Stderr, "hash verify: OK")
		}
	}
	if *manifestPath != "" {
		f, err := os.Create(*manifestPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "manifest-out: %v\n", err)
			return 1
		}
		defer f.Close()
		if err := manifest.WriteJSON(f); err != nil {
			fmt.Fprintf(os.Stderr, "manifest-out: %v\n", err)
			return 1
		}
	}
	return 0
}

func runSyncSave(args []string) int {
	fs := flag.NewFlagSet("sync-save", flag.ExitOnError)
	savePath := fs.String("save", "", "path to the shared save file")
	gs1Slot := fs.Int("gs1-slot", 0, "GS1 source slot (0-2)")
	gs2Slot := fs.Int("gs2-slot", 0, "GS2 target slot (0-2)")
	_ = fs.Parse(args)

	if *savePath == "" {
		fmt.Fprintln(os.Stderr, "sync-save requires --save")
		return 2
	}
	if *gs1Slot < 0 || *gs1Slot > 2 || *gs2Slot < 0 || *gs2Slot > 2 {
		fmt.Fprintln(os.Stderr, "slot indices must be between 0 and 2")
		return 2
	}

	data, err := os.ReadFile(*savePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read save: %v\n", err)
		return 1
	}

	if len(data) != pack.SaveSize {
		if len(data) == pack.RegionSize {
			fmt.Fprintf(os.Stderr, "input save is 64KB, auto-expanding to 128KB shared format...\n")
			expanded := make([]byte, pack.SaveSize)
			copy(expanded, data)
			data = expanded
		} else {
			fmt.Fprintf(os.Stderr, "invalid save file size: got %d bytes, want %d or %d\n", len(data), pack.RegionSize, pack.SaveSize)
			return 1
		}
	}

	err = pack.SyncSave(data, *gs1Slot, *gs2Slot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sync failed: %v\n", err)
		return 1
	}

	err = os.WriteFile(*savePath, data, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "write save: %v\n", err)
		return 1
	}

	fmt.Fprintf(os.Stderr, "successfully synchronized GS1 slot %d to GS2 slot %d in %s\n", *gs1Slot, *gs2Slot, *savePath)
	return 0
}

