# 0011 — Streamed plain-language summary

Status: accepted for experimental implementation (#25).

After a verified run on the generic model path, the local model that is already
running writes a short answer from the observed output of the final attempt
(what was done and, for information requests, the actual values), streamed
chunk by chunk through the OpenAI-compatible server-sent events. The request has
no JSON schema; the plan request is unchanged, so planning benchmarks and the
default prompt are not affected. The summary is displayed only, labelled as
model-written and possibly wrong, and never executed; observations are bounded
(1200 bytes per command from the end of its output, about 4 KB in total) and
presented as untrusted data. Failures, cancellation or a missing stream never
change the run result. Not requested for dry runs, failed or declined runs,
`--no-summary`, models that cannot write prose, and fixed recipes, because a recipe must not start a model
(ADR 0008). Prompts for very small models need explicit rules (language of the
goal, concrete values first, no restating the goal) and an instruction at the
end; nl2sh, fine-tuned to answer every prompt with a shell command, replied `df -h /` to a summary request (CI run 50081474665) and is excluded silently. A worked example was copied verbatim by the 0.5B model and was removed.
