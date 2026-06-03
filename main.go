package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const usage = `prouter routes prompt requests to named handlers.

usage:
  prouter check --rules routes.ini
  prouter route --rules routes.ini --prompt "..." [--log decisions.jsonl]
  prouter serve --rules routes.ini [--addr 127.0.0.1:8080] [--log decisions.jsonl]
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "prouter:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("missing subcommand")
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "route":
		return runRoute(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func runCheck(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rules := fs.String("rules", "routes.ini", "path to routes.ini")
	if err := fs.Parse(args); err != nil {
		return err
	}
	set, err := LoadRules(*rules)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%d rules, fallback %q\n", len(set.Rules), set.Fallback)
	return nil
}

func runRoute(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("route", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rules := fs.String("rules", "routes.ini", "path to routes.ini")
	prompt := fs.String("prompt", "", "prompt text to route")
	logPath := fs.String("log", "", "append decisions to this jsonl file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *prompt == "" {
		return fmt.Errorf("route: --prompt is required")
	}
	set, err := LoadRules(*rules)
	if err != nil {
		return err
	}
	d := NewDecision(set, *prompt, time.Now())
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		if err := NewJournal(f).Record(d); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(d)
}

func runServe(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rules := fs.String("rules", "routes.ini", "path to routes.ini")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	logPath := fs.String("log", "", "append decisions to this jsonl file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	set, err := LoadRules(*rules)
	if err != nil {
		return err
	}
	var journal *Journal
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		journal = NewJournal(f)
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newRouteHandler(set, journal),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(stdout, "listening on %s with %d rules\n", *addr, len(set.Rules))
	return srv.ListenAndServe()
}

func newRouteHandler(set *RuleSet, journal *Journal) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/route", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Prompt string `json:"prompt"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if body.Prompt == "" {
			http.Error(w, "prompt is required", http.StatusBadRequest)
			return
		}
		d := NewDecision(set, body.Prompt, time.Now())
		if journal != nil {
			if err := journal.Record(d); err != nil {
				http.Error(w, "decision log write failed", http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(d)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok\n")
	})
	return mux
}
