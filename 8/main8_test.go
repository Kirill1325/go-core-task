package main

import (
	"sync/atomic"
	"testing"
	"time"
)

// default Add, Done, Wait behavior
func TestCustomWaitGroupDefault(t *testing.T) {
	wg := NewCustomWaitGroup()

	var counter int64

	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if atomic.LoadInt64(&counter) != 3 {
			t.Errorf("Expected counter=3, got %d", counter)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timed out waiting for WaitGroup")
	}
}

// Wait returns immediately when nothing was added
func TestCustomWaitGroupNoAdd(t *testing.T) {
	wg := NewCustomWaitGroup()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("Wait() should return immediately when count is 0")
	}
}

// Multiple goroutines calling Wait()
func TestCustomWaitGroupMultipleWaiters(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(1)

	var unblocked atomic.Int64
	for range 3 {
		go func() {
			wg.Wait()
			unblocked.Add(1)
		}()
	}

	time.Sleep(100 * time.Millisecond)

	if unblocked.Load() != 0 {
		t.Fatal("Waiters should be blocked")
	}

	wg.Done()

	deadline := time.After(2 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatalf("Only %d/3 waiters unblocked", unblocked.Load())
		default:
			if unblocked.Load() == 3 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// Add multiple at once
func TestCustomWaitGroupAddMultiple(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(3)
	
	var counter int64
	for range 3 {
		go func() {
			atomic.AddInt64(&counter, 1)
			wg.Done()
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if atomic.LoadInt64(&counter) != 3 {
			t.Errorf("Expected counter=3, got %d", counter)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timed out")
	}
}

// Concurrent Add and Done from many goroutines
func TestCustomWaitGroupConcurrentAddDone(t *testing.T) {
	wg := NewCustomWaitGroup()

	var counter int64

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if atomic.LoadInt64(&counter) != 100 {
			t.Errorf("Expected counter=100, got %d", counter)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out with 100 goroutines")
	}
}

// Done before Wait (Pre-completed)
func TestCustomWaitGroupDoneBeforeWait(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(2)
	wg.Done()
	wg.Done()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("Wait() should return immediately when all Done() already called")
	}
}

// Reuse after completion
func TestCustomWaitGroupReuse(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(1)
	go func() {
		wg.Done()
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("First round timed out")
	}

	wg.Add(1)
	go func() {
		wg.Done()
	}()

	done2 := make(chan struct{})
	go func() {
		wg.Wait()
		close(done2)
	}()

	select {
	case <-done2:
	case <-time.After(1 * time.Second):
		t.Fatal("Second round timed out")
	}
}
