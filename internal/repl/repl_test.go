package repl

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	testCases := map[string]struct{
		input string
		want []string
	}{
		"simple": {input: "Hello WORLD!", want: []string{"hello","world!"}},
		"leading_space": {input: " Hello WORLD!", want: []string{"hello","world!"}},
		"tailing_space": {input: "Hello WORLD! ", want: []string{"hello","world!"}},
		"double_space": {input: "Hello  WORLD!", want: []string{"hello","world!"}},
		"only_spaces": {input: " ", want: []string{""}},
		"empty": {input: "", want: []string{""}},
	}
	
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := CleanInput(tc.input)
			if !slices.Equal(tc.want, got) {
				t.Fatalf("expected: %v, got: %v", tc.want, got)
			}
		})
	}		
}
