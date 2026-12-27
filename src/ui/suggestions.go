package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"hint/src/engine"
	"hint/src/metadata"
)

type snapshot struct {
	res      engine.Result
	insert   string
	tabCycle map[int]int
	filter   string
	mode     string
	selected int
	offset   int
}

func cloneMap(m map[int]int) map[int]int {
	c := make(map[int]int, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

type item struct {
	s   engine.Suggestion
	idx int
}

// Pick shows an interactive picker on /dev/tty. Accepted picks build a virtual
// command line so the engine updates the context (options -> option values ->
// options) automatically. Esc steps back one decision; Alt-h commits and closes.
func Pick(store *metadata.Store, line string, cursor int) (string, bool, error) {
	if cursor < 0 {
		cursor = len(line)
	}
	if cursor > len(line) {
		cursor = len(line)
	}
	before := line[:cursor]
	tokenStart := cursor
	for tokenStart > 0 && !isWS(before[tokenStart-1]) {
		tokenStart--
	}

	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", false, fmt.Errorf("no /dev/tty: %w", err)
	}
	defer tty.Close()

	fd := int(tty.Fd())
	oldState, err := makeRaw(fd)
	if err != nil {
		res := engine.Complete(store, line, cursor)
		return fallbackPick(tty, res)
	}
	defer restore(fd, oldState)

	workLine := before
	res := engine.Complete(store, workLine, len(workLine))
	insertText := ""
	filter := ""
	selected := 0
	offset := 0
	prevLines := 0
	width := termWidth(fd)
	if width < 40 {
		width = 40
	}
	maxRows := termHeight(fd) - 6
	if maxRows < 8 {
		maxRows = 8
	}
	if maxRows > 30 {
		maxRows = 30
	}
	mode := "normal"   // normal|filter
	valueMode := false // free-form option value entry
	manualValue := ""
	tabCycle := map[int]int{} // idx -> 0=default,1=short,2=long,3=remove
	history := []snapshot{}

	filtered := func() []item {
		out := []item{}
		if filter == "" {
			for i, s := range res.Suggestions {
				out = append(out, item{s: s, idx: i})
			}
			return out
		}
		f := strings.ToLower(filter)
		for i, s := range res.Suggestions {
			hay := strings.ToLower(s.Display + " " + s.Value + " " + s.Description + " " + s.Short + " " + s.Long)
			if strings.Contains(hay, f) {
				out = append(out, item{s: s, idx: i})
			}
		}
		return out
	}

	clearBlock := func() {
		if prevLines <= 0 {
			return
		}
		for i := 0; i < prevLines; i++ {
			fmt.Fprint(tty, "\r\033[2K")
			if i < prevLines-1 {
				fmt.Fprint(tty, "\r\n")
			}
		}
		if prevLines > 1 {
			fmt.Fprintf(tty, "\033[%dA\r", prevLines-1)
		} else {
			fmt.Fprint(tty, "\r")
		}
		fmt.Fprint(tty, "\033[2K\033[A\r\033[2K")
		prevLines = 0
	}

	currentPick := func() (string, bool) {
		list := filtered()
		if len(list) == 0 || selected < 0 || selected >= len(list) {
			return "", false
		}
		it := list[selected]
		s := it.s
		stage := tabCycle[it.idx]
		if s.Kind == "option" && (s.Short != "" || s.Long != "") {
			switch stage {
			case 1:
				if s.Long != "" {
					return s.Long, true
				}
				return s.Short, true
			case 2:
				return "", true
			default:
				if s.Short != "" {
					return s.Short, true
				}
				return s.Long, true
			}
		}
		if stage == 2 {
			return "", true
		}
		return s.Value, true
	}

	draw := func() {
		list := filtered()
		if selected >= len(list) {
			selected = len(list) - 1
		}
		if selected < 0 {
			selected = 0
		}
		if selected < offset {
			offset = selected
		}
		if selected >= offset+maxRows {
			offset = selected - maxRows + 1
		}
		if offset < 0 {
			offset = 0
		}

		if prevLines == 0 {
			fmt.Fprint(tty, "\r\n")
		} else {
			fmt.Fprint(tty, "\r")
		}

		type line struct {
			text   string
			invert bool
			dim    bool
			bold   bool
		}
		var lines []line
		title := fmt.Sprintf("hint: %s (%s)", res.Command, res.Context)
		if res.Option != "" {
			title += " arg for " + res.Option
		}
		modeLabel := "NORMAL"
		if mode == "filter" {
			modeLabel = "FILTER"
		}
		pick, _ := currentPick()
		pickLabel := ""
		if pick != "" {
			pickLabel = "  pick: " + pick
		} else if len(list) > 0 && tabCycle[list[selected].idx] == 2 {
			pickLabel = "  pick: (removed)"
		}
		if valueMode {
			modeLabel = "VALUE"
		}
		countLabel := fmt.Sprintf("  %d/%d", len(list), len(res.Suggestions))
		lines = append(lines, line{text: fmt.Sprintf("%s  [%s]%s  filter: %s%s", title, modeLabel, countLabel, filter, pickLabel), bold: true})
		if valueMode {
			lines = append(lines, line{text: "enter value: " + manualValue + "_", bold: true})
		}
		if insertText != "" {
			lines = append(lines, line{text: "selected: " + insertText, dim: true})
		}
		if len(list) == 0 {
			lines = append(lines, line{text: "  (no matches)"})
		}
		end := offset + maxRows
		if end > len(list) {
			end = len(list)
		}
		for i := offset; i < end; i++ {
			it := list[i]
			s := it.s
			marker := "  "
			if i == selected {
				marker = "> "
			}
			display := s.Display
			stage := tabCycle[it.idx]
			if s.Kind == "option" {
				switch stage {
				case 0:
					if s.Short != "" {
						display = s.Short + "  (short)"
					} else {
						display = s.Long + "  (long)"
					}
				case 1:
					if s.Long != "" {
						display = s.Long + "  (long)"
					} else {
						display = s.Short + "  (short)"
					}
				case 2:
					display = "(removed)"
				}
			}
			descW := width - 32
			if descW < 10 {
				descW = 10
			}
			txt := fmt.Sprintf("%s%-28s %s", marker, trunc(display, 28), trunc(s.Description, descW))
			if s.Warning != "" {
				txt += " [!]"
			}
			lines = append(lines, line{text: txt, invert: i == selected})
		}
		if len(list) > 0 {
			s := list[selected].s
			detail := s.Description
			if s.Argument != "" {
				detail += "  arg: " + s.Argument
			}
			if len(s.Examples) > 0 {
				detail += "  ex: " + strings.Join(limit(s.Examples, 3), ", ")
			}
			if s.Warning != "" {
				detail += "  WARNING: " + s.Warning
			}
			lines = append(lines, line{text: trunc(detail, width-2), dim: true})
		}
		footer := "[j/k/arrows] move  [Ctrl-N/P] page  [Tab] short->long->remove  [Space/Enter] add  [/] filter  [Esc] back  [Alt-h] done"
		if valueMode {
			footer = "[type] value  [Enter] add  [Backspace] edit  [Esc] cancel  [Alt-h] done"
		} else if res.Context == "option_value" {
			footer = "[i/type] enter custom value  [Space/Enter] add  [Esc] back  [Alt-h] done"
		}
		if len(list) > maxRows {
			footer += fmt.Sprintf("  (showing %d-%d of %d)", offset+1, end, len(list))
		}
		lines = append(lines, line{text: footer})

		// clamp every line to terminal width to avoid wrapping
		for i := range lines {
			lines[i].text = trunc(lines[i].text, width-1)
		}
		total := len(lines)
		extra := 0
		if prevLines > total {
			extra = prevLines - total
		}
		for i := 0; i < total; i++ {
			fmt.Fprint(tty, "\r\033[2K")
			if i < len(lines) {
				l := lines[i]
				switch {
				case l.bold:
					fmt.Fprintf(tty, "\033[1m%s\033[0m", l.text)
				case l.invert:
					fmt.Fprintf(tty, "\033[7m%s\033[0m", l.text)
				case l.dim:
					fmt.Fprintf(tty, "\033[2m%s\033[0m", l.text)
				default:
					fmt.Fprint(tty, l.text)
				}
			}
			if i < total-1 || extra > 0 {
				fmt.Fprint(tty, "\r\n")
			}
		}
		for i := 0; i < extra; i++ {
			fmt.Fprint(tty, "\r\033[2K")
			if i < extra-1 {
				fmt.Fprint(tty, "\r\n")
			}
		}
		back := total + extra - 1
		if back > 0 {
			fmt.Fprintf(tty, "\033[%dA\r", back)
		} else {
			fmt.Fprint(tty, "\r")
		}
		prevLines = total
	}

	closePicker := func() (string, bool, error) {
		clearBlock()
		if insertText == "" {
			return "", false, nil
		}
		return insertText, true, nil
	}

	stepBack := func() {
		if len(history) == 0 {
			return
		}
		snap := history[len(history)-1]
		history = history[:len(history)-1]
		res = snap.res
		insertText = snap.insert
		tabCycle = snap.tabCycle
		filter = snap.filter
		mode = snap.mode
		selected = snap.selected
		offset = snap.offset
	}

	commitToken := func(val string) {
		history = append(history, snapshot{
			res:      res,
			insert:   insertText,
			tabCycle: cloneMap(tabCycle),
			filter:   filter,
			mode:     mode,
			selected: selected,
			offset:   offset,
		})
		workLine = appendToken(workLine, val)
		insertText = strings.TrimRight(workLine[tokenStart:], " \t")
		res = engine.Complete(store, workLine, len(workLine))
		filter = ""
		mode = "normal"
		valueMode = false
		manualValue = ""
		selected = 0
		offset = 0
		tabCycle = map[int]int{}
		draw()
	}

	accept := func() {
		if mode == "filter" && filter == "" && res.Context == "option_value" {
			valueMode = true
			manualValue = ""
			draw()
			return
		}
		val, ok := currentPick()
		if !ok || val == "" {
			if res.Context == "option_value" {
				valueMode = true
				manualValue = ""
			}
			draw()
			return
		}
		commitToken(val)
	}

	draw()
	buf := make([]byte, 64)
	for {
		n, err := tty.Read(buf)
		if err != nil || n == 0 {
			clearBlock()
			return "", false, err
		}
		b := buf[:n]
		if n == 1 && (b[0] == 14 || b[0] == 16) { // Ctrl-N / Ctrl-P: page scroll
			list := filtered()
			page := maxRows
			if page < 1 {
				page = 1
			}
			if b[0] == 14 {
				selected += page
				if selected > len(list)-1 {
					selected = len(list) - 1
				}
			} else {
				selected -= page
				if selected < 0 {
					selected = 0
				}
			}
			if selected < 0 {
				selected = 0
			}
			draw()
			continue
		}
		if valueMode {
			if b[0] == 27 {
				if n == 1 {
					seq := readEscapeSeq(tty, b)
					b = seq
					n = len(b)
				}
				if n == 1 {
					valueMode = false
					manualValue = ""
					draw()
					continue
				}
				if n == 2 && b[1] == 'h' {
					return closePicker()
				}
				continue
			}
			if n == 1 && (b[0] == '\r' || b[0] == '\n') {
				if strings.TrimSpace(manualValue) != "" {
					commitToken(manualValue)
				} else {
					valueMode = false
					draw()
				}
				continue
			}
			if n == 1 && (b[0] == 3 || b[0] == 7) {
				return closePicker()
			}
			if n == 1 && (b[0] == 127 || b[0] == 8) {
				if len(manualValue) > 0 {
					manualValue = manualValue[:len(manualValue)-1]
				}
				draw()
				continue
			}
			for i := 0; i < n; i++ {
				if b[i] >= 32 && b[i] < 127 {
					manualValue += string(b[i])
				}
			}
			draw()
			continue
		}
		if b[0] == 27 {
			if n == 1 {
				seq := readEscapeSeq(tty, b)
				b = seq
				n = len(b)
			}
			if n == 1 {
				if filter != "" {
					filter = ""
					selected = 0
					offset = 0
					if mode == "filter" {
						mode = "normal"
					}
					draw()
					continue
				}
				if mode == "filter" {
					mode = "normal"
					draw()
					continue
				}
				if len(history) > 0 {
					stepBack()
					draw()
					continue
				}
				return closePicker()
			}
			if n == 2 && b[1] == 'h' { // Alt-h toggles window closed
				return closePicker()
			}
			if n >= 3 && (b[1] == '[' || b[1] == 'O') {
				list := filtered()
				switch b[2] {
				case 'A':
					if selected > 0 {
						selected--
					}
				case 'B':
					if selected < len(list)-1 {
						selected++
					}
				}
				draw()
				continue
			}
			draw()
			continue
		}

		if n == 1 && (b[0] == '\r' || b[0] == '\n') {
			accept()
			continue
		}
		if n == 1 && (b[0] == 3 || b[0] == 7) {
			return closePicker()
		}
		if n == 1 && b[0] == 9 {
			list := filtered()
			if len(list) > 0 {
				it := list[selected]
				s := it.s
				if s.Kind == "option" && (s.Short != "" || s.Long != "") {
					stage := tabCycle[it.idx]
					for step := 0; step < 3; step++ {
						stage = (stage + 1) % 3
						if stage == 0 || stage == 2 {
							break
						}
						if stage == 1 && s.Long != "" {
							break
						}
					}
					tabCycle[it.idx] = stage
				} else {
					if tabCycle[it.idx] == 2 {
						tabCycle[it.idx] = 0
					} else {
						tabCycle[it.idx] = 2
					}
				}
			}
			draw()
			continue
		}
		if n == 1 && (b[0] == 127 || b[0] == 8) {
			if len(filter) > 0 {
				filter = filter[:len(filter)-1]
				selected = 0
				offset = 0
			}
			if len(filter) == 0 && mode == "filter" {
				mode = "normal"
			}
			draw()
			continue
		}

		if n == 1 {
			ch := b[0]
			if mode == "normal" {
				list := filtered()
				switch ch {
				case 'j':
					if selected < len(list)-1 {
						selected++
					}
					draw()
					continue
				case 'k':
					if selected > 0 {
						selected--
					}
					draw()
					continue
				case 'g':
					selected = 0
					offset = 0
					draw()
					continue
				case 'G':
					if len(list) > 0 {
						selected = len(list) - 1
					}
					draw()
					continue
				case '/':
					mode = "filter"
					draw()
					continue
				case ' ':
					accept()
					continue
				case 'i':
					if res.Context == "option_value" {
						valueMode = true
						manualValue = ""
						draw()
						continue
					}
				}
			} else {
				if ch == 'j' {
					list := filtered()
					if selected < len(list)-1 {
						selected++
					}
					draw()
					continue
				}
				if ch == 'k' {
					if selected > 0 {
						selected--
					}
					draw()
					continue
				}
				if ch >= 32 && ch < 127 {
					filter += string(ch)
					selected = 0
					offset = 0
					draw()
					continue
				}
			}
		}

		if mode == "filter" {
			added := false
			for i := 0; i < n; i++ {
				if b[i] >= 32 && b[i] < 127 {
					filter += string(b[i])
					added = true
				}
			}
			if added {
				selected = 0
				offset = 0
			}
		}
		draw()
	}
}

func appendToken(line, val string) string {
	trimmed := strings.TrimRight(line, " \t")
	if trimmed == "" {
		return val + " "
	}
	i := len(line)
	for i > 0 && !isWS(line[i-1]) {
		i--
	}
	if i == len(line) {
		return line + val + " "
	}
	return line[:i] + val + " "
}

func isWS(b byte) bool { return b == ' ' || b == '\t' }

func readEscapeSeq(tty *os.File, first []byte) []byte {
	_ = tty.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
	buf := make([]byte, 16)
	n, err := tty.Read(buf)
	_ = tty.SetReadDeadline(time.Time{})
	if err != nil || n == 0 {
		return first
	}
	out := make([]byte, 0, 1+n)
	out = append(out, first...)
	out = append(out, buf[:n]...)
	return out
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "~"
}

func limit(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func fallbackPick(tty *os.File, res engine.Result) (string, bool, error) {
	for i, s := range res.Suggestions {
		if i >= 20 {
			fmt.Fprintf(tty, "... (%d more)\n", len(res.Suggestions)-i)
			break
		}
		fmt.Fprintf(tty, "%2d) %-28s %s\n", i+1, s.Display, s.Description)
	}
	fmt.Fprint(tty, "Select number (empty cancels): ")
	var buf [64]byte
	n, err := tty.Read(buf[:])
	if err != nil || n == 0 {
		return "", false, err
	}
	s := strings.TrimSpace(string(buf[:n]))
	if s == "" {
		return "", false, nil
	}
	var idx int
	_, err = fmt.Sscanf(s, "%d", &idx)
	if err != nil || idx < 1 || idx > len(res.Suggestions) {
		return "", false, nil
	}
	return res.Suggestions[idx-1].Value, true, nil
}
