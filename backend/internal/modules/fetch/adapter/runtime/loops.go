package runtime

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
)

const (
	DefaultExecutorPoll   = 2 * time.Second
	DefaultAttemptTimeout = 2 * time.Minute
	DefaultConcurrency    = 5
)

type Loops struct {
	svc            *service.Service
	executorPoll   time.Duration
	attemptTimeout time.Duration
	concurrency    int
	stop           context.CancelFunc
	cancelWork     context.CancelCauseFunc
	done           chan struct{}
}

func NewLoops(svc *service.Service, executorPoll, attemptTimeout time.Duration, concurrency int) *Loops {
	if executorPoll <= 0 {
		executorPoll = DefaultExecutorPoll
	}
	if attemptTimeout <= 0 {
		attemptTimeout = DefaultAttemptTimeout
	}
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	return &Loops{svc: svc, executorPoll: executorPoll, attemptTimeout: attemptTimeout, concurrency: concurrency}
}

// Start recovers interrupted jobs before launching the scheduler and executor.
func (l *Loops) Start(ctx context.Context) error {
	if err := l.svc.RecoverInterruptedFetchJobs(ctx); err != nil {
		return err
	}
	l.scheduleOnce(ctx)
	loopCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	workCtx, cancelWork := context.WithCancelCause(context.WithoutCancel(ctx))
	l.stop, l.cancelWork, l.done = stop, cancelWork, make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); l.runScheduler(loopCtx) }()
		go func() { defer wg.Done(); l.runExecutor(loopCtx, workCtx) }()
		wg.Wait()
		close(l.done)
	}()
	return nil
}

// Stop stops accepting work and waits for active attempts until ctx expires.
func (l *Loops) Stop(ctx context.Context) {
	l.stop()
	select {
	case <-l.done:
	case <-ctx.Done():
		l.cancelWork(service.ErrWorkerStopping)
	}
}

func (l *Loops) runScheduler(ctx context.Context) {
	ticker := time.NewTicker(l.svc.ScheduleInterval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.scheduleOnce(ctx)
		}
	}
}

func (l *Loops) scheduleOnce(ctx context.Context) {
	if _, err := l.svc.ScheduleRound(ctx); err != nil && ctx.Err() == nil {
		log.Printf("fetch schedule round: %v", err)
	}
}

func (l *Loops) runExecutor(ctx, workCtx context.Context) {
	ticker := time.NewTicker(l.executorPoll)
	defer ticker.Stop()
	completed := make(chan uuid.UUID, l.concurrency)
	active := make(map[uuid.UUID]bool)
	launch := func() {
		jobs, err := l.svc.ClaimableFetchJobs(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("fetch executor: %v", err)
			}
			return
		}
		for _, job := range jobs {
			if len(active) >= l.concurrency || ctx.Err() != nil {
				break
			}
			if active[job.ID] {
				continue
			}
			active[job.ID] = true
			go func(id uuid.UUID) {
				attemptCtx, cancel := context.WithTimeout(workCtx, l.attemptTimeout)
				defer cancel()
				if _, err := l.svc.ExecuteFetchJob(attemptCtx, id); err != nil && workCtx.Err() == nil {
					log.Printf("fetch executor: %v", err)
				}
				completed <- id
			}(job.ID)
		}
	}
	for {
		select {
		case <-ctx.Done():
			for len(active) > 0 {
				id := <-completed
				delete(active, id)
			}
			return
		case id := <-completed:
			delete(active, id)
			launch()
		case <-ticker.C:
			launch()
		}
	}
}
