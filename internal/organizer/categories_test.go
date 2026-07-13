package organizer

import "testing"

func TestCategoryForExtension(t *testing.T) {
	tests := []struct {
		ext  string
		want string
	}{
		{"pdf", "Documents"},
		{"PDF", "Documents"},
		{"png", "Images"},
		{"jpg", "Images"},
		{"exe", "Installers"},
		{"zip", "Installers"},
		{"mp4", "Videos"},
		{"mp3", "Audio"},
		{"go", "Code"},
		{"xyz", "Other"},
		{"", "Other"},
	}

	for _, tt := range tests {
		if got := CategoryForExtension(tt.ext); got != tt.want {
			t.Errorf("CategoryForExtension(%q) = %q, want %q", tt.ext, got, tt.want)
		}
	}
}
