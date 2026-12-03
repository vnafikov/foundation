package client

import "io"

// IdleReader продлевает ожидание при чтении очередной порции данных.
type IdleReader struct {
	body  io.ReadCloser
	timer *IdleTimer
}

func (idleReader IdleReader) Read(p []byte) (int, error) {
	n, err := idleReader.body.Read(p)
	if n > 0 {
		idleReader.timer.Reset()
	}
	return n, err
}

func (idleReader IdleReader) Close() error {
	return idleReader.body.Close()
}

func NewIdleReader(body io.ReadCloser, timer *IdleTimer) IdleReader {
	return IdleReader{body: body, timer: timer}
}
