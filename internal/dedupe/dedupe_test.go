package dedupe

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	root := t.TempDir()

	content := []byte("duplicate-content")
	paths := []string{"a.txt", "b.txt", "unique.txt"}
	for _, name := range paths[:2] {
		if err := os.WriteFile(filepath.Join(root, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, paths[2]), []byte("different"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := RemoveDuplicates(root, false)
	if result.Removed != 1 {
		t.Fatalf("removed = %d, want 1", result.Removed)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}

	remaining, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 2 {
		t.Fatalf("remaining files = %d, want 2", len(remaining))
	}
}

func TestRemoveDuplicatesSkipsEmptyFiles(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{"empty1.bin", "empty2.bin"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result := RemoveDuplicates(root, false)
	if result.Removed != 0 {
		t.Fatalf("removed = %d, want 0 for empty files", result.Removed)
	}
}
