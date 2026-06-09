package jianying

import (
	"testing"
)

// =============================================================================
// Timerange Tests
// =============================================================================

func TestNewTimerange(t *testing.T) {
	tr := NewTimerange(1000000, 2000000) // 1s start, 2s duration
	if tr.Start != 1000000 {
		t.Errorf("Expected Start = 1000000, got %d", tr.Start)
	}
	if tr.Duration != 2000000 {
		t.Errorf("Expected Duration = 2000000, got %d", tr.Duration)
	}
}

func TestTimerangeEnd(t *testing.T) {
	tr := NewTimerange(1000000, 2000000)
	expected := int64(3000000)
	if tr.End() != expected {
		t.Errorf("Expected End() = %d, got %d", expected, tr.End())
	}
}

func TestTimerangeEndZeroStart(t *testing.T) {
	tr := NewTimerange(0, 5000000) // 0 start, 5s duration
	expected := int64(5000000)
	if tr.End() != expected {
		t.Errorf("Expected End() = %d, got %d", expected, tr.End())
	}
}

func TestTimerangeOverlaps(t *testing.T) {
	tests := []struct {
		name     string
		tr1      *Timerange
		tr2      *Timerange
		expected bool
	}{
		{
			name:     "完全重叠",
			tr1:      NewTimerange(0, 5000000),
			tr2:      NewTimerange(1000000, 3000000),
			expected: true,
		},
		{
			name:     "部分重叠-左",
			tr1:      NewTimerange(0, 3000000),
			tr2:      NewTimerange(2000000, 3000000),
			expected: true,
		},
		{
			name:     "部分重叠-右",
			tr1:      NewTimerange(2000000, 3000000),
			tr2:      NewTimerange(0, 3000000),
			expected: true,
		},
		{
			name:     "不重叠-左",
			tr1:      NewTimerange(0, 2000000),
			tr2:      NewTimerange(2000000, 2000000),
			expected: false,
		},
		{
			name:     "不重叠-右",
			tr1:      NewTimerange(4000000, 2000000),
			tr2:      NewTimerange(0, 3000000),
			expected: false,
		},
		{
			name:     "连续-不重叠",
			tr1:      NewTimerange(0, 1000000),
			tr2:      NewTimerange(1000000, 1000000),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.tr1.Overlaps(tt.tr2)
			if result != tt.expected {
				t.Errorf("Overlaps() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestTimerangeExportJSON(t *testing.T) {
	tr := NewTimerange(1000000, 2000000)
	json := tr.ExportJSON()

	if json["start"] != int64(1000000) {
		t.Errorf("Expected start = 1000000, got %v", json["start"])
	}
	if json["duration"] != int64(2000000) {
		t.Errorf("Expected duration = 2000000, got %v", json["duration"])
	}
}

// =============================================================================
// Tim (Time Parsing) Tests
// =============================================================================

func TestTimSeconds(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"0s", 0},
		{"1s", 1000000},
		{"5s", 5000000},
		{"0.5s", 500000},
		{"1.5s", 1500000},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Tim(tt.input)
			if result != tt.expected {
				t.Errorf("Tim(%q) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTimComplex(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"1m", 60000000},
		{"1h", 3600000000},
		{"1h1m", 3660000000},
		{"1h1m1s", 3661000000},
		{"1m1s", 61000000},
		{"2h30m", 9000000000},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Tim(tt.input)
			if result != tt.expected {
				t.Errorf("Tim(%q) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTimNegative(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"-1s", -1000000},
		{"-0.5s", -500000},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Tim(tt.input)
			if result != tt.expected {
				t.Errorf("Tim(%q) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTimDirectValues(t *testing.T) {
	// Test int64 directly
	if Tim(int64(1000000)) != 1000000 {
		t.Errorf("Tim(int64) failed")
	}

	// Test float64 directly
	if Tim(float64(1.5)) != 1 {
		t.Errorf("Tim(float64) failed")
	}
}

// =============================================================================
// Trange Tests
// =============================================================================

func TestTrange(t *testing.T) {
	tr := Trange("1s", "2s")
	if tr.Start != 1000000 {
		t.Errorf("Expected Start = 1000000, got %d", tr.Start)
	}
	if tr.Duration != 2000000 {
		t.Errorf("Expected Duration = 2000000, got %d", tr.Duration)
	}
}

func TestTrangeWithMicroseconds(t *testing.T) {
	tr := Trange(0, 5000000)
	if tr.Start != 0 {
		t.Errorf("Expected Start = 0, got %d", tr.Start)
	}
	if tr.Duration != 5000000 {
		t.Errorf("Expected Duration = 5000000, got %d", tr.Duration)
	}
}

// =============================================================================
// FormatDuration Tests
// =============================================================================

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0.00s"},
		{500000, "0.50s"},
		{1000000, "1.00s"},
		{1500000, "1.50s"},
		{60000000, "1m0.00s"},
		{90000000, "1m30.00s"},
		{3661000000, "1h1m1.00s"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := FormatDuration(tt.input)
			if result != tt.expected {
				t.Errorf("FormatDuration(%d) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

// =============================================================================
// ParseSRT Timestamp Tests
// =============================================================================

func TestParseSRTTimestamp(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"00:00:00,000", 0},
		{"00:00:01,000", 1000000},
		{"00:01:00,000", 60000000},
		{"01:00:00,000", 3600000000},
		{"01:30:45,500", 5445500000},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseSRTTimestamp(tt.input)
			if result != tt.expected {
				t.Errorf("ParseSRTTimestamp(%q) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseSRTTimestampInvalid(t *testing.T) {
	tests := []string{
		"",
		"invalid",
		"00:00:00",
		"00:00:00:000",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			result := ParseSRTTimestamp(input)
			if result != 0 {
				t.Errorf("ParseSRTTimestamp(%q) should return 0 for invalid input", input)
			}
		})
	}
}

// =============================================================================
// Constants Tests
// =============================================================================

func TestSECConstant(t *testing.T) {
	if SEC != 1000000 {
		t.Errorf("SEC should be 1000000 (1 second in microseconds), got %d", SEC)
	}
}
