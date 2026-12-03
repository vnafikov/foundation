package client

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// IdleTimer продлевает ожидание до остановки запроса.
type IdleTimer struct {
	timeout   time.Duration
	timer     *time.Timer
	isStopped bool
	mu        sync.Mutex
}

// WrapRequest сохраняет размер тела и оборачивает тела первоначальной и повторной отправки.
func (idleTimer *IdleTimer) WrapRequest(request *http.Request) {
	if request.Body == nil || request.Body == http.NoBody {
		return
	}

	request.Body = NewIdleReader(request.Body, idleTimer)
	if getBody := request.GetBody; getBody != nil {
		request.GetBody = func() (io.ReadCloser, error) {
			body, err := getBody()
			if err != nil {
				return nil, err
			}
			return NewIdleReader(body, idleTimer), nil
		}
	}
}

func (idleTimer *IdleTimer) Reset() {
	idleTimer.mu.Lock()
	defer idleTimer.mu.Unlock()

	if !idleTimer.isStopped {
		idleTimer.timer.Reset(idleTimer.timeout)
	}
}

func (idleTimer *IdleTimer) Stop() {
	idleTimer.mu.Lock()
	defer idleTimer.mu.Unlock()

	idleTimer.isStopped = true
	idleTimer.timer.Stop()
}

func NewIdleTimer(timeout time.Duration, onTimeout func()) *IdleTimer {
	return &IdleTimer{
		timeout: timeout,
		timer:   time.AfterFunc(timeout, onTimeout),
	}
}
