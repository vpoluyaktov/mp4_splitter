package utils

import "testing"

func TestParseFileSize(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		wantErr  bool
	}{
		// Uppercase units (original)
		{"1B", 1, false},
		{"1KB", 1024, false},
		{"1MB", 1024 * 1024, false},
		{"1GB", 1024 * 1024 * 1024, false},
		{"1TB", 1024 * 1024 * 1024 * 1024, false},
		{"1.5GB", int64(1.5 * float64(1024*1024*1024)), false},
		{"500MB", 500 * 1024 * 1024, false},
		{"2.5KB", int64(2.5 * 1024), false},
		// Lowercase units
		{"1b", 1, false},
		{"1kb", 1024, false},
		{"1mb", 1024 * 1024, false},
		{"1gb", 1024 * 1024 * 1024, false},
		{"1tb", 1024 * 1024 * 1024 * 1024, false},
		{"1.5gb", int64(1.5 * float64(1024*1024*1024)), false},
		{"500mb", 500 * 1024 * 1024, false},
		// Mixed case units
		{"1Kb", 1024, false},
		{"1mB", 1024 * 1024, false},
		{"1Gb", 1024 * 1024 * 1024, false},
		// Error cases
		{"", 0, true},
		{"invalid", 0, true},
		{"1XB", 0, true},
		{"MB", 0, true},
		{"1.5.5GB", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseFileSize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseFileSize(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.expected {
				t.Errorf("ParseFileSize(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}
