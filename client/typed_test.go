package client

import (
	"context"
	"log/slog"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/sllt/rill/backend"
	"github.com/sllt/rill/backend/converter"
	"github.com/sllt/rill/internal/metrics"
	"github.com/sllt/rill/workflow"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace/noop"
)

// Test workflow functions for typed API

func typedClientWf0(ctx workflow.Context) (int, error)                          { return 42, nil }
func typedClientWf1(ctx workflow.Context, s string) (int, error)                { return len(s), nil }
func typedClientWf2(ctx workflow.Context, s string, n int) (int, error)         { return len(s) + n, nil }
func typedClientWf3(ctx workflow.Context, s string, n int, b bool) (int, error) { return 0, nil }
func typedClientWfNR0(ctx workflow.Context) error                               { return nil }
func typedClientWfNR1(ctx workflow.Context, s string) error                     { return nil }
func typedClientWfNR2(ctx workflow.Context, s string, n int) error              { return nil }
func typedClientWfNR3(ctx workflow.Context, s string, n int, b bool) error      { return nil }

func newMockClient() (*Client, *backend.MockBackend) {
	b := &backend.MockBackend{}
	b.On("Options").Return(backend.ApplyOptions(backend.WithConverter(converter.DefaultConverter), backend.WithLogger(slog.Default())))
	b.On("Tracer").Return(noop.NewTracerProvider().Tracer("test"))
	b.On("Metrics").Return(metrics.NewNoopMetricsClient())
	b.On("CreateWorkflowInstance", mock.Anything, mock.Anything, mock.Anything).Return(nil, nil)

	c := &Client{
		backend: b,
		clock:   clock.New(),
	}

	return c, b
}

func TestCreateTypedWorkflowInstance(t *testing.T) {
	c, b := newMockClient()
	ctx := context.Background()

	opts := func() WorkflowInstanceOptions {
		return WorkflowInstanceOptions{InstanceID: "test-id-0"}
	}

	inst, err := CreateTypedWorkflowInstance0[int](ctx, c, opts(), typedClientWf0)
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstance1[string, int](ctx, c, WorkflowInstanceOptions{InstanceID: "test-id-1"}, typedClientWf1, "hello")
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstance2[string, int, int](ctx, c, WorkflowInstanceOptions{InstanceID: "test-id-2"}, typedClientWf2, "hello", 5)
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstance3[string, int, bool, int](ctx, c, WorkflowInstanceOptions{InstanceID: "test-id-3"}, typedClientWf3, "hello", 5, true)
	require.NoError(t, err)
	require.NotNil(t, inst)

	b.AssertExpectations(t)
}

func TestCreateTypedWorkflowInstanceNoResult(t *testing.T) {
	c, b := newMockClient()
	ctx := context.Background()

	inst, err := CreateTypedWorkflowInstanceNoResult0(ctx, c, WorkflowInstanceOptions{InstanceID: "test-nr-0"}, typedClientWfNR0)
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstanceNoResult1[string](ctx, c, WorkflowInstanceOptions{InstanceID: "test-nr-1"}, typedClientWfNR1, "hello")
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstanceNoResult2[string, int](ctx, c, WorkflowInstanceOptions{InstanceID: "test-nr-2"}, typedClientWfNR2, "hello", 5)
	require.NoError(t, err)
	require.NotNil(t, inst)

	inst, err = CreateTypedWorkflowInstanceNoResult3[string, int, bool](ctx, c, WorkflowInstanceOptions{InstanceID: "test-nr-3"}, typedClientWfNR3, "hello", 5, true)
	require.NoError(t, err)
	require.NotNil(t, inst)

	b.AssertExpectations(t)
}

func TestCreateTypedWorkflowInstanceRequiresInstanceID(t *testing.T) {
	c, _ := newMockClient()
	ctx := context.Background()

	// Empty InstanceID should fail (same behavior as untyped API)
	_, err := CreateTypedWorkflowInstance1[string, int](ctx, c, WorkflowInstanceOptions{}, typedClientWf1, "hello")
	require.Error(t, err)
}
