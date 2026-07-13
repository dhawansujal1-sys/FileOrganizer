package dedupe

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Result summarizes a duplicate-removal run.
type Result struct {
	Removed int
	Freed   int64
	Errors  []error
}

type fileRef struct {
	path string
	size int64
}

// RemoveDuplicates deletes exact duplicate files under root, keeping the first
// file encountered per content hash. Files are grouped by size before hashing
// to avoid unnecessary reads and false positives on empty files spread across
// unrelated paths.
func RemoveDuplicates(root string, dryRun bool) Result {
	var result Result

	bySize := make(map[int64][]fileRef)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		size := info.Size()
		if size == 0 {
			return nil
		}

		bySize[size] = append(bySize[size], fileRef{path: path, size: size})
		return nil
	})
	if err != nil {
		result.Errors = append(result.Errors, fmt.Errorf("walk directory: %w", err))
		return result
	}

	seen := make(map[string]string)

	for _, group := range bySize {
		if len(group) < 2 {
			continue
		}

		for _, file := range group {
			hash, err := fileMD5(file.path)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Errorf("hash %s: %w", file.path, err))
				continue
			}

			if original, ok := seen[hash]; ok {
				if dryRun {
					fmt.Printf("[dry-run] delete duplicate: %s (same as %s)\n", file.path, original)
				} else if err := os.Remove(file.path); err != nil {
					result.Errors = append(result.Errors, fmt.Errorf("delete %s: %w", file.path, err))
					continue
				} else {
					fmt.Printf("Deleted duplicate: %s (kept %s)\n", file.path, original)
				}

				result.Removed++
				result.Freed += file.size
				continue
			}

			seen[hash] = file.path
		}
	}

	return result
}

func fileMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
