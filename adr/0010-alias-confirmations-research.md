# 0010 — rystem command, interactive confirmations and documentation research

Status: accepted for experimental implementation (#20).

`rystem` is a second name for the same executable, not a separate program.
Installers create the relative symlink `~/.local/bin/rystem -> intelli` and
never replace an unrelated or dangling `rystem` entry. From this version,
`update` (not `update --check`) ensures the same alias next to the resolved
executable; the update target remains the real executable. Messages use the
invoked name; completion registers both names.

Confirmations default to yes only on an interactive terminal: `[Y/n]`, where
Enter, y/yes or s/si/sì accept, n/no decline, unclear replies are asked again
at most three times and then decline. Pending terminal input is discarded
before each confirmation, so keystrokes typed while a model was generating
cannot approve a command that was not displayed yet. Non-interactive input
keeps fail-closed semantics: `[y/N]`, only an explicit yes accepts, empty
lines and EOF decline, nothing is asked again. Exact commands are still shown
before approval; this changes friction, not the unsandboxed execution model.
Flags placed after the goal are rejected instead of becoming goal text.

Documentation research stays opt-in per request with exact approval. Fetches
are limited to HTTPS on a fixed list of official project, vendor and
distribution documentation hosts, including every redirect hop (at most
five); no credentials or cookies are sent. Markdown is preferred when a site
offers it; HTML is reduced locally by a bounded tokenizer that keeps
main/article content and code lines and drops scripts, templates, navigation,
forms and hidden elements. Business selects goal-relevant excerpts (with
Italian request terms mapped to English) that always keep the source line,
and bounds research per entry and per prompt instead of truncating the tail.
The prompt lists fetchable hosts; search results include snippets and mark
fetchable official links. Keyless search may retry the same approved query
once on DuckDuckGo Lite when the HTML endpoint throttles; no other provider is
contacted. Research text remains untrusted, possibly incomplete evidence.
Agent runs start llama.cpp with errors-only logging; setup stays verbose.
