package main

import (
	"io"
	"net/http"
	"sync"
	"time"
)

type desktopSession struct {
	mu           sync.Mutex
	streams      int
	disconnected time.Time
	changed      chan struct{}
}

func newDesktopSession() *desktopSession {
	return &desktopSession{changed: make(chan struct{})}
}

func (s *desktopSession) track(change int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.streams += change
	if s.streams == 0 {
		s.disconnected = time.Now()
	}
	close(s.changed)
	s.changed = make(chan struct{})
}

// wait reports whether the desktop page ever connected. A brief gap between
// streams is normal when the window reloads or restores its connection.
func (s *desktopSession) wait(startup, reconnect time.Duration) bool {
	startupDeadline := time.Now().Add(startup)
	for {
		s.mu.Lock()
		streams, disconnected, changed := s.streams, s.disconnected, s.changed
		s.mu.Unlock()

		if streams > 0 {
			<-changed
			continue
		}
		deadline := startupDeadline
		if !disconnected.IsZero() {
			deadline = disconnected.Add(reconnect)
		}
		if remaining := time.Until(deadline); remaining > 0 {
			timer := time.NewTimer(remaining)
			select {
			case <-changed:
				timer.Stop()
			case <-timer.C:
			}
			continue
		}
		return !disconnected.IsZero()
	}
}

func (s *desktopSession) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Header.Get("Accept") != "text/event-stream" {
		http.Error(w, "Expected an event stream", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	controller := http.NewResponseController(w)
	const interval = 15 * time.Second
	pulse := func() error {
		if err := controller.SetWriteDeadline(time.Now().Add(2 * interval)); err != nil {
			return err
		}
		if _, err := io.WriteString(w, ": connected\n\n"); err != nil {
			return err
		}
		return controller.Flush()
	}
	if err := pulse(); err != nil {
		return
	}
	s.track(1)
	defer s.track(-1)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if err := pulse(); err != nil {
				return
			}
		}
	}
}
