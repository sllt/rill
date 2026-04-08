package workflow

// Type-safe sub-workflow creation functions.
//
// These functions provide compile-time type checking for sub-workflow parameters and return types.
// They are thin wrappers around the existing CreateSubWorkflowInstance function.

// CreateTypedSubWorkflow0 creates a sub-workflow with no input parameters (type-safe).
func CreateTypedSubWorkflow0[TResult any](ctx Context, options SubWorkflowOptions, wf WorkflowFunc0[TResult]) Future[TResult] {
	return CreateSubWorkflowInstance[TResult](ctx, options, wf)
}

// CreateTypedSubWorkflow1 creates a sub-workflow with one input parameter (type-safe).
func CreateTypedSubWorkflow1[TInput, TResult any](ctx Context, options SubWorkflowOptions, wf WorkflowFunc1[TInput, TResult], input TInput) Future[TResult] {
	return CreateSubWorkflowInstance[TResult](ctx, options, wf, input)
}

// CreateTypedSubWorkflow2 creates a sub-workflow with two input parameters (type-safe).
func CreateTypedSubWorkflow2[TInput1, TInput2, TResult any](ctx Context, options SubWorkflowOptions, wf WorkflowFunc2[TInput1, TInput2, TResult], input1 TInput1, input2 TInput2) Future[TResult] {
	return CreateSubWorkflowInstance[TResult](ctx, options, wf, input1, input2)
}

// CreateTypedSubWorkflow3 creates a sub-workflow with three input parameters (type-safe).
func CreateTypedSubWorkflow3[TInput1, TInput2, TInput3, TResult any](ctx Context, options SubWorkflowOptions, wf WorkflowFunc3[TInput1, TInput2, TInput3, TResult], input1 TInput1, input2 TInput2, input3 TInput3) Future[TResult] {
	return CreateSubWorkflowInstance[TResult](ctx, options, wf, input1, input2, input3)
}

// CreateTypedSubWorkflowNoResult0 creates a sub-workflow with no input parameters that returns only an error (type-safe).
func CreateTypedSubWorkflowNoResult0(ctx Context, options SubWorkflowOptions, wf WorkflowFuncNoResult0) Future[any] {
	return CreateSubWorkflowInstance[any](ctx, options, wf)
}

// CreateTypedSubWorkflowNoResult1 creates a sub-workflow with one input parameter that returns only an error (type-safe).
func CreateTypedSubWorkflowNoResult1[TInput any](ctx Context, options SubWorkflowOptions, wf WorkflowFuncNoResult1[TInput], input TInput) Future[any] {
	return CreateSubWorkflowInstance[any](ctx, options, wf, input)
}

// CreateTypedSubWorkflowNoResult2 creates a sub-workflow with two input parameters that returns only an error (type-safe).
func CreateTypedSubWorkflowNoResult2[TInput1, TInput2 any](ctx Context, options SubWorkflowOptions, wf WorkflowFuncNoResult2[TInput1, TInput2], input1 TInput1, input2 TInput2) Future[any] {
	return CreateSubWorkflowInstance[any](ctx, options, wf, input1, input2)
}

// CreateTypedSubWorkflowNoResult3 creates a sub-workflow with three input parameters that returns only an error (type-safe).
func CreateTypedSubWorkflowNoResult3[TInput1, TInput2, TInput3 any](ctx Context, options SubWorkflowOptions, wf WorkflowFuncNoResult3[TInput1, TInput2, TInput3], input1 TInput1, input2 TInput2, input3 TInput3) Future[any] {
	return CreateSubWorkflowInstance[any](ctx, options, wf, input1, input2, input3)
}
