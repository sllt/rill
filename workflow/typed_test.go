package workflow

import (
	"context"
	"testing"
)

// These tests verify that the typed function types correctly constrain signatures
// at compile time. If these compile, the type constraints are working.

// --- Test workflow functions ---

func testWf0(ctx Context) (int, error)                          { return 0, nil }
func testWf1(ctx Context, s string) (int, error)                { return 0, nil }
func testWf2(ctx Context, s string, n int) (int, error)         { return 0, nil }
func testWf3(ctx Context, s string, n int, b bool) (int, error) { return 0, nil }
func testWfNoResult0(ctx Context) error                         { return nil }
func testWfNoResult1(ctx Context, s string) error               { return nil }
func testWfNoResult2(ctx Context, s string, n int) error        { return nil }
func testWfNoResult3(ctx Context, s string, n int, b bool) error {
	return nil
}

// --- Test activity functions ---

func testAct0(ctx context.Context) (int, error)                           { return 0, nil }
func testAct1(ctx context.Context, s string) (int, error)                 { return 0, nil }
func testAct2(ctx context.Context, s string, n int) (int, error)          { return 0, nil }
func testAct3(ctx context.Context, s string, n int, b bool) (int, error)  { return 0, nil }
func testActNoResult0(ctx context.Context) error                          { return nil }
func testActNoResult1(ctx context.Context, s string) error                { return nil }
func testActNoResult2(ctx context.Context, s string, n int) error         { return nil }
func testActNoResult3(ctx context.Context, s string, n int, b bool) error { return nil }

func TestTypedWorkflowFuncTypes(t *testing.T) {
	// These assignments verify that the function types constrain correctly at compile time.
	// If any of these fail to compile, the type definition is wrong.

	var _ WorkflowFunc0[int] = testWf0
	var _ WorkflowFunc1[string, int] = testWf1
	var _ WorkflowFunc2[string, int, int] = testWf2
	var _ WorkflowFunc3[string, int, bool, int] = testWf3

	var _ WorkflowFuncNoResult0 = testWfNoResult0
	var _ WorkflowFuncNoResult1[string] = testWfNoResult1
	var _ WorkflowFuncNoResult2[string, int] = testWfNoResult2
	var _ WorkflowFuncNoResult3[string, int, bool] = testWfNoResult3
}

func TestTypedActivityFuncTypes(t *testing.T) {
	var _ ActivityFunc0[int] = testAct0
	var _ ActivityFunc1[string, int] = testAct1
	var _ ActivityFunc2[string, int, int] = testAct2
	var _ ActivityFunc3[string, int, bool, int] = testAct3

	var _ ActivityFuncNoResult0 = testActNoResult0
	var _ ActivityFuncNoResult1[string] = testActNoResult1
	var _ ActivityFuncNoResult2[string, int] = testActNoResult2
	var _ ActivityFuncNoResult3[string, int, bool] = testActNoResult3
}

// TestTypedWorkflowFuncAssignability ensures typed funcs can be passed to untyped API.
func TestTypedWorkflowFuncAssignability(t *testing.T) {
	var wf0 WorkflowFunc0[int] = testWf0
	var wf1 WorkflowFunc1[string, int] = testWf1
	var wf2 WorkflowFunc2[string, int, int] = testWf2
	var wf3 WorkflowFunc3[string, int, bool, int] = testWf3

	var _ Workflow = wf0
	var _ Workflow = wf1
	var _ Workflow = wf2
	var _ Workflow = wf3

	var wfnr0 WorkflowFuncNoResult0 = testWfNoResult0
	var wfnr1 WorkflowFuncNoResult1[string] = testWfNoResult1
	var wfnr2 WorkflowFuncNoResult2[string, int] = testWfNoResult2
	var wfnr3 WorkflowFuncNoResult3[string, int, bool] = testWfNoResult3

	var _ Workflow = wfnr0
	var _ Workflow = wfnr1
	var _ Workflow = wfnr2
	var _ Workflow = wfnr3
}

// TestTypedActivityFuncAssignability ensures typed funcs can be passed to untyped API.
func TestTypedActivityFuncAssignability(t *testing.T) {
	var a0 ActivityFunc0[int] = testAct0
	var a1 ActivityFunc1[string, int] = testAct1
	var a2 ActivityFunc2[string, int, int] = testAct2
	var a3 ActivityFunc3[string, int, bool, int] = testAct3

	var _ Activity = a0
	var _ Activity = a1
	var _ Activity = a2
	var _ Activity = a3

	var anr0 ActivityFuncNoResult0 = testActNoResult0
	var anr1 ActivityFuncNoResult1[string] = testActNoResult1
	var anr2 ActivityFuncNoResult2[string, int] = testActNoResult2
	var anr3 ActivityFuncNoResult3[string, int, bool] = testActNoResult3

	var _ Activity = anr0
	var _ Activity = anr1
	var _ Activity = anr2
	var _ Activity = anr3
}
