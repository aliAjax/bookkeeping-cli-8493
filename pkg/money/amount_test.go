package money

import "testing"

func TestParseValidAmounts(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"120.50", "120.50"},
		{"+120.5", "120.50"},
		{"-38", "-38.00"},
		{"0.01", "0.01"},
		{"-0.01", "-0.01"},
	}

	for _, tt := range tests {
		got, err := Parse(tt.input)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", tt.input, err)
		}
		if got.String() != tt.want {
			t.Fatalf("Parse(%q) = %s, want %s", tt.input, got.String(), tt.want)
		}
	}
}

func TestParseInvalidAmounts(t *testing.T) {
	tests := []string{
		"",
		"0",
		"0.00",
		"12.345",
		"abc",
		"12a",
		"1,000",
		"--1",
	}

	for _, tt := range tests {
		if _, err := Parse(tt); err == nil {
			t.Fatalf("Parse(%q) should fail", tt)
		}
	}
}

func TestAmountJSONRoundTrip(t *testing.T) {
	value, _ := Parse("-128.45")
	data, err := value.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var decoded Amount
	if err := decoded.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if decoded != value {
		t.Fatalf("round trip = %s, want %s", decoded.String(), value.String())
	}
}
