package main

const bashCompletion = `# Intelli Bash completion
_intelli_complete() {
  local cur prev
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"
  case "$prev" in
    setup|--model) COMPREPLY=( $(compgen -W "nl2sh lite coder3 coder7" -- "$cur") );;
    recipe) COMPREPLY=( $(compgen -W "list node openchamber openchamber-service disk memory openchamber-status openchamber-repair --steps --dry-run --no-history" -- "$cur") );;
    inspect) COMPREPLY=( $(compgen -W "services processes ports containers disks" -- "$cur") );;
    knowledge) COMPREPLY=( $(compgen -W "list search add remember remove" -- "$cur") );;
    completion) COMPREPLY=( $(compgen -W "bash" -- "$cur") );;
    *) COMPREPLY=( $(compgen -W "setup models update doctor chat history inspect recipe file undo knowledge benchmark completion monitor --steps --dry-run --offline --sandbox --no-history --record-details --no-recipes --model --knowledge --attempts --man --web --session --repeat --complex --interval --count --repair --version" -- "$cur") );;
  esac
}
complete -F _intelli_complete intelli
`
