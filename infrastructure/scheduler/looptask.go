package scheduler

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

const (
	ExecuteImmediately Execute = iota
	ExecuteAfterDelay
	ExecuteAfterInterval
)

type Execute uint8

type LoopTask struct {
	Interval       time.Duration
	ExecuteAtStart Execute
	Handle         func(ctx context.Context) (logAttrs []slog.Attr, err error)
	Description    string
	isRunning      atomic.Bool
}
