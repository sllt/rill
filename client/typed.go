package client

import (
	"context"
	"time"

	"github.com/sllt/rill/workflow"
)

// Type-safe workflow instance creation functions.
//
// These functions provide compile-time type checking for workflow parameters,
// complementing the existing untyped CreateWorkflowInstance method.

// CreateTypedWorkflowInstance0 creates a workflow instance with no input parameters (type-safe).
func CreateTypedWorkflowInstance0[TResult any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFunc0[TResult]) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf)
}

// CreateTypedWorkflowInstance1 creates a workflow instance with one input parameter (type-safe).
func CreateTypedWorkflowInstance1[TInput, TResult any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFunc1[TInput, TResult], input TInput) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input)
}

// CreateTypedWorkflowInstance2 creates a workflow instance with two input parameters (type-safe).
func CreateTypedWorkflowInstance2[TInput1, TInput2, TResult any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFunc2[TInput1, TInput2, TResult], input1 TInput1, input2 TInput2) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input1, input2)
}

// CreateTypedWorkflowInstance3 creates a workflow instance with three input parameters (type-safe).
func CreateTypedWorkflowInstance3[TInput1, TInput2, TInput3, TResult any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFunc3[TInput1, TInput2, TInput3, TResult], input1 TInput1, input2 TInput2, input3 TInput3) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input1, input2, input3)
}

// CreateTypedWorkflowInstanceNoResult0 creates a workflow instance with no input parameters that returns only error (type-safe).
func CreateTypedWorkflowInstanceNoResult0(ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFuncNoResult0) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf)
}

// CreateTypedWorkflowInstanceNoResult1 creates a workflow instance with one input parameter that returns only error (type-safe).
func CreateTypedWorkflowInstanceNoResult1[TInput any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFuncNoResult1[TInput], input TInput) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input)
}

// CreateTypedWorkflowInstanceNoResult2 creates a workflow instance with two input parameters that returns only error (type-safe).
func CreateTypedWorkflowInstanceNoResult2[TInput1, TInput2 any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFuncNoResult2[TInput1, TInput2], input1 TInput1, input2 TInput2) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input1, input2)
}

// CreateTypedWorkflowInstanceNoResult3 creates a workflow instance with three input parameters that returns only error (type-safe).
func CreateTypedWorkflowInstanceNoResult3[TInput1, TInput2, TInput3 any](ctx context.Context, c *Client, options WorkflowInstanceOptions, wf workflow.WorkflowFuncNoResult3[TInput1, TInput2, TInput3], input1 TInput1, input2 TInput2, input3 TInput3) (*workflow.Instance, error) {
	return c.CreateWorkflowInstance(ctx, options, wf, input1, input2, input3)
}

// Type-safe workflow result retrieval functions.

// GetTypedWorkflowResult1 gets the result of a workflow with one input parameter (type-safe).
// It waits for the workflow to finish or until the timeout expires.
func GetTypedWorkflowResult1[TInput, TResult any](ctx context.Context, c *Client, wf workflow.WorkflowFunc1[TInput, TResult], instance *workflow.Instance, timeout time.Duration) (TResult, error) {
	_ = wf // used only for type inference
	return GetWorkflowResult[TResult](ctx, c, instance, timeout)
}

// GetTypedWorkflowResult0 gets the result of a workflow with no input parameters (type-safe).
func GetTypedWorkflowResult0[TResult any](ctx context.Context, c *Client, wf workflow.WorkflowFunc0[TResult], instance *workflow.Instance, timeout time.Duration) (TResult, error) {
	_ = wf
	return GetWorkflowResult[TResult](ctx, c, instance, timeout)
}

// GetTypedWorkflowResult2 gets the result of a workflow with two input parameters (type-safe).
func GetTypedWorkflowResult2[TInput1, TInput2, TResult any](ctx context.Context, c *Client, wf workflow.WorkflowFunc2[TInput1, TInput2, TResult], instance *workflow.Instance, timeout time.Duration) (TResult, error) {
	_ = wf
	return GetWorkflowResult[TResult](ctx, c, instance, timeout)
}

// GetTypedWorkflowResult3 gets the result of a workflow with three input parameters (type-safe).
func GetTypedWorkflowResult3[TInput1, TInput2, TInput3, TResult any](ctx context.Context, c *Client, wf workflow.WorkflowFunc3[TInput1, TInput2, TInput3, TResult], instance *workflow.Instance, timeout time.Duration) (TResult, error) {
	_ = wf
	return GetWorkflowResult[TResult](ctx, c, instance, timeout)
}
