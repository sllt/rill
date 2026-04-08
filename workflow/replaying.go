package workflow

import (
	"github.com/sllt/rill/internal/workflowstate"
)

// Replaying returns true if the current workflow execution is replaying or not.
func Replaying(ctx Context) bool {
	wfState := workflowstate.WorkflowState(ctx)
	return wfState.Replaying()
}
