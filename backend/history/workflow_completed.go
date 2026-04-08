package history

import (
	"github.com/sllt/rill/backend/payload"
	"github.com/sllt/rill/internal/workflowerrors"
)

type ExecutionCompletedAttributes struct {
	Result payload.Payload       `json:"result,omitempty"`
	Error  *workflowerrors.Error `json:"error,omitempty"`
}
