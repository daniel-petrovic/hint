# hint

A context-aware terminal command assistant for Linux. Press a key while typing to open an interactive dropdown that explains command options, suggests argument values, and lets you build up a command without consulting man pages.

Unlike traditional autocomplete, `hint` answers *what an option does* and *how to use it*, not just what can be typed.

## Features

- Interactive suggestion window showing options, descriptions, argument names, and examples
- Context-aware suggestions: options when typing `-`, argument values (HTTP methods, files, etc.) after an option that takes one
- Stateful selection: picking an option updates the window to its argument context, then back to options
- Warnings for destructive or security-sensitive options
- Vim-style navigation and keyboard filtering
- Curated JSON metadata (works offline, no runtime man-page parsing)
- Separate, lightweight bash and zsh integrations; the shell still owns command execution

## Supported commands

`curl`, `tar`, `grep`, `ssh`, `find` — metadata in `data/*.json`.

## Installation

Requires Go.

```bash
make build            # produces ./hint
```

Install `hint` somewhere on your `PATH`, then source the integration for your shell.

### Bash

Add to `~/.bashrc`:

```bash
export HINT_BIN=/path/to/hint
source /path/to/hint/integrations/bash/hint.bash
```

### Zsh

Add to `~/.zshrc`:

```zsh
export HINT_BIN=/path/to/hint
source /path/to/hint/integrations/zsh/hint.zsh
```

## Usage

Type a command and press **Alt-h** (or **Ctrl-G**) to toggle the suggestion window.

Example: type `curl -` and press Alt-h to see curl's options with descriptions. Use Tab on a highlighted option to cycle short / long / removed form.

### Keys

| Key | Action |
| --- | --- |
| `j` / `k`, arrows | Move selection one line |
| `Ctrl-N` / `Ctrl-P` | Page down / page up in the options window |
| `g` / `G` | First / last suggestion |
| `Tab` | Cycle highlighted option: short → long → removed |
| `Space` / `Enter` | Add highlighted suggestion (window stays open) |
| `i` / `Enter` on `<ARG>` | Enter a custom value for options needing manual input |
| `/` | Filter mode (type to filter; `Esc` leaves filter mode) |
| `Esc` | Step back one selection, then close |
| `Alt-h` / `Ctrl-G` | Commit accumulated selections and close |

Accepted selections are inserted into the command line when the window closes. Normal shell editing and command execution are unaffected.

## CLI

```bash
hint commands
hint complete --line "curl -" --cursor 6 --format json
hint complete --line "curl -X " --cursor 8 --format text
hint suggest  --line "curl -" --cursor 6     # interactive picker (used by shell integrations)
```

Set `HINT_DATA_DIR` to load metadata from a custom directory.

## Project layout

```
src/
  main.go             CLI entry point
  engine/             command-line parser and context-aware completion engine
  metadata/           JSON schema and loader/validator
  ui/                 interactive TTY picker
data/                 curated command metadata (curl, tar, grep, ssh, find)
integrations/
  bash/hint.bash      bash key bindings
  zsh/hint.zsh        zsh widget and key bindings
```

## Development

```bash
make build
make test
make fmt
make vet
```
