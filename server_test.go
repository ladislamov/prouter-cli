package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testRuleSet(t *testing.T) *RuleSet {
	t.Helper()
	set, err := ParseRules(strings.NewReader("/billing => billing-bot\n/support => support-desk\ndefault => triage\n"))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	return set
}

func TestRouteHandler(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		body        string
		wantStatus  int
		wantHandler string
	}{
		{name: "matched prefix", method: http.MethodPost, body: `{"prompt":"/billing refund"}`, wantStatus: http.StatusOK, wantHandler: "billing-bot"},
		{name: "fallback handler", method: http.MethodPost, body: `{"prompt":"just thinking out loud"}`, wantStatus: http.StatusOK, wantHandler: "triage"},
		{name: "broken json", method: http.MethodPost, body: `{"prompt":`, wantStatus: http.StatusBadRequest},
		{name: "empty prompt", method: http.MethodPost, body: `{"prompt":""}`, wantStatus: http.StatusBadRequest},
		{name: "wrong method", method: http.MethodGet, body: "", wantStatus: http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(newRouteHandler(testRuleSet(t), nil))
			defer srv.Close()
			req, err := http.NewRequest(tc.method, srv.URL+"/route", strings.NewReader(tc.body))
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatalf("do: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if tc.wantHandler == "" {
				return
			}
			var got Decision
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Handler != tc.wantHandler {
				t.Fatalf("handler = %q, want %q", got.Handler, tc.wantHandler)
			}
		})
	}
}

func TestJournalRecordsDecision(t *testing.T) {
	var buf bytes.Buffer
	d := NewDecision(testRuleSet(t), "/billing refund", time.Unix(0, 0))
	if err := NewJournal(&buf).Record(d); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if strings.Count(buf.String(), "\n") != 1 {
		t.Fatalf("journal lines = %q", buf.String())
	}
	if !strings.Contains(buf.String(), `"handler":"billing-bot"`) {
		t.Fatalf("journal entry missing handler: %q", buf.String())
	}
}

func TestHealthz(t *testing.T) {
	srv := httptest.NewServer(newRouteHandler(testRuleSet(t), nil))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}
