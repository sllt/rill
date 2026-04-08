package worker

import (
	"context"
	"testing"

	"github.com/sllt/rill/workflow"
)

// Test workflow/activity functions for typed registration.
// These are compile-time type safety tests: if they compile, the types are correct.

func typedTestWf0(ctx workflow.Context) (int, error)                          { return 0, nil }
func typedTestWf1(ctx workflow.Context, s string) (int, error)                { return 0, nil }
func typedTestWf2(ctx workflow.Context, s string, n int) (int, error)         { return 0, nil }
func typedTestWf3(ctx workflow.Context, s string, n int, b bool) (int, error) { return 0, nil }
func typedTestWfNR0(ctx workflow.Context) error                               { return nil }
func typedTestWfNR1(ctx workflow.Context, s string) error                     { return nil }
func typedTestWfNR2(ctx workflow.Context, s string, n int) error              { return nil }
func typedTestWfNR3(ctx workflow.Context, s string, n int, b bool) error      { return nil }

func typedTestAct0(ctx context.Context) (int, error)                            { return 0, nil }
func typedTestAct1(ctx context.Context, s string) (int, error)                  { return 0, nil }
func typedTestAct2(ctx context.Context, s string, n int) (int, error)           { return 0, nil }
func typedTestAct3(ctx context.Context, s string, n int, b bool) (int, error)   { return 0, nil }
func typedTestActNR0(ctx context.Context) error                                 { return nil }
func typedTestActNR1(ctx context.Context, s string) error                       { return nil }
func typedTestActNR2(ctx context.Context, s string, n int) error                { return nil }
func typedTestActNR3(ctx context.Context, s string, n int, b bool) error        { return nil }

// TestTypedWorkflowRegistrationCompiles verifies that typed workflow functions
// satisfy the type constraints. This is primarily a compile-time check.
func TestTypedWorkflowRegistrationCompiles(t *testing.T) {
	// These variables prove the function references are compatible with the typed
	// registration function signatures. The actual registration requires a live
	// backend, so we just verify the type constraints at compile time.
	var _ workflow.WorkflowFunc0[int] = typedTestWf0
	var _ workflow.WorkflowFunc1[string, int] = typedTestWf1
	var _ workflow.WorkflowFunc2[string, int, int] = typedTestWf2
	var _ workflow.WorkflowFunc3[string, int, bool, int] = typedTestWf3

	var _ workflow.WorkflowFuncNoResult0 = typedTestWfNR0
	var _ workflow.WorkflowFuncNoResult1[string] = typedTestWfNR1
	var _ workflow.WorkflowFuncNoResult2[string, int] = typedTestWfNR2
	var _ workflow.WorkflowFuncNoResult3[string, int, bool] = typedTestWfNR3
}

// TestTypedActivityRegistrationCompiles verifies that typed activity functions
// satisfy the type constraints. This is primarily a compile-time check.
func TestTypedActivityRegistrationCompiles(t *testing.T) {
	var _ workflow.ActivityFunc0[int] = typedTestAct0
	var _ workflow.ActivityFunc1[string, int] = typedTestAct1
	var _ workflow.ActivityFunc2[string, int, int] = typedTestAct2
	var _ workflow.ActivityFunc3[string, int, bool, int] = typedTestAct3

	var _ workflow.ActivityFuncNoResult0 = typedTestActNR0
	var _ workflow.ActivityFuncNoResult1[string] = typedTestActNR1
	var _ workflow.ActivityFuncNoResult2[string, int] = typedTestActNR2
	var _ workflow.ActivityFuncNoResult3[string, int, bool] = typedTestActNR3
}
