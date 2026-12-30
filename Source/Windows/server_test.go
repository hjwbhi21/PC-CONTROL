package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakePC struct{ actions int }

func (f *fakePC) Metrics() (map[string]any, error)    { return map[string]any{"ramTotal": 8}, nil }
func (f *fakePC) Frame(ScreenProfile) ([]byte, error) { return []byte{255, 216, 255, 217}, nil }
func (f *fakePC) Action(a Action) error               { f.actions++; return nil }
func call(s *Server, method, path, body, cookie, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "https://192.168.1.5:8443"+path, bytes.NewBufferString(body))
	r.RemoteAddr = "192.168.1.9:1234"
	r.Header.Set("Content-Type", "application/json")
	if origin != "" {
		r.Header.Set("Origin", origin)
		r.Header.Set("X-PC-Control", "1")
	}
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}
func TestSecurity(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	f := &fakePC{}
	s := NewServer("192.168.1.5:8443", network, "correct-code", f)
	origin := "https://192.168.1.5:8443"
	if call(s, "GET", "/api/frame", "", "", "").Code != 401 {
		t.Fatal("unauth frame")
	}
	if call(s, "POST", "/api/login", `{"code":"correct-code"}`, "", "https://evil.com").Code != 403 {
		t.Fatal("CSRF login")
	}
	if call(s, "POST", "/api/login", `{"code":"wrong"}`, "", origin).Code != 401 {
		t.Fatal("wrong code")
	}
	w := call(s, "POST", "/api/login", `{"code":"correct-code"}`, "", origin)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie security")
	}
	cookie := cookies[0].Name + "=" + cookies[0].Value
	if call(s, "POST", "/api/login", `{"code":"correct-code"}`, "", origin).Code != 401 {
		t.Fatal("reused pairing code")
	}
	if call(s, "GET", "/api/metrics", "", cookie, "").Code != 200 {
		t.Fatal("authenticated status")
	}
	if call(s, "POST", "/api/action", `{"kind":"shell","text":"whoami"}`, cookie, origin).Code != 400 || f.actions != 0 {
		t.Fatal("arbitrary command")
	}
	if call(s, "POST", "/api/action", `{"kind":"click","x":2,"y":0}`, cookie, origin).Code != 400 {
		t.Fatal("bad coordinate")
	}
	if call(s, "POST", "/api/action", `{"kind":"click","x":0.5,"y":0.5}`, cookie, "").Code != 403 {
		t.Fatal("missing origin")
	}
	if call(s, "POST", "/api/action", `{"kind":"click","x":0.5,"y":0.5}`, cookie, origin).Code != 200 || f.actions != 1 {
		t.Fatal("click not routed")
	}
	if call(s, "POST", "/api/action", `{"kind":"shutdown"}`, cookie, origin).Code != 409 || f.actions != 1 {
		t.Fatal("power requires confirmation")
	}
	w = call(s, "POST", "/api/confirm", `{"kind":"shutdown"}`, cookie, origin)
	var p struct{ Token string }
	json.Unmarshal(w.Body.Bytes(), &p)
	if w.Code != 200 || p.Token == "" {
		t.Fatal("confirmation issue")
	}
	b, _ := json.Marshal(Action{Kind: "shutdown", Confirm: p.Token})
	if call(s, "POST", "/api/action", string(b), cookie, origin).Code != 200 || f.actions != 1 {
		t.Fatal("confirmed command")
	}
	if call(s, "POST", "/api/action", string(b), cookie, origin).Code != 409 {
		t.Fatal("replayed power token")
	}
	if call(s, "GET", "/api/power", "", cookie, "").Code != 200 {
		t.Fatal("missing countdown status")
	}
	if call(s, "POST", "/api/cancel_power", "{}", cookie, origin).Code != 200 || f.actions != 1 {
		t.Fatal("cancel power")
	}

	r := httptest.NewRequest("GET", origin+"/api/metrics", nil)
	r.RemoteAddr = "8.8.8.8:1234"
	r.Header.Set("Cookie", cookie)
	res := httptest.NewRecorder()
	s.ServeHTTP(res, r)
	if res.Code != 403 {
		t.Fatal("outside LAN accepted")
	}
	s.lastSeen = time.Now().Add(-30 * time.Minute)
	if call(s, "GET", "/api/metrics", "", cookie, "").Code != 401 {
		t.Fatal("expired session accepted")
	}
}
func TestCertificate(t *testing.T) {
	c, f, err := certificate(net.ParseIP("192.168.1.5"))
	if err != nil || len(c.Certificate) != 1 || len(f) != 64 {
		t.Fatal(err)
	}
	x, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(x)
	if _, err = x.Verify(x509.VerifyOptions{Roots: roots, DNSName: "192.168.1.5"}); err != nil {
		t.Fatal(err)
	}
	if _, err = x.Verify(x509.VerifyOptions{Roots: roots, DNSName: "192.168.1.6"}); err == nil {
		t.Fatal("wrong IP accepted")
	}
	h := sha256.Sum256(c.Certificate[0])
	if hex.EncodeToString(h[:]) != f {
		t.Fatal("fingerprint mismatch")
	}
	_, f2, err := certificate(net.ParseIP("192.168.1.5"))
	if err != nil || f == f2 {
		t.Fatal("certificate reused")
	}
}
func TestRateLimit(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	s := NewServer("192.168.1.5:8443", network, "correct-code", &fakePC{})
	origin := "https://192.168.1.5:8443"
	for i := 0; i < 5; i++ {
		if call(s, "POST", "/api/login", `{"code":"wrong"}`, "", origin).Code != 401 {
			t.Fatal("unexpected response")
		}
	}
	if call(s, "POST", "/api/login", `{"code":"correct-code"}`, "", origin).Code != 429 {
		t.Fatal("brute force limit not applied")
	}
}
func TestPointerAndNetwork(t *testing.T) {
	if !validAction(Action{Kind: "drag", X: 0.9, Y: 0.8, StartX: 0.1, StartY: 0.2}) {
		t.Fatal("valid drag rejected")
	}
	if validAction(Action{Kind: "drag", X: 0.9, Y: 0.8, StartX: -0.1, StartY: 0.2}) {
		t.Fatal("invalid drag admitted")
	}
	_, network, _ := net.ParseCIDR("0.0.0.0/0")
	s := NewServer("192.168.1.5:8443", network, "correct-code", &fakePC{})
	r := httptest.NewRequest("GET", "https://192.168.1.5:8443/", nil)
	r.RemoteAddr = "8.8.8.8:1234"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("public peer not rejected")
	}
}
