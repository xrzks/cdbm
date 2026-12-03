# cdbm completions for fish: cdbm completion fish > ~/.config/fish/completions/cdbm.fish

# Asks the cdbm binary (not the wrapper function) for completions and turns
# its `value:description` lines into fish's tab-separated form.
function __cdbm_complete
    set -l args (commandline -opc)[2..-1]
    set -l current (commandline -ct)
    if string match -q -- '-*' $current
        set -a args $current
    end
    command cdbm $args --generate-shell-completion 2>/dev/null |
        string replace -r -- '^([^:]+):' '$1'\t
end

# True when the previous word is a flag that takes a directory.
function __cdbm_wants_directory
    contains -- (commandline -opc)[-1] -d --directory
end

complete -c cdbm -e
complete -c cdbm -f -n 'not __cdbm_wants_directory' -a '(__cdbm_complete)'
complete -c cdbm -f -n __cdbm_wants_directory -a '(__fish_complete_directories)'
