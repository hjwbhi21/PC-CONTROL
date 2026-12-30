package main

import (
	"encoding/json"
	"net"
	"testing"
)

func TestLinkInfoAndHealth(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	s := NewServer("192.168.1.5:8443", n, "code", &fakePC{})
	r := call(s, "GET", "/api/info", "", "", "")
	var info struct {
		Protocol int
		Version  string
	}
	json.Unmarshal(r.Body.Bytes(), &info)
	if r.Code != 200 || info.Protocol != 1 || info.Version != "2.2" {
		t.Fatal("info", r.Code)
	}
	if call(s, "GET", "/api/health", "", "", "").Code != 401 {
		t.Fatal("unauth health")
	}
	r = call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	cs := r.Result().Cookies()
	cookie := cs[0].Name + "=" + cs[0].Value
	r = call(s, "GET", "/api/health", "", cookie, "")
	if r.Code != 200 {
		t.Fatal("health unavailable")
	}
	if call(s, "POST", "/api/logout", "{}", cookie, testOrigin).Code != 200 {
		t.Fatal("logout")
	}
	if call(s, "GET", "/api/health", "", cookie, "").Code != 401 {
		t.Fatal("stale session accepted")
	}
}
