package validator

import "testing"

func TestValidateCategory(t *testing.T) {
	if got, err := ValidateCategory("  餐饮  "); err != nil || got != "餐饮" {
		t.Fatalf("ValidateCategory(餐饮) = %q, %v", got, err)
	}
	for _, invalid := range []string{"", "   ", "a\nb", string([]byte{0xff, 0xfe})} {
		if _, err := ValidateCategory(invalid); err == nil {
			t.Fatalf("ValidateCategory(%q) should fail", invalid)
		}
	}
}

func TestValidateDate(t *testing.T) {
	if got, err := ValidateDate("2026-08-16"); err != nil || got != "2026-08-16" {
		t.Fatalf("ValidateDate(2026-08-16) = %q, %v", got, err)
	}
	for _, invalid := range []string{"2026-2-3", "2026-13-01", "2026-02-30", "2026/08/16"} {
		if _, err := ValidateDate(invalid); err == nil {
			t.Fatalf("ValidateDate(%q) should fail", invalid)
		}
	}
}

func TestValidateMonth(t *testing.T) {
	if got, err := ValidateMonth("2026-08"); err != nil || got != "2026-08" {
		t.Fatalf("ValidateMonth(2026-08) = %q, %v", got, err)
	}
	for _, invalid := range []string{"", "2026-8", "2026-13", "202608"} {
		if _, err := ValidateMonth(invalid); err == nil {
			t.Fatalf("ValidateMonth(%q) should fail", invalid)
		}
	}
}
