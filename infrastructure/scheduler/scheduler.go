package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/vnafikov/common/stacktrace"

	"github.com/vnafikov/foundation/logger"
)

const (
	defaultPerStartDelay            = time.Minute // 1 minute.
	defaultLogInfoIntervalThreshold = time.Hour

	skipStackFramesCount = 4

	loggerAttrKeyTask     = "task"
	loggerAttrKeyDuration = "duration"
)

type Scheduler struct {
	tasks []*LoopTask
	// perStartDelay задаёт задержку перед стартом каждого периодического цикла. 0 отключает задержку.
	perStartDelay time.Duration
	// logInfoIntervalThreshold задаёт минимальный интервал задачи для логирования на уровне Info. При 0 все задачи логируются на Info.
	logInfoIntervalThreshold time.Duration
	wg                       *sync.WaitGroup
}

func (s *Scheduler) StartLoopTasksAndWait(ctx context.Context) {
	for _, task := range s.tasks {
		if task.ExecuteAtStart == ExecuteImmediately {
			s.wg.Add(1)
			go s.startTask(ctx, task)
		}
	}
	timer := time.NewTimer(0)

Loop:
	for _, task := range s.tasks {
		timer.Reset(s.perStartDelay)
		select {
		case <-timer.C:
			s.wg.Add(1)
			go s.startLoopTask(ctx, task)
		case <-ctx.Done():
			_ = timer.Stop()
			break Loop
		}
	}

	s.wg.Wait()
}

func (s *Scheduler) startTask(ctx context.Context, task *LoopTask) {
	defer s.wg.Done()

	s.execute(ctx, task)
}

func (s *Scheduler) startLoopTask(ctx context.Context, task *LoopTask) {
	defer s.wg.Done()

	ticker := time.NewTicker(task.Interval)
	defer ticker.Stop()

	if task.ExecuteAtStart == ExecuteAfterDelay {
		s.execute(ctx, task)
	}
	for {
		select {
		case <-ticker.C:
			s.execute(ctx, task)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) execute(ctx context.Context, task *LoopTask) {
	if ctx.Err() != nil || !task.isRunning.CompareAndSwap(false, true) {
		return
	}
	defer func() {
		if err := recover(); err != nil {
			msg := stacktrace.PanicMessage(err, skipStackFramesCount)
			logger.ErrorMsgWithoutStack(ctx, msg, slog.String(loggerAttrKeyTask, task.Description))
		}
		task.isRunning.Store(false)
	}()

	forDebug := task.Interval < s.logInfoIntervalThreshold
	isCompleted := false
	var logAttrs []slog.Attr
	if !forDebug || logger.ShouldLogDebug() {
		s.logStartTask(ctx, forDebug, task.Description)
		startTime := time.Now()
		defer func() { s.logTaskCompleted(ctx, forDebug, isCompleted, task.Description, logAttrs, startTime) }()
	}

	logAttrs, err := task.Handle(ctx)
	if err != nil {
		return
	}

	isCompleted = true
}

func (*Scheduler) logStartTask(ctx context.Context, forDebug bool, description string) {
	msg := "Start scheduled task."
	attr := slog.String(loggerAttrKeyTask, description)
	if forDebug {
		logger.Debug(ctx, msg, attr)
		return
	}

	logger.Info(ctx, msg, attr)
}

func (*Scheduler) logTaskCompleted(
	ctx context.Context,
	forDebug, isCompleted bool,
	description string,
	attrs []slog.Attr,
	startTime time.Time,
) {
	var msg string
	if isCompleted {
		msg = "Scheduled task completed."
	} else {
		msg = "Scheduled task is incomplete."
	}
	duration := time.Since(startTime)
	newAttrs := make([]slog.Attr, 0, len(attrs)+2) // +2: [loggerAttrKeyTask], [loggerAttrKeyDuration].
	newAttrs = append(newAttrs, slog.String(loggerAttrKeyTask, description))
	newAttrs = append(newAttrs, attrs...)
	newAttrs = append(newAttrs, slog.Duration(loggerAttrKeyDuration, duration))
	if forDebug {
		logger.Debug(ctx, msg, newAttrs...)
		return
	}

	logger.Info(ctx, msg, newAttrs...)
}

func New(tasks []*LoopTask, perStartDelay, logInfoIntervalThreshold time.Duration) Scheduler {
	return Scheduler{
		tasks:                    tasks,
		perStartDelay:            perStartDelay,
		logInfoIntervalThreshold: logInfoIntervalThreshold,
		wg:                       new(sync.WaitGroup),
	}
}

func Default(tasks []*LoopTask) Scheduler {
	return Scheduler{
		tasks:                    tasks,
		perStartDelay:            defaultPerStartDelay,
		logInfoIntervalThreshold: defaultLogInfoIntervalThreshold,
		wg:                       new(sync.WaitGroup),
	}
}
