package organizer

import "strings"

// CategoryForExtension maps a file extension (without dot) to a folder name.
func CategoryForExtension(ext string) string {
	ext = strings.ToLower(ext)

	switch ext {
	// Documents
	case "pdf", "doc", "docx", "txt", "rtf", "odt", "md", "epub", "pages", "tex":
		return "Documents"

	// Images
	case "png", "jpg", "jpeg", "gif", "bmp", "webp", "svg", "ico", "tiff", "tif", "heic", "raw":
		return "Images"

	// Installers & archives
	case "exe", "msi", "dmg", "pkg", "deb", "rpm", "apk", "iso", "zip", "7z", "rar", "tar", "gz", "bz2":
		return "Installers"

	// Videos
	case "mp4", "mkv", "avi", "mov", "wmv", "flv", "webm", "m4v", "mpeg", "mpg":
		return "Videos"

	// Audio
	case "mp3", "wav", "flac", "aac", "ogg", "m4a", "wma", "opus":
		return "Audio"

	// Spreadsheets
	case "xls", "xlsx", "csv", "ods", "numbers":
		return "Spreadsheets"

	// Presentations
	case "ppt", "pptx", "odp", "key":
		return "Presentations"

	// Code
	case "go", "py", "js", "ts", "jsx", "tsx", "html", "css", "json", "xml", "yaml", "yml",
		"sql", "rs", "java", "cpp", "c", "h", "hpp", "cs", "rb", "php", "sh", "bat", "ps1":
		return "Code"

	default:
		return "Other"
	}
}
