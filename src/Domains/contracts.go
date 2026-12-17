package domains

import ("context"; "errors")

// ErrDeclined is returned when the user explicitly denies a tool action.
var ErrDeclined = errors.New("user declined action")

type Step struct {
 Script string `json:"script"`
 Explanation string `json:"explanation"`
}
// Check is interpreted by the host, never as shell text.
type Check struct {
 Kind string `json:"kind"`
 Target string `json:"target"`
}
type Checker interface {
 Check(context.Context, Check) Result
}
type Proposal struct {
 Checks []Check `json:"checks,omitempty"`
 Steps []Step `json:"steps,omitempty"`
 Explanation string `json:"explanation,omitempty"`
 ErrorExplanation string `json:"error_explanation,omitempty"`
 VerificationExplanation string `json:"verification_explanation,omitempty"`
 Tool string `json:"tool,omitempty"`
 Query string `json:"query,omitempty"`
 Script string `json:"script"`
 Verify string `json:"verify"`
}
type Result struct {
 Exit int
 Output string
}
type Model interface {
 Propose(context.Context, string) (Proposal, error)
}
// Summarizer streams a plain-language answer chunk by chunk. A model may also
// implement it; the text is only displayed and never executed.
// ErrSummaryUnsupported means the model cannot write prose (for example a
// model that only translates requests into shell commands).
var ErrSummaryUnsupported = errors.New("model cannot write summaries")

type Summarizer interface {
	Summarize(ctx context.Context, prompt string, emit func(string)) error
}
type Executor interface {
 Run(context.Context, string) Result
}
type Approval func(label, script string) bool

// MachineInspector returns a fresh, bounded, local-only summary for the goal.
type MachineInspector interface {
 Snapshot(context.Context, string) string
}
