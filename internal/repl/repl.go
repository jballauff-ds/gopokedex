package repl

import (
	"strings"
)

func CleanInput(text string) []string {
	split := strings.Split(text, " ")
	out := []string{}
	for i := range split {
		if split[i] == "" {
			continue
		}
		out = append(out, strings.ToLower(strings.TrimSpace(split[i])))
	}
	if len(out) < 1 {
		out = append(out, "")
	}
	return out
}
