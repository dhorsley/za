package main

import (
	"context"
	"sync"
	"sync/atomic"
)

// taskCancelState is shared by an async task's goroutine, nested calls, and
// cancel() callers. Cancellation is cooperative and idempotent.
type taskCancelState struct {
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.Mutex
	requested int32
	canceled  int32
	wake      chan struct{}
}

func newTaskCancelState(ctx context.Context, cancel context.CancelFunc) *taskCancelState {
	return &taskCancelState{ctx: ctx, cancel: cancel, wake: make(chan struct{})}
}

func (s *taskCancelState) Request() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if atomic.LoadInt32(&s.requested) == 1 {
		return false
	}
	atomic.StoreInt32(&s.requested, 1)
	atomic.StoreInt32(&s.canceled, 1)
	if s.wake != nil {
		close(s.wake)
	}
	s.wake = make(chan struct{})
	if s.cancel != nil {
		s.cancel()
	}
	return true
}

func (s *taskCancelState) IsCancelled() bool {
	return s != nil && atomic.LoadInt32(&s.canceled) == 1
}

func (s *taskCancelState) Done() <-chan struct{} {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.wake
}

// MarkDelivered clears a cancellation request after the cancellable exception
// has been raised/handled so cleanup/catch code can execute normally.
func (s *taskCancelState) MarkDelivered() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if atomic.LoadInt32(&s.canceled) == 1 {
		atomic.StoreInt32(&s.canceled, 0)
	}
	s.mu.Unlock()
}

type taskCancelContextKey int

const taskCancelStateKey taskCancelContextKey = 1

func taskCancelStateFromCtx(ctx context.Context) *taskCancelState {
	if ctx == nil {
		return nil
	}
	s, _ := ctx.Value(taskCancelStateKey).(*taskCancelState)
	return s
}

// taskGoroutineStates maps the executing goroutine ID to its task cancellation
// state so a no-argument cancel() called inside an async task can self-cancel.
var taskGoroutineStates sync.Map // map[uint64]*taskCancelState

func currentTaskCancelState() *taskCancelState {
	if v, ok := taskGoroutineStates.Load(getGoroutineID()); ok {
		return v.(*taskCancelState)
	}
	return nil
}
