package store_test

import (
	"testing"
	"time"
	"example.com/unlockloop/internal/store"
)

func TestAddAllThenRead(t *testing.T) {
	s := &store.Store{}
	done := make(chan struct{})
	go func() {
		s.AddAll([]int{1, 2, 3})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("AddAll hung")
	}
	got := make(chan int, 1)
	go func() { got <- s.Value() }()
	select {
	case v := <-got:
		if v != 6 {
			t.Fatalf("v=%d", v)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Value hung")
	}
}
