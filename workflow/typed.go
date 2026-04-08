package workflow

import "context"

// Type-safe workflow and activity function types.
//
// These types provide compile-time type checking for workflow and activity functions,
// complementing the existing untyped Workflow/Activity (interface{}) API.
// The untyped API remains fully supported for backward compatibility.
//
// For workflows with more than 3 input parameters, use a struct to bundle parameters.

// ---------------------------------------------------------------------------
// Workflow function types
// ---------------------------------------------------------------------------

// WorkflowFunc0 is a workflow function with no input parameters.
type WorkflowFunc0[TResult any] func(Context) (TResult, error)

// WorkflowFunc1 is a workflow function with one input parameter.
type WorkflowFunc1[TInput, TResult any] func(Context, TInput) (TResult, error)

// WorkflowFunc2 is a workflow function with two input parameters.
type WorkflowFunc2[TInput1, TInput2, TResult any] func(Context, TInput1, TInput2) (TResult, error)

// WorkflowFunc3 is a workflow function with three input parameters.
type WorkflowFunc3[TInput1, TInput2, TInput3, TResult any] func(Context, TInput1, TInput2, TInput3) (TResult, error)

// WorkflowFuncNoResult0 is a workflow function with no input parameters that returns only an error.
type WorkflowFuncNoResult0 func(Context) error

// WorkflowFuncNoResult1 is a workflow function with one input parameter that returns only an error.
type WorkflowFuncNoResult1[TInput any] func(Context, TInput) error

// WorkflowFuncNoResult2 is a workflow function with two input parameters that returns only an error.
type WorkflowFuncNoResult2[TInput1, TInput2 any] func(Context, TInput1, TInput2) error

// WorkflowFuncNoResult3 is a workflow function with three input parameters that returns only an error.
type WorkflowFuncNoResult3[TInput1, TInput2, TInput3 any] func(Context, TInput1, TInput2, TInput3) error

// ---------------------------------------------------------------------------
// Activity function types
// ---------------------------------------------------------------------------

// ActivityFunc0 is an activity function with no input parameters.
type ActivityFunc0[TResult any] func(context.Context) (TResult, error)

// ActivityFunc1 is an activity function with one input parameter.
type ActivityFunc1[TInput, TResult any] func(context.Context, TInput) (TResult, error)

// ActivityFunc2 is an activity function with two input parameters.
type ActivityFunc2[TInput1, TInput2, TResult any] func(context.Context, TInput1, TInput2) (TResult, error)

// ActivityFunc3 is an activity function with three input parameters.
type ActivityFunc3[TInput1, TInput2, TInput3, TResult any] func(context.Context, TInput1, TInput2, TInput3) (TResult, error)

// ActivityFuncNoResult0 is an activity function with no input parameters that returns only an error.
type ActivityFuncNoResult0 func(context.Context) error

// ActivityFuncNoResult1 is an activity function with one input parameter that returns only an error.
type ActivityFuncNoResult1[TInput any] func(context.Context, TInput) error

// ActivityFuncNoResult2 is an activity function with two input parameters that returns only an error.
type ActivityFuncNoResult2[TInput1, TInput2 any] func(context.Context, TInput1, TInput2) error

// ActivityFuncNoResult3 is an activity function with three input parameters that returns only an error.
type ActivityFuncNoResult3[TInput1, TInput2, TInput3 any] func(context.Context, TInput1, TInput2, TInput3) error
