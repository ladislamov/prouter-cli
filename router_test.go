package main

import (
	"strings"
	"testing"
)

func TestParseRules(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     int
		fallback string
	}{
		{name: "simple", input: "/a => one\n/b => two\n", want: 2},
		{name: "comments and blanks", input: "# routes\n\n/a => one\n; note\n", want: 1},
		{name: "default keyword", input: "/a => one\ndefault => triage\n", want: 1, fallback: "triage"},
		{name: "star fallback", input: "* => triage\n", want: 0, fallback: "triage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			set, err := ParseRules(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("ParseRules: %v", err)
			}
			if len(set.Rules) != tc.want {
				t.Fatalf("rules = %d, want %d", len(set.Rules), tc.want)
			}
			if set.Fallback != tc.fallback {
				t.Fatalf("fallback = %q, want %q", set.Fallback, tc.fallback)
			}
		})
	}
}

func TestParseRulesErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "missing arrow", input: "/a one\n"},
		{name: "empty handler", input: "/a =>\n"},
		{name: "empty prefix", input: "=> one\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseRules(strings.NewReader(tc.input)); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestMatch(t *testing.T) {
	set := &RuleSet{
		Rules: []Rule{
			{Prefix: "/sup", Handler: "support"},
			{Prefix: "/support/billing", Handler: "billing"},
			{Prefix: "/support", Handler: "support-desk"},
		},
		Fallback: "triage",
	}
	tests := []struct {
		name    string
		prompt  string
		handler string
		prefix  string
	}{
		{name: "longest wins", prompt: "/support/billing refund", handler: "billing", prefix: "/support/billing"},
		{name: "middle prefix", prompt: "/support please", handler: "support-desk", prefix: "/support"},
		{name: "short prefix", prompt: "/sup now", handler: "support", prefix: "/sup"},
		{name: "fallback", prompt: "hello there", handler: "triage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler, rule := set.HandlerFor(tc.prompt)
			if handler != tc.handler {
				t.Fatalf("handler = %q, want %q", handler, tc.handler)
			}
			gotPrefix := ""
			if rule != nil {
				gotPrefix = rule.Prefix
			}
			if gotPrefix != tc.prefix {
				t.Fatalf("prefix = %q, want %q", gotPrefix, tc.prefix)
			}
		})
	}
}

func TestMatchWithoutFallback(t *testing.T) {
	set := &RuleSet{Rules: []Rule{{Prefix: "/a", Handler: "a"}}}
	handler, rule := set.HandlerFor("nope")
	if handler != "" || rule != nil {
		t.Fatalf("got %q, %v; want an empty result", handler, rule)
	}
}
