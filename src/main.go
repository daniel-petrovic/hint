package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hint/src/engine"
	"hint/src/metadata"
	"hint/src/ui"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "complete":
		cmdComplete(os.Args[2:])
	case "suggest":
		cmdSuggest(os.Args[2:])
	case "commands":
		cmdCommands(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		// convenience: treat as line for completion
		if strings.HasPrefix(os.Args[1], "-") {
			usage()
			os.Exit(2)
		}
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "hint - context-aware terminal command assistant")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  hint complete --line STRING [--cursor N] [--format json|text]")
	fmt.Fprintln(os.Stderr, "  hint suggest  --line STRING [--cursor N]   # interactive picker (TTY)")
	fmt.Fprintln(os.Stderr, "  hint commands")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Shell integration scripts: integrations/bash/hint.bash, integrations/zsh/hint.zsh")
}

func dataDir() string {
	if v := os.Getenv("HINT_DATA_DIR"); v != "" {
		return v
	}
	// next to executable
	exe, err := os.Executable()
	if err == nil {
		d := filepath.Join(filepath.Dir(exe), "data")
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
		// repo layout: exe in bin/ or root
		d2 := filepath.Join(filepath.Dir(exe), "..", "data")
		if st, err := os.Stat(d2); err == nil && st.IsDir() {
			return d2
		}
	}
	// cwd fallback
	if st, err := os.Stat("data"); err == nil && st.IsDir() {
		return "data"
	}
	// source-relative fallback for `go run`
	return "data"
}

func loadStore() *metadata.Store {
	s, err := metadata.LoadDir(dataDir())
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: load metadata:", err)
		os.Exit(1)
	}
	return s
}

func cmdComplete(args []string) {
	fs := flag.NewFlagSet("complete", flag.ExitOnError)
	line := fs.String("line", "", "command line")
	cursor := fs.Int("cursor", -1, "cursor position (bytes)")
	format := fs.String("format", "json", "output format: json|text")
	_ = fs.Parse(args)
	if *cursor < 0 {
		*cursor = len(*line)
	}
	store := loadStore()
	res := engine.Complete(store, *line, *cursor)
	switch *format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	case "text":
		for _, s := range res.Suggestions {
			if s.Description != "" {
				fmt.Printf("%s\t%s\n", s.Value, s.Description)
			} else {
				fmt.Println(s.Value)
			}
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown format:", *format)
		os.Exit(2)
	}
}

func cmdSuggest(args []string) {
	fs := flag.NewFlagSet("suggest", flag.ExitOnError)
	line := fs.String("line", "", "command line")
	cursor := fs.Int("cursor", -1, "cursor position (bytes)")
	_ = fs.Parse(args)
	if *cursor < 0 {
		*cursor = len(*line)
	}
	store := loadStore()
	sel, ok, err := ui.Pick(store, *line, *cursor)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint:", err)
		os.Exit(1)
	}
	if !ok {
		os.Exit(1)
	}
	// print the selected value only (shell integration consumes this)
	fmt.Print(sel)
}

func cmdCommands(args []string) {
	fs := flag.NewFlagSet("commands", flag.ExitOnError)
	_ = fs.Parse(args)
	store := loadStore()
	names := make([]string, 0, len(store.Commands))
	for name := range store.Commands {
		names = append(names, name)
	}
	sortStrings(names)
	for _, name := range names {
		c := store.Commands[name]
		fmt.Printf("%s\t%s\n", name, c.Description)
	}
}

func sortStrings(s []string) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}
