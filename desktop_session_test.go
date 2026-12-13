package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDesktopSessionStartupTimeout(t *testing.T) {
	session := newDesktopSession()
	if session.wait(10*time.Millisecond, time.Second) {
		t.Fatal("startup succeeded without a browser page")
	}
}

func TestDesktopSessionSurvivesPageReload(t *testing.T) {
	session := newDesktopSession()
	server := httptest.NewServer(http.HandlerFunc(session.serve))
	t.Cleanup(server.Close)
	client := server.Client()
	client.Timeout = 3 * time.Second

	open := func() io.ReadCloser {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept", "text/event-stream")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/event-stream" {
			res.Body.Close()
			t.Fatalf("unexpected stream response: %s", res.Status)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res.Body
	}

	first := open()
	done := make(chan bool, 1)
	const reconnect = 250 * time.Millisecond
	go func() { done <- session.wait(time.Second, reconnect) }()
	first.Close()
	reloaded := open()
	select {
	case <-done:
		t.Fatal("the service stopped during a page reload")
	case <-time.After(2 * reconnect):
	}
	reloaded.Close()
	select {
	case connected := <-done:
		if !connected {
			t.Fatal("the service did not recognize the browser page")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the service did not stop after the final window closed")
	}
}
