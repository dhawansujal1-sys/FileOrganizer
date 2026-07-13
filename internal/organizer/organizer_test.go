package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOrganizeMovesFiles(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "photo.jpg"), []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := Organize(root, false)
	if result.Moved != 2 {
		t.Fatalf("moved = %d, want 2", result.Moved)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}

	if _, err := os.Stat(filepath.Join(root, "Images", "photo.jpg")); err != nil {
		t.Fatalf("image not moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "Documents", "notes.txt")); err != nil {
		t.Fatalf("document not moved: %v", err)
	}
}

func TestOrganizeSkipsSubfolders(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "Images"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "readme.md"), []byte("# hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := Organize(root, false)
	if result.Skipped != 1 {
		t.Fatalf("skipped = %d, want 1", result.Skipped)
	}
	if result.Moved != 1 {
		t.Fatalf("moved = %d, want 1", result.Moved)
	}
}
