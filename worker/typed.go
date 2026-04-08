package worker

import (
	"github.com/sllt/rill/registry"
	"github.com/sllt/rill/workflow"
)

// Type-safe workflow registration functions.
//
// These functions constrain the function signature at compile time,
// ensuring only valid workflow functions can be registered.

// RegisterTypedWorkflow0 registers a workflow function with no input parameters (type-safe).
func RegisterTypedWorkflow0[TResult any](w *Worker, wf workflow.WorkflowFunc0[TResult], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflow1 registers a workflow function with one input parameter (type-safe).
func RegisterTypedWorkflow1[TInput, TResult any](w *Worker, wf workflow.WorkflowFunc1[TInput, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflow2 registers a workflow function with two input parameters (type-safe).
func RegisterTypedWorkflow2[TInput1, TInput2, TResult any](w *Worker, wf workflow.WorkflowFunc2[TInput1, TInput2, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflow3 registers a workflow function with three input parameters (type-safe).
func RegisterTypedWorkflow3[TInput1, TInput2, TInput3, TResult any](w *Worker, wf workflow.WorkflowFunc3[TInput1, TInput2, TInput3, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflowNoResult0 registers a workflow function with no input parameters that returns only error (type-safe).
func RegisterTypedWorkflowNoResult0(w *Worker, wf workflow.WorkflowFuncNoResult0, opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflowNoResult1 registers a workflow function with one input parameter that returns only error (type-safe).
func RegisterTypedWorkflowNoResult1[TInput any](w *Worker, wf workflow.WorkflowFuncNoResult1[TInput], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflowNoResult2 registers a workflow function with two input parameters that returns only error (type-safe).
func RegisterTypedWorkflowNoResult2[TInput1, TInput2 any](w *Worker, wf workflow.WorkflowFuncNoResult2[TInput1, TInput2], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// RegisterTypedWorkflowNoResult3 registers a workflow function with three input parameters that returns only error (type-safe).
func RegisterTypedWorkflowNoResult3[TInput1, TInput2, TInput3 any](w *Worker, wf workflow.WorkflowFuncNoResult3[TInput1, TInput2, TInput3], opts ...registry.RegisterOption) error {
	return w.RegisterWorkflow(wf, opts...)
}

// Type-safe activity registration functions.

// RegisterTypedActivity0 registers an activity function with no input parameters (type-safe).
func RegisterTypedActivity0[TResult any](w *Worker, activity workflow.ActivityFunc0[TResult], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivity1 registers an activity function with one input parameter (type-safe).
func RegisterTypedActivity1[TInput, TResult any](w *Worker, activity workflow.ActivityFunc1[TInput, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivity2 registers an activity function with two input parameters (type-safe).
func RegisterTypedActivity2[TInput1, TInput2, TResult any](w *Worker, activity workflow.ActivityFunc2[TInput1, TInput2, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivity3 registers an activity function with three input parameters (type-safe).
func RegisterTypedActivity3[TInput1, TInput2, TInput3, TResult any](w *Worker, activity workflow.ActivityFunc3[TInput1, TInput2, TInput3, TResult], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivityNoResult0 registers an activity function with no input parameters that returns only error (type-safe).
func RegisterTypedActivityNoResult0(w *Worker, activity workflow.ActivityFuncNoResult0, opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivityNoResult1 registers an activity function with one input parameter that returns only error (type-safe).
func RegisterTypedActivityNoResult1[TInput any](w *Worker, activity workflow.ActivityFuncNoResult1[TInput], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivityNoResult2 registers an activity function with two input parameters that returns only error (type-safe).
func RegisterTypedActivityNoResult2[TInput1, TInput2 any](w *Worker, activity workflow.ActivityFuncNoResult2[TInput1, TInput2], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}

// RegisterTypedActivityNoResult3 registers an activity function with three input parameters that returns only error (type-safe).
func RegisterTypedActivityNoResult3[TInput1, TInput2, TInput3 any](w *Worker, activity workflow.ActivityFuncNoResult3[TInput1, TInput2, TInput3], opts ...registry.RegisterOption) error {
	return w.RegisterActivity(activity, opts...)
}
