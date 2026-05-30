//go:build integration

package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DustinChaloupka/golden-sun-randomiser/internal/pack"
)

func TestMergeRealROMs(t *testing.T) {
	root := findRepoRoot(t)
	gs1Path := filepath.Join(root, "roms", "Golden Sun (UE) [!].gba")
	gs2Path := filepath.Join(root, "roms", "Golden Sun - The Lost Age (USA, Europe).gba")

	gs1, err := os.ReadFile(gs1Path)
	if err != nil {
		t.Skipf("gs1 ROM not found: %v", err)
	}
	gs2, err := os.ReadFile(gs2Path)
	if err != nil {
		t.Skipf("gs2 ROM not found: %v", err)
	}

	image, _, err := pack.Merge(gs1, gs2)
	if err != nil {
		t.Fatal(err)
	}
	if err := pack.Verify(image); err != nil {
		t.Fatal(err)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root")
		}
		dir = parent
	}
}
