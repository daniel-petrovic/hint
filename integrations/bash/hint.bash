# hint bash integration
# Source this file in ~/.bashrc:  source /path/to/hint/integrations/bash/hint.bash
# Requires: hint binary on PATH (or set HINT_BIN)

HINT_BIN="${HINT_BIN:-hint}"

__hint_trigger() {
  local line cursor sel
  line="$READLINE_LINE"
  cursor="$READLINE_POINT"
  # run hint suggest; it draws UI on /dev/tty and prints selected value to stdout
  sel="$("$HINT_BIN" suggest --line "$line" --cursor "$cursor" 2>/dev/null)"
  local rc=$?
  if [[ $rc -ne 0 || -z "$sel" ]]; then
    return 0
  fi

  # Replace the current token (or insert at cursor) with the selection.
  # Simple strategy: if current token starts with '-', replace it; else append/insert.
  local before after curtok prefix suffix
  before="${line:0:cursor}"
  after="${line:cursor}"

  # find start of current token
  local start=$cursor
  while [[ $start -gt 0 && "${line:start-1:1}" != " " && "${line:start-1:1}" != $'\t' ]]; do
    start=$((start-1))
  done
  curtok="${line:start:cursor-start}"

  if [[ "$curtok" == -* && "$sel" == -* ]]; then
    # replace option token
    READLINE_LINE="${line:0:start}${sel}${after}"
    READLINE_POINT=$((start + ${#sel}))
  elif [[ -z "$curtok" || "$curtok" == " " ]]; then
    # insert at cursor with a space if needed
    local glue=""
    if [[ $start -gt 0 && "${line:start-1:1}" != " " ]]; then glue=" "; fi
    READLINE_LINE="${line:0:cursor}${glue}${sel}${after}"
    READLINE_POINT=$((cursor + ${#glue} + ${#sel}))
  else
    # replace current token (arg/value)
    READLINE_LINE="${line:0:start}${sel}${after}"
    READLINE_POINT=$((start + ${#sel}))
  fi
}

# Alt-h triggers hint (safe default; doesn't conflict with Tab completion)
bind -x '"\eh": __hint_trigger'

# Optional: also bind Ctrl-G
bind -x '"\C-g": __hint_trigger'
