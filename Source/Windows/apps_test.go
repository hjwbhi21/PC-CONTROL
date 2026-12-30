package main

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
)

func TestCatalogParsing(t *testing.T) {
	raw := `{"apps":[{"id":"editor","label":"Редактор","exe":"C:\\Tools\\Editor.exe"}]}`
	defs, err := parseAppCatalog(strings.NewReader(raw))
	if err != nil || len(defs) != 1 || defs[0].ID != "editor" {
		t.Fatal("valid catalog", err)
	}
	for _, p := range []string{`C:\Windows\System32\cmd.exe`, `C:\Tools\..\Editor.exe`, `\\host\share\app.exe`, `C:\Tools\Editor.exe:stream`, `C:\Tools\app.bat`, `C:\Tools\powershell.exe`, `C:\Tools\app.exe `, `%TEMP%\app.exe`, `app.exe`} {
		if validAppPath(p) {
			t.Fatal("bad path accepted", p)
		}
	}
	for _, r := range []string{`{"apps":[{"id":"x","label":"X","exe":"C:\\Tools\\x.exe","args":["-a"]}]}`, `{"apps":[{"id":"x","label":"X","exe":"C:\\Tools\\x.exe"},{"id":"x","label":"Duplicate","exe":"C:\\Tools\\y.exe"}]}`, `{"apps":[{"id":"../x","label":"X","exe":"C:\\Tools\\x.exe"}]}`, `{"apps":[{"id":"x","label":"X\nY","exe":"C:\\Tools\\x.exe"}]}`, `{"apps":[]} {}`} {
		if _, e := parseAppCatalog(strings.NewReader(r)); e == nil {
			t.Fatal("bad config accepted")
		}
	}
	if _, e := parseAppCatalog(strings.NewReader(strings.Repeat("x", 33000))); e == nil {
		t.Fatal("unbounded config accepted")
	}
}

type appFake struct{ fakePC }

func (a *appFake) Apps() []AppInfo { return []AppInfo{{ID: "editor", Label: "Редактор"}} }
func TestAppAPI(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &appFake{}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	if call(s, "GET", "/api/apps", "", "", "").Code != 401 {
		t.Fatal("catalog not authenticated")
	}
	r := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	cs := r.Result().Cookies()
	cookie := cs[0].Name + "=" + cs[0].Value
	r = call(s, "GET", "/api/apps", "", cookie, "")
	var c struct{ Apps []AppInfo }
	json.Unmarshal(r.Body.Bytes(), &c)
	if r.Code != 200 || len(c.Apps) != 1 || c.Apps[0].ID != "editor" || strings.Contains(r.Body.String(), "exe") {
		t.Fatal("invalid catalog")
	}
	if call(s, "POST", "/api/action", `{"kind":"launch_app","key":"unknown"}`, cookie, testOrigin).Code != 403 || p.actions != 0 {
		t.Fatal("unknown id executed")
	}
	if call(s, "POST", "/api/action", `{"kind":"launch_app","key":"editor","text":"arbitrary"}`, cookie, testOrigin).Code != 400 || p.actions != 0 {
		t.Fatal("extra command accepted")
	}
	if call(s, "POST", "/api/action", `{"kind":"launch_app","key":"editor"}`, cookie, testOrigin).Code != 200 || p.actions != 1 {
		t.Fatal("approved app not routed")
	}
}
