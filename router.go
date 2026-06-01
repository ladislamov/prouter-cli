package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Rule maps one prompt prefix to a named handler.
type Rule struct {
	Prefix  string
	Handler string
	Line    int
}

// RuleSet holds the parsed rules plus an optional fallback handler.
type RuleSet struct {
	Rules    []Rule
	Fallback string
}

// ErrNoRules is returned when a file carries no rules and no fallback.
var ErrNoRules = errors.New("no rules defined")

// ParseRules reads "prefix => handler" lines, skipping blanks and # or ; comments.
func ParseRules(r io.Reader) (*RuleSet, error) {
	set := &RuleSet{}
	scanner := bufio.NewScanner(r)
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, ";") {
			continue
		}
		left, right, ok := strings.Cut(raw, "=>")
		if !ok {
			return nil, fmt.Errorf("line %d: expected 'prefix => handler'", line)
		}
		prefix := strings.TrimSpace(left)
		handler := strings.TrimSpace(right)
		if prefix == "" {
			return nil, fmt.Errorf("line %d: prefix is empty", line)
		}
		if handler == "" {
			return nil, fmt.Errorf("line %d: handler is empty", line)
		}
		if prefix == "default" || prefix == "*" {
			set.Fallback = handler
			continue
		}
		set.Rules = append(set.Rules, Rule{Prefix: prefix, Handler: handler, Line: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(set.Rules) == 0 && set.Fallback == "" {
		return nil, ErrNoRules
	}
	return set, nil
}

// LoadRules opens path and parses it.
func LoadRules(path string) (*RuleSet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseRules(f)
}

// Match returns the longest prefix that prompt starts with.
func (s *RuleSet) Match(prompt string) (Rule, bool) {
	var best Rule
	found := false
	for _, rule := range s.Rules {
		if !strings.HasPrefix(prompt, rule.Prefix) {
			continue
		}
		if !found || len(rule.Prefix) > len(best.Prefix) {
			best = rule
			found = true
		}
	}
	return best, found
}

// HandlerFor resolves the handler name and the rule behind it, if any.
func (s *RuleSet) HandlerFor(prompt string) (string, *Rule) {
	rule, ok := s.Match(prompt)
	if ok {
		return rule.Handler, &rule
	}
	if s.Fallback != "" {
		return s.Fallback, nil
	}
	return "", nil
}
