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
  prouter route --rules routes.ini --prompt "..."
  prouter serve --rules routes.ini [--addr 127.0.0.1:8080]
`

type decision struct {
	Prompt  string `json:"prompt"`
	Handler string `json:"handler"`
	Prefix  string `json:"prefix,omitempty"`
	At      string `json:"at"`
}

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

func decide(set *RuleSet, prompt string) decision {
	handler, rule := set.HandlerFor(prompt)
	d := decision{
		Prompt:  prompt,
		Handler: handler,
		At:      time.Now().UTC().Format(time.RFC3339),
	}
	if rule != nil {
		d.Prefix = rule.Prefix
	}
	return d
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
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(decide(set, *prompt))
}

func runServe(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rules := fs.String("rules", "routes.ini", "path to routes.ini")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	set, err := LoadRules(*rules)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newRouteHandler(set),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(stdout, "listening on %s with %d rules\n", *addr, len(set.Rules))
	return srv.ListenAndServe()
}

func newRouteHandler(set *RuleSet) http.Handler {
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
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(decide(set, body.Prompt))
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok\n")
	})
	return mux
}
