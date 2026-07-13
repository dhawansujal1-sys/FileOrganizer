// Package dedupe finds and removes exact duplicate files under a directory
// tree using MD5 content hashing.
//
// Files are first grouped by size to limit unnecessary disk reads. Empty files
// are skipped because they would otherwise produce identical hashes across
// unrelated files. When duplicates are found, the first file encountered during
// the walk is kept and subsequent matches are deleted.
package dedupe
