package main

import (
	"errors"
	"fmt"
	"strings"
)

const (
	minRomanValue = 1
	maxRomanValue = 3999
)

var (
	errEmptyNumeral = errors.New("empty numeral")
	errNumeralRange = errors.New("numeral out of range")
)

type romanEntry struct {
	value  int
	symbol string
}

var romanTable = []romanEntry{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

// IntToRoman converts an integer in 1..3999 to canonical Roman numerals.
func IntToRoman(value int) (string, error) {
	if value < minRomanValue || value > maxRomanValue {
		return "", fmt.Errorf("%w: %d", errNumeralRange, value)
	}
	var out strings.Builder
	for _, entry := range romanTable {
		for value >= entry.value {
			out.WriteString(entry.symbol)
			value -= entry.value
		}
	}
	return out.String(), nil
}

// RomanToInt parses a canonical uppercase Roman numeral.
func RomanToInt(numeral string) (int, error) {
	if numeral == "" {
		return 0, errEmptyNumeral
	}
	total := 0
	for pos := 0; pos < len(numeral); {
		matched := false
		for _, entry := range romanTable {
			if strings.HasPrefix(numeral[pos:], entry.symbol) {
				total += entry.value
				pos += len(entry.symbol)
				matched = true
				break
			}
		}
		if !matched {
			return 0, fmt.Errorf("invalid numeral %q", numeral)
		}
	}
	if total < minRomanValue || total > maxRomanValue {
		return 0, fmt.Errorf("%w: %d", errNumeralRange, total)
	}
	canonical, err := IntToRoman(total)
	if err != nil {
		return 0, err
	}
	if canonical != numeral {
		return 0, fmt.Errorf("non-canonical numeral %q", numeral)
	}
	return total, nil
}
