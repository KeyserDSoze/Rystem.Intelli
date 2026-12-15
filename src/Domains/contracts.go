package domains

import "context"

type Step struct {
 Script string `json:"script"`
 Explanation string `json:"explanation"`
}
type Proposal struct {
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
type Executor interface {
 Run(context.Context, string) Result
}
type Approval func(label, script string) bool

// MachineInspector returns a fresh, bounded, local-only summary for the goal.
type MachineInspector interface {
 Snapshot(context.Context, string) string
}
