package main

import (
	"reflect"
	"testing"
)

func TestOrderedArgs(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "flag after value",
			input: []string{"1987", "--to", "roman"},
			want:  []string{"--to", "roman", "--", "1987"},
		},
		{
			name:  "equals form",
			input: []string{"--to=roman", "1987"},
			want:  []string{"--to=roman", "--", "1987"},
		},
		{
			name:  "no flags",
			input: []string{"42"},
			want:  []string{"--", "42"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := orderedArgs(test.input)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("orderedArgs(%v) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}
