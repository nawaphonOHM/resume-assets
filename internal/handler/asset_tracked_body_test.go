package handler

import "io"

type trackedHandlerBody struct {
	closed    bool
	readCalls int
}

func (b *trackedHandlerBody) Read([]byte) (int, error) {
	b.readCalls++
	return 0, io.EOF
}

func (b *trackedHandlerBody) Close() error {
	b.closed = true
	return nil
}
