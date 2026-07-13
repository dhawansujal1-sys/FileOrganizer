# File Organizer & Dupe Cleaner

A small Go utility that declutters your Downloads folder in one run. It sorts top-level files into category subfolders by extension, and can optionally find and delete exact duplicate files using MD5 hashing.

## Features

- **Instant organization** — moves loose files into labeled subfolders (Documents, Images, Installers, etc.)
- **Duplicate cleanup** — removes exact byte-for-byte copies to free disk space
- **Dry-run mode** — preview every move and deletion before committing
- **Safe re-runs** — skips existing subfolders; only processes files sitting directly in the target folder
- **Cross-volume moves** — falls back to copy-and-delete when `os.Rename` fails (common on Windows)

## Requirements

- [Go 1.22+](https://go.dev/dl/) (only needed to build from source)
- Windows, macOS, or Linux

## Quick Start (Windows)

Double-click one of the batch files in the project folder:

| File | What it does |
|------|--------------|
| `organize.bat` | Organize Downloads + remove duplicates |
| `organize-dry-run.bat` | Preview changes without modifying files |

The batch files auto-build `file-organizer.exe` on first run if it is missing.

## Build

```bash
go build -o file-organizer.exe .
```

On macOS/Linux, omit the `.exe` extension:

```bash
go build -o file-organizer .
```

## Usage

```bash
# Organize your Downloads folder (default)
file-organizer

# Organize a specific folder
file-organizer -dir "D:\Inbox"

# Organize + remove exact duplicates
file-organizer -duplicates

# Preview everything first (recommended)
file-organizer -duplicates -dry-run
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-dir` | `~/Downloads` | Folder to organize |
| `-duplicates` | `false` | Find and delete exact duplicate files (MD5) |
| `-dry-run` | `false` | Print planned actions without moving or deleting |

## How It Works

### 1. Organize

1. Reads top-level entries in the target folder with `os.ReadDir`
2. Skips subdirectories (already-organized folders are left alone)
3. Matches each file extension via a `switch` block in `internal/organizer/categories.go`
4. Creates the category folder with `os.MkdirAll`
5. Moves the file with `os.Rename`, falling back to copy-and-delete on cross-volume errors

Name collisions are handled automatically: `report.pdf` → `report (1).pdf` → `report (2).pdf`, etc.

### 2. Remove Duplicates (optional)

When `-duplicates` is passed, after organizing the tool:

1. Walks the entire target folder tree
2. Groups files by size (skips empty files to avoid false positives)
3. Computes MD5 hashes for files that share a size
4. Keeps the first file seen per hash and deletes the rest

**Warning:** duplicate deletion is permanent. There is no Recycle Bin integration. Always run with `-dry-run` first if you are unsure.

## File Categories

| Folder | Extensions |
|--------|------------|
| **Documents** | `.pdf`, `.doc`, `.docx`, `.txt`, `.rtf`, `.odt`, `.md`, `.epub`, `.pages`, `.tex` |
| **Images** | `.png`, `.jpg`, `.jpeg`, `.gif`, `.bmp`, `.webp`, `.svg`, `.ico`, `.tiff`, `.tif`, `.heic`, `.raw` |
| **Installers** | `.exe`, `.msi`, `.dmg`, `.pkg`, `.deb`, `.rpm`, `.apk`, `.iso`, `.zip`, `.7z`, `.rar`, `.tar`, `.gz`, `.bz2` |
| **Videos** | `.mp4`, `.mkv`, `.avi`, `.mov`, `.wmv`, `.flv`, `.webm`, `.m4v`, `.mpeg`, `.mpg` |
| **Audio** | `.mp3`, `.wav`, `.flac`, `.aac`, `.ogg`, `.m4a`, `.wma`, `.opus` |
| **Spreadsheets** | `.xls`, `.xlsx`, `.csv`, `.ods`, `.numbers` |
| **Presentations** | `.ppt`, `.pptx`, `.odp`, `.key` |
| **Code** | `.go`, `.py`, `.js`, `.ts`, `.jsx`, `.tsx`, `.html`, `.css`, `.json`, `.xml`, `.yaml`, `.yml`, `.sql`, `.rs`, `.java`, `.cpp`, `.c`, `.h`, `.hpp`, `.cs`, `.rb`, `.php`, `.sh`, `.bat`, `.ps1` |
| **Other** | anything not listed above |

To add or change categories, edit `internal/organizer/categories.go`.

## Project Structure

```
file-organizer/
├── main.go                      # CLI entry point and flag parsing
├── organize.bat                 # Double-click launcher (organize + dedupe)
├── organize-dry-run.bat         # Double-click launcher (preview only)
├── internal/
│   ├── organizer/
│   │   ├── categories.go        # Extension → folder mapping
│   │   └── organizer.go         # Top-level file sorting logic
│   ├── dedupe/
│   │   └── dedupe.go            # MD5 duplicate detection and removal
│   └── fsutil/
│       ├── paths.go             # Path resolution, validation, safe moves
│       └── format.go            # Human-readable byte formatting
└── README.md
```

## Development

Run the test suite:

```bash
go test ./...
```

Run with verbose test output:

```bash
go test -v ./...
```

### Example dry-run output

```
Organizing: C:\Users\you\Downloads
Dry-run mode — no files will be moved or deleted.
[dry-run] photo.jpg -> C:\Users\you\Downloads\Images\photo.jpg
[dry-run] setup.exe -> C:\Users\you\Downloads\Installers\setup.exe
Organized 2 file(s), skipped 3.
[dry-run] delete duplicate: C:\Users\you\Downloads\Images\copy.jpg (same as C:\Users\you\Downloads\Images\photo.jpg)
Removed 1 duplicate(s), freed 1.2 MB.
```

## License

Personal utility — use and modify freely.
