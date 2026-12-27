package engine

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"hint/src/metadata"
)

type Suggestion struct {
	Value       string   `json:"value"`
	Display     string   `json:"display"`
	Description string   `json:"description,omitempty"`
	Argument    string   `json:"argument,omitempty"`
	Examples    []string `json:"examples,omitempty"`
	Warning     string   `json:"warning,omitempty"`
	Kind        string   `json:"kind"` // option|value|file|command
	Short       string   `json:"short,omitempty"`
	Long        string   `json:"long,omitempty"`
}

type Result struct {
	Command     string       `json:"command"`
	Context     ContextKind  `json:"context"`
	Option      string       `json:"option,omitempty"`
	Suggestions []Suggestion `json:"suggestions"`
}

func Complete(store *metadata.Store, line string, cursor int) Result {
	p := ParseLine(line, cursor)
	res := Result{Command: p.Command, Context: p.Kind}
	cmd, ok := store.Get(p.Command)
	if !ok {
		// command name completion
		if p.Kind == ContextCommand {
			q := strings.ToLower(p.CurrentToken)
			names := make([]string, 0, len(store.Commands))
			for n := range store.Commands {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				if q == "" || strings.HasPrefix(n, q) {
					c := store.Commands[n]
					res.Suggestions = append(res.Suggestions, Suggestion{Value: n, Display: n, Description: c.Description, Kind: "command"})
				}
			}
		}
		return res
	}

	switch p.Kind {
	case ContextOption:
		// If the token is an exact option that takes an argument, show its values.
		if opt := findOption(cmd, p.CurrentToken); opt != nil && opt.Argument != "" && (p.CurrentToken == opt.Short || p.CurrentToken == opt.Long) {
			res.Context = ContextOptionValue
			res.Option = p.CurrentToken
			vals := valueSuggestions(cmd, p.CurrentToken, "")
			// Prefix with option name so shell insertion replaces the option token cleanly.
			for i := range vals {
				if vals[i].Kind == "value" {
					vals[i].Value = p.CurrentToken + " " + vals[i].Value
				}
			}
			res.Suggestions = vals
			break
		}
		res.Suggestions = optionSuggestions(cmd, p.CurrentToken, p.UsedOptions)
	case ContextOptionValue:
		res.Option = p.OptionName
		opt := findOption(cmd, p.OptionName)
		if opt != nil && opt.Argument == "" {
			// option takes no value; show normal option suggestions / file suggestions
			if p.CurrentToken != "" && !strings.HasPrefix(p.CurrentToken, "-") {
				res.Suggestions = fileSuggestions(p.CurrentToken)
				res.Context = "arg"
			} else {
				res.Suggestions = optionSuggestions(cmd, p.CurrentToken, p.UsedOptions)
				res.Context = ContextOption
			}
			break
		}
		res.Suggestions = valueSuggestions(cmd, p.OptionName, p.CurrentToken)
	case ContextCommand:
		// unlikely since command exists, but offer command itself
		res.Suggestions = []Suggestion{{Value: cmd.Name, Display: cmd.Name, Description: cmd.Description, Kind: "command"}}
	default:
		// generic arg position: if user typed something not starting with '-', offer file completions
		if p.CurrentToken != "" && !strings.HasPrefix(p.CurrentToken, "-") {
			res.Suggestions = fileSuggestions(p.CurrentToken)
			res.Context = "arg"
		} else {
			res.Suggestions = optionSuggestions(cmd, "", p.UsedOptions)
			res.Context = ContextOption
		}
	}
	return res
}

func findOption(cmd *metadata.Command, name string) *metadata.Option {
	for i := range cmd.Options {
		if cmd.Options[i].MatchesName(name) {
			return &cmd.Options[i]
		}
	}
	return nil
}

