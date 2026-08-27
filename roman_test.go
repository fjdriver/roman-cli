package main

import (
	"bytes"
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

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		code    int
		out     string
		errPart string
	}{
		{"integer to roman", []string{"1987", "--to", "roman"}, 0, "MCMLXXXVII\n", ""},
		{"roman to integer", []string{"MCMLXXXVII", "--to", "int"}, 0, "1987\n", ""},
		{"default target", []string{"42"}, 0, "XLII\n", ""},
		{"bad integer", []string{"abc", "--to", "roman"}, 1, "", "invalid integer"},
		{"bad numeral", []string{"IIII", "--to", "int"}, 1, "", "non-canonical numeral"},
		{"missing value", []string{"--to", "roman"}, 2, "", "expected exactly one value"},
		{"bad target", []string{"12", "--to", "hex"}, 2, "", "unknown output format"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			if code != test.code {
				t.Fatalf("run(%v) code = %d, want %d", test.args, code, test.code)
			}
			if stdout.String() != test.out {
				t.Fatalf("run(%v) stdout = %q, want %q", test.args, stdout.String(), test.out)
			}
			if test.errPart != "" && !strings.Contains(stderr.String(), test.errPart) {
				t.Fatalf("run(%v) stderr = %q, want substring %q", test.args, stderr.String(), test.errPart)
			}
		})
	}
}
