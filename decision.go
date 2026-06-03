package main

import (
	"encoding/json"
	"io"
	"sync"
	"time"
)

// Decision is one routing outcome, shaped for JSON output.
type Decision struct {
	Prompt   string `json:"prompt"`
	Handler  string `json:"handler"`
	Prefix   string `json:"prefix,omitempty"`
	Fallback bool   `json:"fallback"`
	At       string `json:"at"`
}

// NewDecision resolves prompt against set and stamps the result.
func NewDecision(set *RuleSet, prompt string, now time.Time) Decision {
	handler, rule := set.HandlerFor(prompt)
	d := Decision{
		Prompt:  prompt,
		Handler: handler,
		At:      now.UTC().Format(time.RFC3339),
	}
	if rule != nil {
		d.Prefix = rule.Prefix
	} else {
		d.Fallback = handler != ""
	}
	return d
}

// Journal appends decisions as JSON lines.
type Journal struct {
	mu sync.Mutex
	w  io.Writer
}

// NewJournal wraps w in a Journal.
func NewJournal(w io.Writer) *Journal { return &Journal{w: w} }

// Record writes one decision followed by a newline.
func (j *Journal) Record(d Decision) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	blob, err := json.Marshal(d)
	if err != nil {
		return err
	}
	blob = append(blob, '\n')
	_, err = j.w.Write(blob)
	return err
}
