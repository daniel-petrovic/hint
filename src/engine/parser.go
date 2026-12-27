package engine

import "strings"

type ContextKind string

const (
	ContextNone        ContextKind = "none"
	ContextOption      ContextKind = "option"
	ContextOptionValue ContextKind = "option_value"
	ContextCommand     ContextKind = "command"
)

type ParseResult struct {
	Command      string
	Tokens       []string
	CurrentToken string
	CurrentIndex int
	Kind         ContextKind
	OptionName   string // for option_value context
	UsedOptions  map[string]bool
	PrevToken    string
}

func ParseLine(line string, cursor int) ParseResult {
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(line) {
		cursor = len(line)
	}
	before := line[:cursor]
	tokens := splitShellLike(before)
	res := ParseResult{Kind: ContextNone, UsedOptions: map[string]bool{}}
	if len(tokens) == 0 {
		res.Kind = ContextCommand
		return res
	}
	// detect if cursor is after whitespace (starting a new token)
	atNew := len(before) > 0 && isSpace(before[len(before)-1])
	if atNew {
		tokens = append(tokens, "")
	}
	res.Tokens = tokens
	res.CurrentIndex = len(tokens) - 1
	res.CurrentToken = tokens[res.CurrentIndex]
	res.Command = tokens[0]
	if res.CurrentIndex > 0 {
		res.PrevToken = tokens[res.CurrentIndex-1]
	}
	for i := 1; i < len(tokens); i++ {
		t := tokens[i]
		if i == res.CurrentIndex {
			continue
		}
		if strings.HasPrefix(t, "-") {
			res.UsedOptions[t] = true
			// handle --opt=value as used option name only
			if idx := strings.Index(t, "="); idx > 0 {
				res.UsedOptions[t[:idx]] = true
			}
		}
	}
	if res.CurrentIndex == 0 {
		res.Kind = ContextCommand
		return res
	}

	// option value context: previous token is an option that expects an arg and current token doesn't start new option
	if res.CurrentIndex > 1 {
		prev := tokens[res.CurrentIndex-1]
		if isOptionToken(prev) {
			if name, val, ok := splitOptEq(prev); ok {
				// --opt=val (current token is val part only in rare cases); treat as value for name
				_ = val
				res.Kind = ContextOptionValue
				res.OptionName = name
				return res
			}
			res.Kind = ContextOptionValue
			res.OptionName = prev
			return res
		}
	}

	cur := res.CurrentToken
	if strings.HasPrefix(cur, "-") {
		if name, val, ok := splitOptEq(cur); ok {
			res.Kind = ContextOptionValue
			res.OptionName = name
			res.CurrentToken = val
			return res
		}
		res.Kind = ContextOption
		return res
	}
	// If previous token is an option that takes a value, treat current as value (even if non-empty)
	if res.CurrentIndex > 0 {
		prev := tokens[res.CurrentIndex-1]
		if isOptionToken(prev) {
			if name, _, ok := splitOptEq(prev); ok {
				res.Kind = ContextOptionValue
				res.OptionName = name
				return res
			}
			res.Kind = ContextOptionValue
			res.OptionName = prev
			return res
		}
	}

	// If previous token was an option expecting value (and cursor on new empty token), handled above.
	// Otherwise generic arg position: show options as helpful default when token empty.
	if cur == "" {
		// look back for an option expecting value
		if res.CurrentIndex > 0 {
			prev := tokens[res.CurrentIndex-1]
			if isOptionToken(prev) {
				if name, _, ok := splitOptEq(prev); ok {
					res.Kind = ContextOptionValue
					res.OptionName = name
					return res
				}
				res.Kind = ContextOptionValue
				res.OptionName = prev
				return res
			}
		}
		res.Kind = ContextOption
		return res
	}

	res.Kind = ContextNone
	return res
}

func isOptionToken(t string) bool {
	return strings.HasPrefix(t, "-") && t != "-"
}

func splitOptEq(t string) (name, val string, ok bool) {
	if !strings.HasPrefix(t, "--") {
		return "", "", false
	}
	idx := strings.Index(t, "=")
	if idx < 0 {
		return "", "", false
	}
	return t[:idx], t[idx+1:], true
}

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' }

func splitShellLike(s string) []string {
	var out []string
	var cur strings.Builder
	inSingle, inDouble, esc := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if esc {
			cur.WriteByte(c)
			esc = false
			continue
		}
		if c == '\\' && !inSingle {
			esc = true
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if isSpace(c) && !inSingle && !inDouble {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
