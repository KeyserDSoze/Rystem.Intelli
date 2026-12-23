package main

import (
 "flag"
 "fmt"
 "io"
 "sort"
 "strings"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Infrastructures"
)

// goalFlags are the options of `intelli [flags] "goal"` and `intelli chat`.
type goalFlags struct{
 sandbox,noHistory,details,offline,dry,steps,noRecipes,knowledge,noSummary *bool
 session,web,docs,man,model *string
 attempts *int
}
func defineGoalFlags(f *flag.FlagSet)goalFlags{
 return goalFlags{
  dry:f.Bool("dry-run",false,"show the plan (steps and verification) without executing anything"),
  steps:f.Bool("steps",false,"guided mode: explain and ask approval for every step, repair and verification, then confirm the goal"),
  sandbox:f.Bool("sandbox",false,"experimental: run in a bubblewrap sandbox with no host writes and no network (needs bubblewrap and a cached model)"),
  offline:f.Bool("offline",false,"use only the cached model and disable web and documentation research"),
  noRecipes:f.Bool("no-recipes",false,"skip the fixed recipes and always plan with the local model"),
  noSummary:f.Bool("no-summary",false,"do not ask the model for a plain-language summary after a verified run (saves one model call)"),
  knowledge:f.Bool("knowledge",false,"add matching private notes (see knowledge) to the model context as untrusted evidence"),
  web:f.String("web","","search the web for this query before planning (asks approval; Brave if BRAVE_SEARCH_API_KEY is set, otherwise DuckDuckGo)"),
  docs:f.String("docs","","read one official documentation page (https URL on an allowed host) before planning; asks approval"),
  man:f.String("man","","read a local manual page before planning, for example --man systemctl"),
  model:f.String("model","","use this model profile for this run only: nl2sh, lite, coder3 or coder7"),
  attempts:f.Int("attempts",3,"maximum plan/repair attempts, 1 to 5"),
  noHistory:f.Bool("no-history",false,"do not record run metadata in the local history"),
  details:f.Bool("record-details",false,"also record the goal, commands and output locally (may contain secrets); read with history RUN_ID"),
  session:f.String("session","","chat only: keep the conversation context in a named local session"),
 }
}

