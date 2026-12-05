package timezone

import (
	"testing"
	"time"
)

func TestAddLocation(t *testing.T) {
	s := &System{locations: make(map[string]*Location)}

	err := s.AddLocation(&Location{Name: "Testville", IanaName: "Europe/London", Offset: 0})
	if err != nil {
		t.Fatalf("AddLocation() error = %v", err)
	}

	loc, err := s.GetLocation("testville")
	if err != nil {
		t.Fatalf("GetLocation() error = %v", err)
	}
	if loc.Name != "Testville" || loc.IanaName != "Europe/London" || loc.Offset != 0 {
		t.Errorf("GetLocation() = %+v, want Testville Europe/London 0", loc)
	}

	tests := []struct {
		name string
		loc  Location
	}{
		{"empty name", Location{"", "Europe/London", 0}},
		{"invalid IANA", Location{"Bad", "Not/A/Zone", 0}},
		{"offset too low", Location{"Bad", "Europe/London", -13}},
		{"offset too high", Location{"Bad", "Europe/London", 15}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.AddLocation(&tt.loc); err == nil {
				t.Error("AddLocation() error = nil, want error")
			}
		})
	}
}

func TestGetLocation(t *testing.T) {
	s := NewSystem()
	
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"London", false},
		{"Singapore", false},
		{"Tokyo", false},
		{"New York", false},
		{"Unknown City", true},
	}
	
	for _, tt := range tests {
		_, err := s.GetLocation(tt.name)
		if (err != nil) != tt.wantErr {
			t.Errorf("GetLocation(%q) error = %v, wantErr %v", tt.name, err, tt.wantErr)
		}
	}
}

func TestGetOffset(t *testing.T) {
	s := NewSystem()
	
	tests := []struct {
		from     string
		to       string
		expected int
	}{
		{"London", "Singapore", 8},
		{"Singapore", "London", -8},
		{"New York", "London", 5},
		{"Tokyo", "London", -9},
	}
	
	for _, tt := range tests {
		offset, err := s.GetOffset(tt.from, tt.to)
		if err != nil {
			t.Errorf("GetOffset(%q, %q) error = %v", tt.from, tt.to, err)
			continue
		}
		
		if offset != tt.expected {
			t.Errorf("GetOffset(%q, %q) = %d, want %d", tt.from, tt.to, offset, tt.expected)
		}
	}
}

func TestConvertTime(t *testing.T) {
	s := NewSystem()
	
	// 10:00 in London
	londonTime := time.Date(2025, 11, 1, 10, 0, 0, 0, time.UTC)
	
	result, err := s.ConvertTime(londonTime, "London", "Singapore")
	if err != nil {
		t.Fatalf("ConvertTime failed: %v", err)
	}
	
	// Should be 18:00 in Singapore (8 hours ahead)
	expected := time.Date(2025, 11, 1, 18, 0, 0, 0, time.UTC)
	if !result.Equal(expected) {
		t.Errorf("ConvertTime got %v, want %v", result, expected)
	}
}

func TestParseTimeString(t *testing.T) {
	tests := []struct {
		input       string
		expectedHour int
		expectedMin  int
		wantErr     bool
	}{
		{"10:00", 10, 0, false},
		{"14:30", 14, 30, false},
		{"9:45", 9, 45, false},
		{"invalid", 0, 0, true},
	}
	
	for _, tt := range tests {
		result, err := ParseTimeString(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseTimeString(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		
		if !tt.wantErr {
			if result.Hour() != tt.expectedHour || result.Minute() != tt.expectedMin {
				t.Errorf("ParseTimeString(%q) = %02d:%02d, want %02d:%02d",
					tt.input, result.Hour(), result.Minute(), tt.expectedHour, tt.expectedMin)
			}
		}
	}
}

func TestTimezoneAbbreviations(t *testing.T) {
	s := NewSystem()
	
	tests := []struct {
		abbr     string
		wantErr  bool
		wantOffset int
	}{
		{"UTC", false, 0},
		{"GMT", false, 0},
		{"EST", false, -5},
		{"PST", false, -8},
		{"CST", false, -6},
		{"MST", false, -7},
		{"CET", false, 1},
		{"JST", false, 9},
		{"AEST", false, 10},
		{"NZST", false, 12},
		{"INVALID", true, 0},
	}
	
	for _, tt := range tests {
		loc, err := s.GetLocation(tt.abbr)
		if (err != nil) != tt.wantErr {
			t.Errorf("GetLocation(%q) error = %v, wantErr %v", tt.abbr, err, tt.wantErr)
			continue
		}
		
		if !tt.wantErr {
			if loc.Offset != tt.wantOffset {
				t.Errorf("GetLocation(%q) offset = %d, want %d", tt.abbr, loc.Offset, tt.wantOffset)
			}
		}
	}
}

func TestTimezoneConversionWithAbbreviations(t *testing.T) {
	s := NewSystem()
	
	tests := []struct {
		from     string
		to       string
		expected int
	}{
		{"EST", "UTC", 5},
		{"PST", "EST", 3},
		{"UTC", "JST", 9},
		{"CET", "PST", -9},
	}
	
	for _, tt := range tests {
		offset, err := s.GetOffset(tt.from, tt.to)
		if err != nil {
			t.Errorf("GetOffset(%q, %q) error = %v", tt.from, tt.to, err)
			continue
		}
		
		if offset != tt.expected {
			t.Errorf("GetOffset(%q, %q) = %d, want %d", tt.from, tt.to, offset, tt.expected)
		}
	}
}
