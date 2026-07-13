package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"file-organizer/internal/fsutil"
)

// Result summarizes an organize run.
type Result struct {
	Moved   int
	Skipped int
	Errors  []error
}

// Organize moves top-level files in root into extension-based subfolders.
func Organize(root string, dryRun bool) Result {
	var result Result

	entries, err := os.ReadDir(root)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Errorf("read directory: %w", err))
		return result
	}

	for _, entry := range entries {
		if entry.IsDir() {
			result.Skipped++
			continue
		}

		name := entry.Name()
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		category := CategoryForExtension(ext)

		destDir := filepath.Join(root, category)
		destPath := fsutil.UniquePath(filepath.Join(destDir, name))

		if dryRun {
			fmt.Printf("[dry-run] %s -> %s\n", name, destPath)
			result.Moved++
			continue
		}

		if err := os.MkdirAll(destDir, 0o755); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("create folder %s: %w", destDir, err))
			continue
		}

		srcPath := filepath.Join(root, name)
		if err := fsutil.MoveFile(srcPath, destPath); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("move %s: %w", name, err))
			continue
		}

		fmt.Printf("Moved %s -> %s\n", name, filepath.Join(category, filepath.Base(destPath)))
		result.Moved++
	}

	return result
}
