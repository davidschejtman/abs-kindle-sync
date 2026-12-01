package main

import (
	"testing"
	"time"

	"github.com/josephyancey/abs-kindle-sync/app/internal/store"
)

// Status must answer while the syncer holds the book list (a slow request to Audiobookshelf),
// and must not hold s.mu while waiting for it: a login refresh under the book list takes s.mu.
func TestStatusDoesNotWaitForBookList(t *testing.T) {
	s := &service{state: &store.State{Books: map[string]*store.Book{"a": {}, "b": {}}}}
	if got := s.Status().Books; got != 2 {
		t.Fatalf("books = %d, want 2", got)
	}

	s.state.Mu.Lock()
	defer s.state.Mu.Unlock()
	done := make(chan int, 1)
	go func() { done <- s.Status().Books }()
	select {
	case got := <-done:
		if got != 2 {
			t.Fatalf("books while busy = %d, want the last known 2", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Status blocked on the book list")
	}

	// The syncer refreshing the login while it holds the book list
	refreshed := make(chan struct{})
	go func() {
		s.mu.Lock()
		s.mu.Unlock()
		close(refreshed)
	}()
	select {
	case <-refreshed:
	case <-time.After(2 * time.Second):
		t.Fatal("s.mu stayed locked")
	}
}
