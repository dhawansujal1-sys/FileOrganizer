package fsutil

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
	}

	for _, tt := range tests {
		if got := FormatBytes(tt.n); got != tt.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestIsCrossDeviceError(t *testing.T) {
	if isCrossDeviceError(nil) {
		t.Fatal("nil error should not be cross-device")
	}
	if !isCrossDeviceError(errString("invalid cross-device link")) {
		t.Fatal("expected cross-device detection")
	}
	if !isCrossDeviceError(errString("cannot move the file to a different disk drive")) {
		t.Fatal("expected Windows cross-device detection")
	}
}

type errString string

func (e errString) Error() string { return string(e) }
