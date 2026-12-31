cdbm() {
  # completion scripts call the function; pass their requests straight through
  case " $* " in
  *" --generate-shell-completion "*)
    command cdbm "$@"
    return
    ;;
  esac
  case "$1" in
  add | list | remove | rm | edit | clean | help | init | completion | "" | -*)
    command cdbm "$@"
    ;;
  *)
    local output
    output="$(command cdbm "$1")" || return
    if [[ "$output" =~ ^cd\ .+$ ]]; then
      eval "$output"
    else
      echo "Invalid output from cdbm" >&2
      return 1
    fi
    ;;
  esac
}
