package main

import (
	"sync"
	"testing"
	"time"
)

func TestGetLogsShutdown(t *testing.T) {
	quit := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	logs := getLogs("auth", quit, &wg)

	time.Sleep(300 * time.Millisecond)

	close(quit)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Service did not shut down within 2 seconds")
	}

	_, ok := <-logs
	if ok {
		t.Error("Expected log channel to be closed after shutdown")
	}
}

func TestMergeLogsAllChannelsClosed(t *testing.T) {
	quit := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(3)
	ch1 := getLogs("auth", quit, &wg)
	ch2 := getLogs("payments", quit, &wg)
	ch3 := getLogs("orders", quit, &wg)

	merged := mergeLogs(ch1, ch2, ch3)

	time.Sleep(200 * time.Millisecond)

	close(quit)
	wg.Wait()

	timeout := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-merged:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("Merged channel was not closed after all services shut down")
		}
	}
}

func TestNoLogsAfterShutdown(t *testing.T) {
	quit := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	logs := getLogs("auth", quit, &wg)

	time.Sleep(100 * time.Millisecond)

	close(quit)
	wg.Wait()

	count := 0
	timeout := time.After(500 * time.Millisecond)
	for {
		select {
		case log, ok := <-logs:
			if ok {
				count++
				t.Logf("Unexpected log after shutdown: %+v", log)
			}
		case <-timeout:
			if count > 0 {
				t.Errorf("Received %d logs after shutdown", count)
			}
			return
		}
	}
}
