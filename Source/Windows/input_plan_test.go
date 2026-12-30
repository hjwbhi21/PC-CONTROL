package main

import (
	"net"
	"testing"
)

func TestShortcutPlans(t *testing.T) {
	for _, name := range []string{"Ctrl+A", "Ctrl+C", "Ctrl+X", "Ctrl+V", "Ctrl+Z", "Ctrl+Y", "Ctrl+F", "Ctrl+S", "Alt+Tab", "Win+D", "Win+E"} {
		plan, ok := keyPlan("shortcut", name)
		if !ok || len(plan) != 4 {
			t.Fatal("missing", name)
		}
		if plan[0].flags&2 != 0 || plan[1].flags&2 != 0 || plan[2].flags&2 == 0 || plan[3].flags&2 == 0 || plan[0].vk != plan[3].vk || plan[1].vk != plan[2].vk {
			t.Fatal("modifier release", name)
		}
		if !validAction(Action{Kind: "shortcut", Key: name}) {
			t.Fatal("API rejects valid shortcut", name)
		}
	}
	for _, name := range []string{"Win+R", "Ctrl+Alt+Del", "Alt+F4", "Ctrl+Unknown", "powershell"} {
		if _, ok := keyPlan("shortcut", name); ok || validAction(Action{Kind: "shortcut", Key: name}) {
			t.Fatal("unapproved shortcut", name)
		}
	}
	for _, name := range []string{"Home", "End", "PageUp", "PageDown", "Delete", "F2", "F5", "F11", "Left", "Right", "Up", "Down", "Enter", "Escape", "Backspace", "Tab", "Space"} {
		p, ok := keyPlan("key", name)
		if !ok || len(p) != 2 || p[0].vk != p[1].vk || p[1].flags&2 == 0 {
			t.Fatal("key plan", name)
		}
	}
	if !validAction(Action{Kind: "double_click", X: .2, Y: .8}) || validAction(Action{Kind: "double_click", X: 2, Y: .8}) {
		t.Fatal("double click coordinate bounds")
	}
}
func TestShortcutAPI(t *testing.T) {
	_, n, _ := net.ParseCIDR("192.168.1.0/24")
	p := &fakePC{}
	s := NewServer("192.168.1.5:8443", n, "code", p)
	r := call(s, "POST", "/api/login", `{"code":"code"}`, "", testOrigin)
	cs := r.Result().Cookies()
	cookie := cs[0].Name + "=" + cs[0].Value
	if call(s, "POST", "/api/action", `{"kind":"shortcut","key":"Ctrl+C"}`, cookie, testOrigin).Code != 200 || p.actions != 1 {
		t.Fatal("valid shortcut not routed")
	}
	if call(s, "POST", "/api/action", `{"kind":"shortcut","key":"Win+R"}`, cookie, testOrigin).Code != 400 || p.actions != 1 {
		t.Fatal("unapproved shortcut routed")
	}
	if call(s, "POST", "/api/action", `{"kind":"double_click","x":0.2,"y":0.8}`, cookie, testOrigin).Code != 200 || p.actions != 2 {
		t.Fatal("valid double click not routed")
	}
}
func TestPartialKeyRelease(t *testing.T) {
	p, _ := keyPlan("shortcut", "Ctrl+C")
	for accepted, want := range []int{0, 1, 2, 1, 0} {
		r := remainingHeld(p, accepted)
		if len(r) != want {
			t.Fatal("partial release length", accepted, len(r))
		}
		for _, k := range r {
			if k.flags&keyUp == 0 {
				t.Fatal("cleanup not keyup")
			}
		}
	}
	r := remainingHeld(p, 2)
	if r[0].vk != p[1].vk || r[1].vk != p[0].vk {
		t.Fatal("cleanup reverse order")
	}
}
