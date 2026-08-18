package main

import (
	"errors"
	"strings"
	"testing"
)

func TestIntToRoman(t *testing.T) {
	tests := []struct {
		value int
		want  string
	}{
		{1, "I"},
		{4, "IV"},
		{9, "IX"},
		{14, "XIV"},
		{40, "XL"},
		{90, "XC"},
		{400, "CD"},
		{1987, "MCMLXXXVII"},
		{3999, "MMMCMXCIX"},
	}
	for _, test := range tests {
		got, err := IntToRoman(test.value)
		if err != nil {
			t.Fatalf("IntToRoman(%d) returned error: %v", test.value, err)
		}
		if got != test.want {
			t.Fatalf("IntToRoman(%d) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestIntToRomanRange(t *testing.T) {
	for _, value := range []int{-1, 0, 4000} {
		_, err := IntToRoman(value)
		if !errors.Is(err, errNumeralRange) {
			t.Fatalf("IntToRoman(%d) error = %v, want range error", value, err)
		}
	}
}

func TestRomanToInt(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"I", 1},
		{"IV", 4},
		{"IX", 9},
		{"XIV", 14},
		{"XL", 40},
		{"XC", 90},
		{"CD", 400},
		{"MCMLXXXVII", 1987},
		{"MMMCMXCIX", 3999},
	}
	for _, test := range tests {
		got, err := RomanToInt(test.input)
		if err != nil {
			t.Fatalf("RomanToInt(%q) returned error: %v", test.input, err)
		}
		if got != test.want {
			t.Fatalf("RomanToInt(%q) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestRomanToIntRejectsBadInput(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", "empty numeral"},
		{"IIII", "non-canonical numeral"},
		{"VX", "non-canonical numeral"},
		{"IM", "non-canonical numeral"},
		{"ABC", "invalid numeral"},
		{"iv", "invalid numeral"},
		{"MMMM", "numeral out of range"},
	}
	for _, test := range tests {
		_, err := RomanToInt(test.input)
		if err == nil {
			t.Fatalf("RomanToInt(%q) returned nil error", test.input)
		}
		if !strings.Contains(err.Error(), test.want) {
			t.Fatalf("RomanToInt(%q) error = %q, want substring %q", test.input, err, test.want)
		}
	}
}