func optionSuggestions(cmd *metadata.Command, prefix string, used map[string]bool) []Suggestion {
	unused := []Suggestion{}
	usedList := []Suggestion{}
	prefix = strings.ToLower(prefix)
	for _, o := range cmd.Options {
		already := (o.Short != "" && used[o.Short]) || (o.Long != "" && used[o.Long])
		candidates := []string{}
		if o.Short != "" {
			candidates = append(candidates, o.Short)
		}
		if o.Long != "" {
			candidates = append(candidates, o.Long)
		}
		matched := prefix == "" || prefix == "-"
		val := o.Primary()
		for _, c := range candidates {
			if strings.HasPrefix(strings.ToLower(c), prefix) {
				matched = true
				val = c
				break
			}
		}
		if !matched {
			continue
		}
		desc := o.Description
		if already {
			desc = "[used] " + desc
		}
		s := Suggestion{
			Value:       val,
			Display:     o.Label(),
			Description: desc,
			Argument:    o.Argument,
			Examples:    o.Examples,
			Warning:     o.Warning,
			Kind:        "option",
			Short:       o.Short,
			Long:        o.Long,
		}
		if already && (prefix == "" || prefix == "-" || prefix == "--") {
			usedList = append(usedList, s)
		} else {
			unused = append(unused, s)
		}
	}
	return append(unused, usedList...)
}

func valueSuggestions(cmd *metadata.Command, optName string, prefix string) []Suggestion {
	opt := findOption(cmd, optName)
	if opt == nil {
		return fileSuggestions(prefix)
	}
	out := []Suggestion{}
	low := strings.ToLower(prefix)
	// curated examples as values
	for _, ex := range opt.Examples {
		if prefix == "" || strings.HasPrefix(strings.ToLower(ex), low) {
			out = append(out, Suggestion{Value: ex, Display: ex, Description: "example value for " + opt.Label(), Argument: opt.Argument, Kind: "value"})
		}
	}
	// file-like args
	if looksLikeFileArg(opt.Argument) || len(out) == 0 && opt.Argument != "" && isFileishName(opt.Argument) {
		out = append(out, fileSuggestions(prefix)...)
	}
	// if no examples and not file arg, offer a hint placeholder
	if len(out) == 0 && opt.Argument != "" {
		out = append(out, Suggestion{Value: prefix, Display: "<" + opt.Argument + ">", Description: opt.Description, Argument: opt.Argument, Kind: "value"})
	}
	return dedupeSuggestions(out)
}

func looksLikeFileArg(arg string) bool {
	a := strings.ToUpper(arg)
	return strings.Contains(a, "FILE") || strings.Contains(a, "DIR") || strings.Contains(a, "PATH") || strings.Contains(a, "ARCHIVE") || strings.Contains(a, "IDENTITY")
}
func isFileishName(arg string) bool {
	a := strings.ToLower(arg)
	return a == "script" || a == "command"
}

func fileSuggestions(prefix string) []Suggestion {
	dir := "."
	base := prefix
	if prefix == "" {
		dir = "."
		base = ""
	} else if strings.HasSuffix(prefix, "/") {
		dir = prefix
		base = ""
	} else {
		d := filepath.Dir(prefix)
		b := filepath.Base(prefix)
		if d != "." || strings.Contains(prefix, "/") {
			dir = d
			base = b
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := []Suggestion{}
	low := strings.ToLower(base)
	for _, e := range entries {
		name := e.Name()
		if base != "" && !strings.HasPrefix(strings.ToLower(name), low) {
			continue
		}
		val := name
		if dir != "." {
			val = filepath.Join(dir, name)
		} else if strings.Contains(prefix, "/") {
			val = filepath.Join(filepath.Dir(prefix), name)
		}
		if e.IsDir() {
			val += "/"
		}
		kind := "file"
		desc := "file"
		if e.IsDir() {
			desc = "directory"
		}
		out = append(out, Suggestion{Value: val, Display: val, Description: desc, Kind: kind})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Display < out[j].Display })
	if len(out) > 50 {
		out = out[:50]
	}
	return out
}

func dedupeSuggestions(in []Suggestion) []Suggestion {
	seen := map[string]bool{}
	out := make([]Suggestion, 0, len(in))
	for _, s := range in {
		k := s.Kind + "|" + s.Value + "|" + s.Display
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	return out
}
