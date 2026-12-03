package domain

import "testing"

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{
		// Sri Lanka, every common way of writing it.
		"0771234567":        "+94771234567",
		"077 123 4567":      "+94771234567",
		"77 123 4567":       "+94771234567",
		"94771234567":       "+94771234567",
		"+94 77 123 4567":   "+94771234567",
		"0094 77 123 4567":  "+94771234567",
		"(077) 123-4567":    "+94771234567",
		"0112345678":        "+94112345678", // Colombo landline
		// China and India, with the country code.
		"+86 138 0013 8000": "+8613800138000",
		"0086 13800138000":  "+8613800138000",
		"8613800138000":     "+8613800138000",
		"+91 98765 43210":   "+919876543210",
		"919876543210":      "+919876543210",
		// Elsewhere, with + or 00.
		"+44 7911 123456":   "+447911123456",
		"0065 9123 4567":    "+6591234567",
	}
	for in, want := range ok {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("%q → %q, %v; want %q", in, got, err, want)
		}
	}
	bad := map[string]string{
		"":                 "empty",
		"13800138000":      "Chinese local without +86 (would be mistaken for Sri Lanka)",
		"9876543210":       "Indian local without +91",
		"+94 77 123 456":   "Sri Lanka too short",
		"+94 077 123 4567": "Sri Lanka with the trunk 0 after +94",
		"+86 2345 6789":    "China not a mobile",
		"+91 12345 67890":  "India must start 6–9",
		"+1 23":            "too short",
		"12345":            "nonsense",
	}
	for in, why := range bad {
		if got, err := NormalizePhone(in); err == nil {
			t.Errorf("%q (%s) accepted as %q", in, why, got)
		}
	}
}
