package main

import (
	"net"
	"testing"
	"time"
)

type streamPC struct {
	profile ScreenProfile
	calls   int
}

func (p *streamPC) Metrics() (map[string]any, error) { return map[string]any{}, nil }
func (p *streamPC) Frame(profile ScreenProfile) ([]byte, error) {
	p.profile = profile
	p.calls++
	return []byte{255, 216, 255, 217}, nil
}
func (p *streamPC) Action(a Action) error { return nil }
func TestScreenProfiles(t *testing.T) {
	for _, name := range []string{"eco", "smooth", "detail", ""} {
		p, ok := screenProfile(name)
		if !ok || p.MaxWidth < 1 || p.MaxHeight < 1 || p.MinInterval < 200*time.Millisecond || p.Quality < 40 || p.Quality > 85 {
			t.Fatal("invalid preset", name)
		}
		w, h := fitDimensions(1920, 1080, p)
		if w > p.MaxWidth || h > p.MaxHeight || w <= 0 || h <= 0 || abs(w*1080-h*1920) > 1920 {
			t.Fatal("distorted desktop", w, h)
		}
		w, h = fitDimensions(320, 200, p)
		if w != 320 || h != 200 {
			t.Fatal("upscaled small screen")
		}
	}
	if _, ok := screenProfile("custom:99999"); ok {
		t.Fatal("unbounded profile accepted")
	}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func TestStreamAPI(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &streamPC{}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	r := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	cs := r.Result().Cookies()
	cookie := cs[0].Name + "=" + cs[0].Value
	if call(s, "GET", "/api/frame?profile=detail", "", "", "").Code != 401 {
		t.Fatal("unauth frame")
	}
	if call(s, "GET", "/api/frame?profile=custom", "", ""+cookie, "").Code != 400 || p.calls != 0 {
		t.Fatal("invalid profile")
	}
	r = call(s, "GET", "/api/frame?profile=eco", "", cookie, "")
	if r.Code != 200 || p.profile.Name != "eco" || r.Header().Get("X-PC-Profile") != "eco" {
		t.Fatal("eco not delivered")
	}
	if call(s, "GET", "/api/frame?profile=smooth", "", cookie, "").Code != 429 || p.calls != 1 {
		t.Fatal("changing profile bypasses cadence")
	}
	time.Sleep(520 * time.Millisecond)
	r = call(s, "GET", "/api/frame?profile=detail", "", cookie, "")
	if r.Code != 200 || p.profile.Name != "detail" {
		t.Fatal("detail not delivered")
	}
}

type blockingStream struct{ entered, release chan struct{} }

func (p *blockingStream) Metrics() (map[string]any, error) { return map[string]any{}, nil }
func (p *blockingStream) Action(a Action) error            { return nil }
func (p *blockingStream) Frame(profile ScreenProfile) ([]byte, error) {
	p.entered <- struct{}{}
	<-p.release
	return []byte{255, 216, 255, 217}, nil
}
func TestNoQueuedFrameCapture(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &blockingStream{make(chan struct{}, 2), make(chan struct{}, 2)}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	r := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	cs := r.Result().Cookies()
	cookie := cs[0].Name + "=" + cs[0].Value
	done := make(chan int, 1)
	go func() { done <- call(s, "GET", "/api/frame?profile=smooth", "", cookie, "").Code }()
	<-p.entered
	time.Sleep(220 * time.Millisecond)
	second := make(chan int, 1)
	go func() { second <- call(s, "GET", "/api/frame?profile=smooth", "", cookie, "").Code }()
	select {
	case status := <-second:
		if status != 429 {
			t.Fatal("overlap must reject", status)
		}
	case <-time.After(150 * time.Millisecond):
		p.release <- struct{}{}
		p.release <- struct{}{}
		t.Fatal("second capture waited instead of rejecting")
	}
	p.release <- struct{}{}
	if <-done != 200 {
		t.Fatal("original frame failed")
	}
}
