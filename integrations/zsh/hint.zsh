# hint zsh integration
# Source this file in ~/.zshrc:  source /path/to/hint/integrations/zsh/hint.zsh
# Requires: hint binary on PATH (or set HINT_BIN)

HINT_BIN="${HINT_BIN:-hint}"

__hint_trigger() {
  local line cursor sel curtok prefix
  line="$BUFFER"
  cursor="$CURSOR"
  sel="$("$HINT_BIN" suggest --line "$line" --cursor "$cursor" 2>/dev/null)"
  if [[ $? -ne 0 || -z "$sel" ]]; then
    zle reset-prompt
    return 0
  fi

  # current token is the trailing non-whitespace in LBUFFER
  curtok="${LBUFFER##*[[:space:]]}"
  prefix="${LBUFFER%$curtok}"

  if [[ -z "$curtok" && -n "$prefix" && "${prefix[-1]}" != " " && "${prefix[-1]}" != $'\t' ]]; then
    LBUFFER="${prefix} ${sel}"
  else
    LBUFFER="${prefix}${sel}"
  fi
  zle reset-prompt
}

zle -N __hint_trigger
bindkey '^[h' __hint_trigger
bindkey '^G' __hint_trigger
