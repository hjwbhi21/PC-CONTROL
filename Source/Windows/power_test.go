package main

import (
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

type powerPC struct {
	actions atomic.Int32
	fail    bool
}

func (p *powerPC) Metrics() (map[string]any, error)    { return map[string]any{}, nil }
func (p *powerPC) Frame(ScreenProfile) ([]byte, error) { return nil, nil }
func (p *powerPC) Action(a Action) error {
	p.actions.Add(1)
	if p.fail {
		return errors.New("fake Windows failure")
	}
	return nil
}

const testOrigin = "https://192.168.1.5:8443"

func newPowerTest(t *testing.T, delay time.Duration) (*Server, *powerPC, string) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &powerPC{}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	s.powerDelay = delay
	r := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	if r.Code != 200 {
		t.Fatal("login")
	}
	cs := r.Result().Cookies()
	return s, p, cs[0].Name + "=" + cs[0].Value
}
func queuePower(t *testing.T, s *Server, cookie, kind string) {
	data, _ := json.Marshal(Action{Kind: kind})
	r := call(s, "POST", "/api/confirm", string(data), cookie, testOrigin)
	var token struct{ Token string }
	json.Unmarshal(r.Body.Bytes(), &token)
	if r.Code != 200 || token.Token == "" {
		t.Fatal("no token")
	}
	b, _ := json.Marshal(Action{Kind: kind, Confirm: token.Token})
	r = call(s, "POST", "/api/action", string(b), cookie, testOrigin)
	if r.Code != 200 {
		t.Fatal("cannot queue", r.Code)
	}
}
func state(t *testing.T, s *Server, cookie string) string {
	r := call(s, "GET", "/api/power", "", cookie, "")
	if r.Code != 200 {
		t.Fatal("status", r.Code)
	}
	var m struct{ State string }
	json.Unmarshal(r.Body.Bytes(), &m)
	return m.State
}
func waitState(t *testing.T, s *Server, cookie, want string) {
	until := time.Now().Add(time.Second)
	for time.Now().Before(until) {
		if state(t, s, cookie) == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected state %s", want)
}
func TestPowerCancel(t *testing.T) {
	s, p, cookie := newPowerTest(t, 100*time.Millisecond)
	queuePower(t, s, cookie, "shutdown")
	if state(t, s, cookie) != "pending" || p.actions.Load() != 0 {
		t.Fatal("action before deadline")
	}
	if call(s, "POST", "/api/cancel_power", "{}", cookie, "https://evil.com").Code != 403 {
		t.Fatal("unauth origin")
	}
	if call(s, "POST", "/api/cancel_power", "{}", "", testOrigin).Code != 401 {
		t.Fatal("unauth cancel")
	}
	if call(s, "POST", "/api/cancel_power", "{}", cookie, testOrigin).Code != 200 {
		t.Fatal("cancel failed")
	}
	time.Sleep(140 * time.Millisecond)
	if p.actions.Load() != 0 || state(t, s, cookie) != "cancelled" {
		t.Fatal("cancel did not prevent shutdown")
	}
}
func TestPowerExecutionAndFailure(t *testing.T) {
	s, p, cookie := newPowerTest(t, 40*time.Millisecond)
	queuePower(t, s, cookie, "restart")
	waitState(t, s, cookie, "sent")
	if p.actions.Load() != 1 {
		t.Fatal("not exactly one execution")
	}
	if call(s, "POST", "/api/cancel_power", "{}", cookie, testOrigin).Code != 409 {
		t.Fatal("cannot cancel past deadline")
	}
	p.fail = true
	queuePower(t, s, cookie, "shutdown")
	waitState(t, s, cookie, "failed")
	if p.actions.Load() != 2 {
		t.Fatal("failure not tracked")
	}
}
func TestPowerLogout(t *testing.T) {
	s, p, cookie := newPowerTest(t, 90*time.Millisecond)
	queuePower(t, s, cookie, "shutdown")
	if call(s, "POST", "/api/logout", "{}", cookie, testOrigin).Code != 200 {
		t.Fatal("logout")
	}
	time.Sleep(130 * time.Millisecond)
	if p.actions.Load() != 0 {
		t.Fatal("logout did not cancel power")
	}
}
func TestPowerDuplicate(t *testing.T) {
	s, p, cookie := newPowerTest(t, 120*time.Millisecond)
	queuePower(t, s, cookie, "shutdown")
	if call(s, "POST", "/api/confirm", `{"kind":"restart"}`, cookie, testOrigin).Code != 409 {
		t.Fatal("overwriting pending operation allowed")
	}
	if call(s, "POST", "/api/cancel_power", "{}", cookie, testOrigin).Code != 200 {
		t.Fatal("cancel")
	}
	time.Sleep(140 * time.Millisecond)
	if p.actions.Load() != 0 {
		t.Fatal("action executed")
	}
}
func TestProductionPowerDelay(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	s := NewServer("192.168.1.5:8443", n, "code", &powerPC{})
	if s.powerDelay != 10*time.Second {
		t.Fatal("normal countdown is not 10 seconds")
	}
}
func TestFreshConfirmationClearsPreviousTerminalStatus(t *testing.T) {
	s, _, cookie := newPowerTest(t, time.Second)
	queuePower(t, s, cookie, "shutdown")
	if call(s, "POST", "/api/cancel_power", "{}", cookie, testOrigin).Code != 200 {
		t.Fatal("cancel")
	}
	if state(t, s, cookie) != "cancelled" {
		t.Fatal("prior status")
	}
	if call(s, "POST", "/api/confirm", `{"kind":"restart"}`, cookie, testOrigin).Code != 200 {
		t.Fatal("new confirmation")
	}
	if got := state(t, s, cookie); got != "idle" {
		t.Fatalf("new operation could be mistaken for old terminal status: %s", got)
	}
}
