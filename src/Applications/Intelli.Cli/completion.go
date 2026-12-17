package main

// The same completion serves both command names of the executable.
const bashCompletion = `# Intelli Bash completion (intelli and rystem)
_intelli_complete() {
  local cur prev
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"
  case "$prev" in
    setup|--model) COMPREPLY=( $(compgen -W "nl2sh lite coder3 coder7" -- "$cur") );;
    recipe) COMPREPLY=( $(compgen -W "list node openchamber openchamber-service disk memory openchamber-status openchamber-repair --steps --dry-run --no-history" -- "$cur") );;
    inspect) COMPREPLY=( $(compgen -W "service services processes ports containers disks" -- "$cur") );;
    procedure) COMPREPLY=( $(compgen -W "list show add remember remove run --dry-run --steps --offline --no-history" -- "$cur") );;
    knowledge) COMPREPLY=( $(compgen -W "list search add remember remove" -- "$cur") );;
    completion) COMPREPLY=( $(compgen -W "bash" -- "$cur") );;
    *) COMPREPLY=( $(compgen -W "help setup models update doctor chat history inspect recipe procedure file undo knowledge benchmark completion monitor --help --steps --dry-run --offline --sandbox --no-history --record-details --no-recipes --no-summary --model --knowledge --attempts --man --web --docs --session --repeat --complex --interval --count --repair --user --config --logs --version" -- "$cur") );;
  esac
}
complete -F _intelli_complete intelli rystem
`
