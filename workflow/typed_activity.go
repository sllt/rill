package workflow

// Type-safe activity execution functions.
//
// These functions provide compile-time type checking for activity parameters and return types.
// They are thin wrappers around the existing ExecuteActivity function.

// ExecuteTypedActivity0 schedules an activity with no input parameters (type-safe).
func ExecuteTypedActivity0[TResult any](ctx Context, options ActivityOptions, activity ActivityFunc0[TResult]) Future[TResult] {
	return ExecuteActivity[TResult](ctx, options, activity)
}

// ExecuteTypedActivity1 schedules an activity with one input parameter (type-safe).
func ExecuteTypedActivity1[TInput, TResult any](ctx Context, options ActivityOptions, activity ActivityFunc1[TInput, TResult], input TInput) Future[TResult] {
	return ExecuteActivity[TResult](ctx, options, activity, input)
}

// ExecuteTypedActivity2 schedules an activity with two input parameters (type-safe).
func ExecuteTypedActivity2[TInput1, TInput2, TResult any](ctx Context, options ActivityOptions, activity ActivityFunc2[TInput1, TInput2, TResult], input1 TInput1, input2 TInput2) Future[TResult] {
	return ExecuteActivity[TResult](ctx, options, activity, input1, input2)
}

// ExecuteTypedActivity3 schedules an activity with three input parameters (type-safe).
func ExecuteTypedActivity3[TInput1, TInput2, TInput3, TResult any](ctx Context, options ActivityOptions, activity ActivityFunc3[TInput1, TInput2, TInput3, TResult], input1 TInput1, input2 TInput2, input3 TInput3) Future[TResult] {
	return ExecuteActivity[TResult](ctx, options, activity, input1, input2, input3)
}

// ExecuteTypedActivityNoResult0 schedules an activity with no input parameters that returns only an error (type-safe).
func ExecuteTypedActivityNoResult0(ctx Context, options ActivityOptions, activity ActivityFuncNoResult0) Future[any] {
	return ExecuteActivity[any](ctx, options, activity)
}

// ExecuteTypedActivityNoResult1 schedules an activity with one input parameter that returns only an error (type-safe).
func ExecuteTypedActivityNoResult1[TInput any](ctx Context, options ActivityOptions, activity ActivityFuncNoResult1[TInput], input TInput) Future[any] {
	return ExecuteActivity[any](ctx, options, activity, input)
}

// ExecuteTypedActivityNoResult2 schedules an activity with two input parameters that returns only an error (type-safe).
func ExecuteTypedActivityNoResult2[TInput1, TInput2 any](ctx Context, options ActivityOptions, activity ActivityFuncNoResult2[TInput1, TInput2], input1 TInput1, input2 TInput2) Future[any] {
	return ExecuteActivity[any](ctx, options, activity, input1, input2)
}

// ExecuteTypedActivityNoResult3 schedules an activity with three input parameters that returns only an error (type-safe).
func ExecuteTypedActivityNoResult3[TInput1, TInput2, TInput3 any](ctx Context, options ActivityOptions, activity ActivityFuncNoResult3[TInput1, TInput2, TInput3], input1 TInput1, input2 TInput2, input3 TInput3) Future[any] {
	return ExecuteActivity[any](ctx, options, activity, input1, input2, input3)
}
