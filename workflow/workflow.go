package workflow

import (
	"github.com/sllt/rill/backend/metadata"
	"github.com/sllt/rill/core"
)

type (
	// Queue represents a queue for workflow instances and activities.
	Queue = core.Queue

	// Instance represents a workflow instance.
	Instance = core.WorkflowInstance

	// Metadata represents the metadata of a workflow instance.
	Metadata = metadata.WorkflowMetadata

	Workflow = interface{}

	Activity = interface{}
)

const (
	QueueDefault = core.QueueDefault
)
