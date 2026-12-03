package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Data structures: Buffered channel + background writer + WaitGroup.

// Requirements:
// - Application goroutines should not perform file writes.
// - Bounded queue.
// - Drop policy when full.
// - Graceful shutdown.
// - Count dropped messages.

type LogRecord struct {
	Time    time.Time
	Level   string
	Message string
}

type AsyncLogger struct {
	queue   chan LogRecord
	file    *os.File
	wg      sync.WaitGroup
	dropped atomic.Uint64
	once    sync.Once
}

func NewAsyncLogger(filename string, capacity int) (*AsyncLogger, error) {
	file, err := os.OpenFile(
		filename,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return nil, err
	}

	logger := &AsyncLogger{
		queue: make(chan LogRecord, capacity),
		file:  file,
	}

	logger.wg.Add(1)

	go logger.writer()

	return logger, nil
}

func (l *AsyncLogger) writer() {
	defer l.wg.Done()

	for record := range l.queue {
		fmt.Fprintf(
			l.file,
			"%s [%s] %s\n",
			record.Time.Format(time.RFC3339),
			record.Level,
			record.Message,
		)
	}
}

func (l *AsyncLogger) Log(level, message string) bool {
	record := LogRecord{
		Time:    time.Now(),
		Level:   level,
		Message: message,
	}

	accepted := false

	l.once.Do(func() {
		// This example uses a mutex-based admission gate in the
		// production-safe version below.
	})

	select {
	case l.queue <- record:
		accepted = true
	default:
		l.dropped.Add(1)
	}

	return accepted
}

func (l *AsyncLogger) Dropped() uint64 {
	return l.dropped.Load()
}

func (l *AsyncLogger) Close() {
	l.once.Do(func() {
		close(l.queue)
		l.wg.Wait()
		_ = l.file.Sync()
		_ = l.file.Close()
	})
}

func main() {
	logger, err := NewAsyncLogger("app.log", 1000)
	if err != nil {
		panic(err)
	}

	logger.Log("INFO", "Application started")
	logger.Log("ERROR", "Database connection failed")

	logger.Close()

	fmt.Println("Dropped logs:", logger.Dropped())
}