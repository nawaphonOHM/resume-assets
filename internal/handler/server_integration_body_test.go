package handler

import (
	"io"
	"sync"
)

type integrationBody struct {
	reader io.Reader
	closed chan struct{}
	once   sync.Once
	mu     sync.Mutex
	reads  int
}

func (b *integrationBody) Read(p []byte) (int, error) {
	b.mu.Lock()
	b.reads++
	b.mu.Unlock()
	return b.reader.Read(p)
}

func (b *integrationBody) readCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.reads
}

func (b *integrationBody) Close() error {
	b.once.Do(func() { close(b.closed) })
	return nil
}
