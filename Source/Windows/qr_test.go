package main

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPairingQR(t *testing.T) {
	pin := strings.Repeat("a", 64)
	code := "0123456789abcdef"
	payload, err := pairingPayload("192.168.0.199", pin, code)
	if err != nil || payload != "PCC1|192.168.0.199|"+pin+"|"+code {
		t.Fatal("payload", err)
	}
	for _, ip := range []string{"127.0.0.1", "8.8.8.8", "192.168.0.199.evil"} {
		if _, e := pairingPayload(ip, pin, code); e == nil {
			t.Fatal("bad address", ip)
		}
	}
	if _, e := pairingPayload("192.168.0.199", "short", code); e == nil {
		t.Fatal("short pin accepted")
	}
	if _, e := pairingPayload("192.168.0.199", pin, "123456"); e == nil {
		t.Fatal("short code accepted")
	}
	matrix, png, err := pairingQR(payload)
	if err != nil || len(matrix) < 29 || len(png) < 100 {
		t.Fatal("QR generation failed", err)
	}
	// Validate quiet border and that terminal renderer contains reset and square half blocks.
	for i := range matrix {
		if matrix[0][i] || matrix[i][0] || matrix[len(matrix)-1][i] || matrix[i][len(matrix)-1] {
			t.Fatal("missing quiet zone")
		}
	}
	term := terminalQR(matrix)
	if !strings.Contains(term, "▀") || !strings.Contains(term, "\x1b[0m") {
		t.Fatal("terminal rendering")
	}
	if f := os.Getenv("PCC_QR_FIXTURE"); f != "" {
		if err = os.WriteFile(f, png, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
func TestPairingExpiration(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.1.0/24")
	s := NewServer("192.168.1.5:8443", network, "correct-code", &fakePC{})
	s.codeUntil = time.Now().Add(-time.Second)
	w := call(s, "POST", "/api/login", `{"code":"correct-code"}`, "", "https://192.168.1.5:8443")
	if w.Code != 401 || s.session != "" {
		t.Fatal("expired code accepted")
	}
}
func TestTerminalExactModules(t *testing.T) {
	payload, _ := pairingPayload("192.168.0.199", strings.Repeat("a", 64), "0123456789abcdef")
	m, _, _ := pairingQR(payload)
	lines := strings.Split(strings.TrimSpace(terminalQR(m)), "\n")
	if len(lines) != (len(m)+1)/2 {
		t.Fatal("row count")
	}
	for y, line := range lines {
		x := 0
		for len(line) > 0 {
			switch {
			case strings.HasPrefix(line, "\x1b[0m"):
				line = strings.TrimPrefix(line, "\x1b[0m")
				continue
			case strings.HasPrefix(line, "\x1b[40m "):
				if !m[y*2][x] || y*2+1 >= len(m) || !m[y*2+1][x] {
					t.Fatal("black cell mismatch")
				}
				line = strings.TrimPrefix(line, "\x1b[40m ")
			case strings.HasPrefix(line, "\x1b[47m "):
				if m[y*2][x] || (y*2+1 < len(m) && m[y*2+1][x]) {
					t.Fatal("white cell mismatch")
				}
				line = strings.TrimPrefix(line, "\x1b[47m ")
			case strings.HasPrefix(line, "\x1b[30;47m▀"):
				if !m[y*2][x] || (y*2+1 < len(m) && m[y*2+1][x]) {
					t.Fatal("top black mismatch")
				}
				line = strings.TrimPrefix(line, "\x1b[30;47m▀")
			case strings.HasPrefix(line, "\x1b[37;40m▀"):
				if m[y*2][x] || y*2+1 >= len(m) || !m[y*2+1][x] {
					t.Fatal("bottom black mismatch")
				}
				line = strings.TrimPrefix(line, "\x1b[37;40m▀")
			default:
				t.Fatal("unexpected escape sequence")
			}
			x++
		}
		if x != len(m) {
			t.Fatal("column count")
		}
	}
}
