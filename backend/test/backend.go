package test

import (
	"context"

	"github.com/sllt/rill/backend"
	"github.com/sllt/rill/backend/history"
)

type TestBackend interface {
	backend.Backend

	GetFutureEvents(ctx context.Context) ([]*history.Event, error)
}
