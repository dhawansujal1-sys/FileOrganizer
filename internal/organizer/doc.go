// Package organizer sorts top-level files in a directory into extension-based
// subfolders such as Documents, Images, and Installers.
//
// Only files directly inside the target folder are moved. Existing subfolders
// are skipped so the tool can be run repeatedly without re-processing already
// organized content.
package organizer
