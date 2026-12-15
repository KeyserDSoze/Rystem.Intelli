package domains

import "context"

type Proposal struct {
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
