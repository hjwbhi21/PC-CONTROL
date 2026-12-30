package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNativeWithoutOrigin(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	s := NewServer("192.168.1.5:8443", n, "code", &fakePC{})
	req := func(origin, fetchSite, header string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://192.168.1.5:8443/api/login", bytes.NewBufferString(`{"code":"code"}`))
		r.RemoteAddr = "192.168.1.9:1234"
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if fetchSite != "" {
			r.Header.Set("Sec-Fetch-Site", fetchSite)
		}
		if header != "" {
			r.Header.Set("X-PC-Control", header)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	if req("", "", "").Code != 403 {
		t.Fatal("missing custom header admitted")
	}
	if req("https://evil.example", "", "1").Code != 403 {
		t.Fatal("foreign origin admitted")
	}
	if req("", "cross-site", "1").Code != 403 {
		t.Fatal("browser cross site admitted")
	}
	r := httptest.NewRequest(http.MethodOptions, "https://192.168.1.5:8443/api/login", nil)
	r.RemoteAddr = "192.168.1.9:1234"
	r.Header.Set("Origin", "https://evil.example")
	r.Header.Set("Access-Control-Request-Headers", "x-pc-control")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Header().Get("Access-Control-Allow-Origin") != "" || w.Code == 200 {
		t.Fatal("cross-origin preflight admitted")
	}
	if req("", "", "1").Code != 200 {
		t.Fatal("native client without browser Origin rejected")
	}
}
