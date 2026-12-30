package main

import (
	"bytes"
	"crypto/tls"
	"image"
	"image/jpeg"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Explicit isolated loopback harness; uses only fake Windows operations.
type localQA struct{ path string }

func (p *localQA) Apps() []AppInfo { return []AppInfo{{ID: "editor", Label: "Редактор"}} }
func (p *localQA) Metrics() (map[string]any, error) {
	result := map[string]any{"cpu": 14, "ramTotal": 8589934592, "ramFree": 3221225472, "diskTotal": 1000000000, "diskFree": 500000000, "uptime": 60}
	b := [12]byte{1, 8, 77, 0, 255, 255, 255, 255}
	for k, v := range powerMetrics(b) {
		result[k] = v
	}
	extra, _ := commitMetrics(performanceInfo{CommitTotal: 2000, CommitLimit: 8000, CommitPeak: 3000, PageSize: 4096, ProcessCount: 130, ThreadCount: 2100})
	for k, v := range extra {
		result[k] = v
	}
	return result, nil
}
func (p *localQA) Frame(profile ScreenProfile) ([]byte, error) {
	var b bytes.Buffer
	err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 320, 180)), &jpeg.Options{Quality: profile.Quality})
	return b.Bytes(), err
}
func (p *localQA) Action(a Action) error {
	f, e := os.OpenFile(p.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	_, e = f.WriteString(a.Kind + "\n")
	return e
}
func TestLocalIntegrationHarness(t *testing.T) {
	dir := os.Getenv("PCC_LOCAL_QA")
	if dir == "" {
		t.Skip("explicit isolated QA only")
	}
	cert, pin, e := certificate(net.ParseIP("127.0.0.1"))
	if e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("tcp4", "127.0.0.1:18443")
	if e != nil {
		t.Fatal(e)
	}
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	pc := &localQA{filepath.Join(dir, "actions.txt")}
	s := NewServer("127.0.0.1:18443", n, "0123456789abcdef", pc)
	s.powerDelay = 800 * time.Millisecond
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "192.168.1.9:1234"
		// Test-only fault injection: accept restart then deliberately drop response.
		if r.Method == "POST" && r.URL.Path == "/api/action" {
			data, err := io.ReadAll(io.LimitReader(r.Body, 2049))
			r.Body.Close()
			if err != nil {
				http.Error(w, "fixture read failed", 400)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(data))
			if bytes.Contains(data, []byte(`"kind":"restart"`)) {
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, r)
				if rec.Code == 200 {
					conn, _, err := w.(http.Hijacker).Hijack()
					if err == nil {
						conn.Close()
						return
					}
				}
				w.WriteHeader(rec.Code)
				w.Write(rec.Body.Bytes())
				return
			}
		}
		s.ServeHTTP(w, r)
	}), TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}}
	if e = os.WriteFile(filepath.Join(dir, "ready.txt"), []byte(pin), 0600); e != nil {
		t.Fatal(e)
	}
	e = srv.Serve(tls.NewListener(l, srv.TLSConfig))
	if e != nil && e != http.ErrServerClosed {
		t.Fatal(e)
	}
}
