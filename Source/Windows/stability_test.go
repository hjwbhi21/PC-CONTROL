package main

import (
	"io"
	"net"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type slowPC struct {
	entered, release chan struct{}
	calls            atomic.Int32
}

func (p *slowPC) Frame(ScreenProfile) ([]byte, error) {
	p.entered <- struct{}{}
	<-p.release
	return []byte{255, 216, 255, 217}, nil
}
func (p *slowPC) Metrics() (map[string]any, error) { return map[string]any{}, nil }
func (p *slowPC) Action(Action) error              { p.calls.Add(1); return nil }
func TestBusyBackendRejectsInsteadOfQueuing(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &slowPC{entered: make(chan struct{}, 1), release: make(chan struct{})}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	c := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin).Result().Cookies()[0]
	cookie := c.Name + "=" + c.Value
	done := make(chan int, 1)
	go func() { done <- call(s, "GET", "/api/frame?profile=eco", "", cookie, "").Code }()
	<-p.entered
	defer func() { close(p.release); <-done }()
	for _, request := range []struct{ method, path, body string }{{"POST", "/api/action", `{"kind":"volume_up"}`}, {"GET", "/api/metrics", ""}} {
		got := make(chan int, 1)
		go func() { got <- call(s, request.method, request.path, request.body, cookie, testOrigin).Code }()
		select {
		case status := <-got:
			if status != 503 {
				t.Fatalf("expected busy rejection, got %d", status)
			}
		case <-time.After(150 * time.Millisecond):
			t.Fatal("request queued behind a slow frame")
		}
	}
	if p.calls.Load() != 0 {
		t.Fatal("stale action executed")
	}
}
func TestPowerDeadlineBusyBackendFailsSafely(t *testing.T) {
	s, p, cookie := newPowerTest(t, 50*time.Millisecond)
	s.op.Lock()
	queuePower(t, s, cookie, "shutdown")
	time.Sleep(100 * time.Millisecond)
	got := state(t, s, cookie)
	s.op.Unlock()
	if got != "failed" {
		t.Fatalf("power queued behind backend: %s", got)
	}
	time.Sleep(50 * time.Millisecond)
	if p.actions.Load() != 0 {
		t.Fatal("delayed power executed")
	}
}

func TestSlowRequestDoesNotBlockHealth(t *testing.T) {
	s, _, cookie := newPowerTest(t, time.Second)
	reader, writer := io.Pipe()
	defer writer.Close()
	req := httptest.NewRequest("POST", testOrigin+"/api/action", reader)
	req.RemoteAddr = "192.168.1.9:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("X-PC-Control", "1")
	req.Header.Set("Cookie", cookie)
	done := make(chan struct{})
	go func() { s.ServeHTTP(httptest.NewRecorder(), req); close(done) }()
	defer func() { writer.Close(); <-done }()
	// A partial body proves the request reached its reader and is stalled.
	writer.Write([]byte("{"))
	health := make(chan int, 1)
	go func() { health <- call(s, "GET", "/api/health", "", cookie, "").Code }()
	select {
	case status := <-health:
		if status != 200 {
			t.Fatal(status)
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("slow body blocked session health")
	}
}
