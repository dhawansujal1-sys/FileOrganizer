// Command file-organizer declutters a folder by sorting files into category
// subfolders and optionally removing exact duplicates.
//
// Usage:
//
//	file-organizer [-dir path] [-duplicates] [-dry-run]
//
// See README.md for full documentation.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"file-organizer/internal/dedupe"
	"file-organizer/internal/fsutil"
	"file-organizer/internal/organizer"
)

func main() {
	dir := flag.String("dir", "", "Folder to organize (default: user Downloads)")
	removeDupes := flag.Bool("duplicates", false, "Find and delete exact duplicate files using MD5")
	dryRun := flag.Bool("dry-run", false, "Preview actions without moving or deleting files")
	flag.Parse()

	target, err := fsutil.ResolveTargetDir(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := fsutil.ValidateDir(target); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Organizing: %s\n", target)
	if *dryRun {
		fmt.Println("Dry-run mode — no files will be moved or deleted.")
	}

	orgResult := organizer.Organize(target, *dryRun)
	fmt.Printf("Organized %d file(s), skipped %d.\n", orgResult.Moved, orgResult.Skipped)
	reportErrors(orgResult.Errors)

	if *removeDupes {
		dedupeResult := dedupe.RemoveDuplicates(target, *dryRun)
		fmt.Printf("Removed %d duplicate(s), freed %s.\n", dedupeResult.Removed, fsutil.FormatBytes(dedupeResult.Freed))
		reportErrors(dedupeResult.Errors)
	}

	if !*dryRun {
		fmt.Println("Done.")
	}
}

func reportErrors(errs []error) {
	for _, err := range errs {
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
	}
}
