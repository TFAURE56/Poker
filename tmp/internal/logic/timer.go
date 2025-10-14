package logic

import (
	"sync"
	"time"
)

type CountdownTimer struct {
	duration  time.Duration
	remaining time.Duration
	running   bool
	mu        sync.Mutex
	stopChan  chan struct{}
}

func NewCountdownTimer(d time.Duration) *CountdownTimer {
	return &CountdownTimer{
		duration:  d,
		remaining: d,
	}
}

func (t *CountdownTimer) Start(onTick func(time.Duration)) {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return
	}
	t.running = true
	t.stopChan = make(chan struct{})
	t.mu.Unlock()

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				t.mu.Lock()
				t.remaining -= time.Second
				if t.remaining <= 0 {
					t.remaining = 0
					t.running = false
					t.mu.Unlock()
					onTick(0)
					return
				}
				rem := t.remaining
				t.mu.Unlock()
				onTick(rem)
			case <-t.stopChan:
				return
			}
		}
	}()
}

func (t *CountdownTimer) Pause() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.running {
		t.running = false
		close(t.stopChan)
	}
}

func (t *CountdownTimer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.running {
		close(t.stopChan)
	}
	t.remaining = t.duration
	t.running = false
}

func (t *CountdownTimer) Remaining() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.remaining
}

func (t *CountdownTimer) IsRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.running
}
