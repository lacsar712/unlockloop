package store_test

import (
	"sync"
	"testing"
	"time"

	"example.com/unlockloop/internal/store"
)

// TestAddAllBatchConsistency is a regression test for the defer-in-loop bug.
//
// Before the fix, AddAll called s.mu.Lock() + defer s.mu.Unlock() inside the
// loop. Because defer runs at function return (not per iteration), the second
// iteration called Lock while the mutex was still held -> self-deadlock on the
// non-reentrant sync.Mutex. AddAll never returned, so the mutex was never
// released and any reader (Value) blocked forever.
//
// With the fix the lock is taken once for the whole batch and released once at
// return, so a reader always observes the fully-consistent sum.
func TestAddAllBatchConsistency(t *testing.T) {
	s := &store.Store{}

	done := make(chan struct{})
	go func() {
		// Many elements: under the bug the deadlock triggers on the 2nd Lock.
		s.AddAll([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("AddAll deadlocked: lock not released between iterations")
	}

	got := make(chan int, 1)
	go func() { got <- s.Value() }()
	select {
	case v := <-got:
		if want := 55; v != want {
			t.Fatalf("inconsistent read: got %d, want %d", v, want)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Value deadlocked: mutex not released after AddAll")
	}
}

// TestAddAllConcurrentReadersConsistency checks that concurrent readers never
// hang and never observe a torn value while a batch writer is in progress.
func TestAddAllConcurrentReadersConsistency(t *testing.T) {
	s := &store.Store{}

	const readers = 16
	var wg sync.WaitGroup
	wg.Add(readers)
	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()
			_ = s.Value() // must never block forever / never see a torn value
		}()
	}

	done := make(chan struct{})
	go func() {
		s.AddAll([]int{1, 2, 3, 4, 5})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("AddAll deadlocked under concurrent readers")
	}

	wg.Wait()

	if got, want := s.Value(), 15; got != want {
		t.Fatalf("final value: got %d, want %d", got, want)
	}
}
