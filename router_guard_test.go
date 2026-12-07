package main

import (
	"strings"
	"testing"
)

func TestParseRulesCommentsOnly(t *testing.T) {
	input := "# nothing but comments\n; and this one\n\n"
	_, err := ParseRules(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected an error for a rules file without rules")
	}
	if !strings.Contains(err.Error(), "no rules") {
		t.Fatalf("unexpected error: %v", err)
	}
}