type helpCommand struct{usage,text string}
func printHelp(w io.Writer,prog string,f *flag.FlagSet){
 p:=func(format string,a ...any){fmt.Fprintf(w,format,a...)}
 p("Rystem.Intelli %s - local-first administration agent for Linux, macOS and Windows (also available as intelli and rystem).\n\n",version)
 p("Describe what you want in English or Italian. Intelli looks at your machine, then either runs a\nfixed, reviewed recipe or asks a local model (llama.cpp, no cloud, no GPU) for a plan of script steps (Bash, Zsh, PowerShell or cmd, matching your shell)\nand a verification, runs it after your approval, and repairs failures a bounded number of times.\n\n")
 p("USAGE\n  %s [flags] \"goal\"     flags go BEFORE the goal; a flag after it is rejected\n  %s COMMAND ...        see COMMANDS\n\n",prog,prog)
 p("MODES\n  automatic (default)  known read-only commands (such as df -h) run without asking; every other\n                       script is shown and needs your approval first\n  --steps              guided: each step, repair and verification is explained and approved; the goal\n                       is confirmed at the end\n  --dry-run            only show the plan; nothing is executed and no run is recorded\n  --sandbox            experimental isolated shell (bubblewrap); host changes are impossible there\n\n")
 p("COMMANDS\n")
 cmds:=[]helpCommand{
  {"chat [flags]","interactive session: type one goal per line; /reset clears the context, /exit quits. The model starts only when a goal needs it."},
  {"setup [MODEL]","first-time setup (also --setup): installs the local AI runtime if missing, then downloads and caches a model (asks before each download). Without MODEL it shows a menu."},
  {"models","list the model profiles and mark the selected one."},
  {"doctor [goal]","print the machine summary the model would see (OS, CPU, RAM, disk, packages). No model, no network."},
  {"update [--check]","install the latest published release (checksum and architecture verified) and make sure the rystem command exists; --check only reports."},
  {"recipe [--dry-run] [--steps] [--no-history] list|NAME","run a fixed, pinned recipe without any model. Mutating recipes need approval; --dry-run shows the full plan."},
  {"procedure [flags] list|show NAME|add NAME RECIPE...|remember NAME RUN_ID|remove NAME|run NAME","named sequences of up to four built-in recipes. run accepts --dry-run, --steps, --offline and --no-history (before run). remember turns a successful recipe run into a procedure."},
  {"inspect services|processes|ports|containers|disks","bounded read-only listings, no shell involved."},
  {"inspect service [--user] [--config] [--logs] UNIT.service","Linux only: systemd state of one service; --config adds unit files and --logs the recent journal (may contain secrets; printed locally only)."},
  {"monitor [--user] [--interval 30s] [--count 10] [--repair] openchamber|UNIT.service","Linux only: foreground health checks of the managed OpenChamber service or a systemd unit; --repair offers one approved restart."},
  {"knowledge list|search QUERY|add NAME FILE|remember RUN_ID NAME|remove NAME","private local notes (100 notes, 4 KiB each) used with --knowledge. They are untrusted context, never commands."},
  {"history [RUN_ID]","list recent runs (metadata only) or show the recorded details of one run."},
  {"file write NAME SOURCE  /  undo REVISION_ID","write a managed file in Intelli's private state directory with a backup, and restore the previous content if the file is unchanged."},
  {"benchmark [--model NAME] [--repeat N] [--complex] [--offline]","dry-run planning benchmark of a model; never executes generated commands."},
  {"completion bash","print the Bash completion script (works for intelli and rystem)."},
  {"--version, --help","print the version, or this help."},
 }
 for _,c:=range cmds{p("  %s %s\n      %s\n",prog,c.usage,c.text)}
 p("\nRECIPES (Linux only; fixed plans, no model): %s\n  node and openchamber install pinned versions in a private directory; openchamber-service adds a\n  loopback-only systemd user service; disk and memory are read-only; openchamber-status and\n  openchamber-repair check and restart the managed service.\n",strings.Join(business.RecipeNames(),", "))
 names:=[]string{};for n:=range infrastructures.Models{names=append(names,n)};sort.Strings(names)
 p("\nMODELS: %s\n  nl2sh is the default; lite needs the least memory; coder3 and coder7 are larger and experimental.\n  Complete requests such as \"Install Node.js\" or \"mostrami lo spazio sul disco\" use a recipe directly.\n",strings.Join(names,", "))
 p("\nFLAGS (before the goal; they apply to goals and to chat)\n")
 flags:=[]*flag.Flag{};f.VisitAll(func(fl *flag.Flag){flags=append(flags,fl)})
 for _,fl:=range flags{
  def:="";if fl.DefValue!=""&&fl.DefValue!="false"{def=" (default "+fl.DefValue+")"}
  arg:="";if _,isBool:=fl.Value.(interface{IsBoolFlag()bool});!isBool{arg=" VALUE"}
  p("  --%s%s\n      %s%s\n",fl.Name,arg,fl.Usage,def)
 }
 p("\nANSWERS\n  After a verified run the local model writes a short plain-language answer from the observed output\n  (what was done, and the values you asked for). On a terminal \"Writing the answer...\" shows until it starts. It is streamed as it is written, labelled as\n  model-written, never executed, and skipped with --dry-run, --no-summary and for fixed recipes (they\n  start no model). nl2sh (the default) only writes shell commands, so it gives no summary: choose\n  lite, coder3 or coder7 (setup, or --model) to get one. If it fails, the run result is unchanged.\n")
 p("\nCONFIRMATIONS\n  On a terminal every question shows [Y/n]: Enter accepts and n declines (y and yes also accept).\n  Anything typed before a question appears is discarded. Piped or scripted input shows [y/N] and\n  needs an explicit y or yes; an empty line or end of input declines.\n")
 p("\nEXAMPLES\n  %[1]s --dry-run \"Install Node.js and then show disk space\"\n  %[1]s --steps \"Diagnose why nginx is not starting\"\n  %[1]s --docs https://docs.docker.com/engine/install/ubuntu/ \"Install Docker Engine\"\n  %[1]s --man systemctl --steps \"Show failed services\"\n  %[1]s recipe --dry-run openchamber-service\n  %[1]s procedure add health disk memory && %[1]s procedure run health\n  %[1]s monitor --user --repair --count 3 my-app.service\n",prog)
 p("\nENVIRONMENT AND FILES\n  BRAVE_SEARCH_API_KEY   use Brave Search for --web and model searches (otherwise DuckDuckGo)\n  INTELLI_GITHUB_TOKEN   optional read-only token for update when GitHub rate-limits anonymous requests\n  XDG_STATE_HOME         private state: history, notes, procedures, sessions, managed files (default ~/.local/state/intelli)\n  XDG_CONFIG_HOME        selected model (default ~/.config/intelli/model)\n")
 p("\nSAFETY\n  Generated commands run unsandboxed with your user rights (sudo prompts are native): read each one\n  before approving it, and prefer --steps or --dry-run on important systems. Never run as root.\n  Web, documentation and model text is untrusted; every external request asks for approval first.\n")
}
