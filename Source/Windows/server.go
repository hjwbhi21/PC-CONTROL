package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed index.html style.css app.js
var assets embed.FS

type Action struct {
	Kind    string  `json:"kind"`
	X       float64 `json:"x,omitempty"`
	Y       float64 `json:"y,omitempty"`
	StartX  float64 `json:"startX,omitempty"`
	StartY  float64 `json:"startY,omitempty"`
	Key     string  `json:"key,omitempty"`
	Text    string  `json:"text,omitempty"`
	Confirm string  `json:"confirm,omitempty"`
}
type PC interface {
	Metrics() (map[string]any, error)
	Frame(ScreenProfile) ([]byte, error)
	Action(Action) error
}
type Server struct {
	mu                                                        sync.Mutex
	op                                                        sync.Mutex
	host                                                      string
	network                                                   *net.IPNet
	code, session, confirm, confirmKind                       string
	lastSeen, confirmUntil, loginWindow, frameNext, codeUntil time.Time
	attempts                                                  int
	pc                                                        PC
	powerState, powerKind                                     string
	powerDelay                                                time.Duration
	powerDeadline                                             time.Time
	powerTimer                                                *time.Timer
	powerID                                                   uint64
	frameInProgress                                           bool
}

func randomToken(bytes int) string {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func NewServer(host string, network *net.IPNet, code string, pc PC) *Server {
	return &Server{host: host, network: network, code: code, pc: pc, codeUntil: time.Now().Add(10 * time.Minute), powerDelay: 10 * time.Second}
}
func replyJSON(w http.ResponseWriter, x any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(x)
}
func fail(w http.ResponseWriter, status int, msg string) { http.Error(w, msg, status) }
func decode(w http.ResponseWriter, r *http.Request, p any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, 415, "Требуется JSON")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(p) != nil || d.Decode(new(any)) != io.EOF {
		fail(w, 400, "Некорректный запрос")
		return false
	}
	return true
}
func same(a, b string) bool {
	return a != "" && b != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
func setCookie(w http.ResponseWriter, value string) {
	c := &http.Cookie{Name: "pc_session", Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !privateLAN(net.ParseIP(ip)) || !s.network.Contains(net.ParseIP(ip)) || r.Host != s.host {
		fail(w, 403, "Только выбранная локальная сеть")
		return
	}
	if r.Method == "POST" {
		origin := r.Header.Get("Origin")
		fetchSite := r.Header.Get("Sec-Fetch-Site")
		// Native HTTPS clients may not send a browser Origin. The non-simple
		// custom header and JSON are mandatory, no CORS/preflight is granted,
		// and any supplied browser origin must match the TLS endpoint.
		if r.Header.Get("X-PC-Control") != "1" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || (origin != "" && origin != "https://"+s.host) || (fetchSite != "" && fetchSite != "same-origin" && fetchSite != "none") {
			fail(w, 403, "Источник запроса запрещён")
			return
		}
		// Read bounded network bodies before acquiring the session mutex.
		// A slow peer cannot delay health, logout or power cancellation.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2048))
		r.Body.Close()
		if err != nil || r.Context().Err() != nil {
			fail(w, 400, "Некорректный или слишком большой запрос")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	if r.Method == "GET" && (r.URL.Path == "/" || r.URL.Path == "/style.css" || r.URL.Path == "/app.js") {
		name := strings.TrimPrefix(r.URL.Path, "/")
		kind := "text/html; charset=utf-8"
		if name == "" {
			name = "index.html"
		} else if name == "style.css" {
			kind = "text/css; charset=utf-8"
		} else {
			kind = "text/javascript; charset=utf-8"
		}
		b, _ := assets.ReadFile(name)
		w.Header().Set("Content-Type", kind)
		w.Write(b)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/api/info" {
		replyJSON(w, map[string]any{"protocol": 1, "version": "2.2", "features": []string{"qr", "power_cancel", "profiles", "health", "apps"}})
		return
	}
	now := time.Now()
	s.mu.Lock()
	if r.Method == "POST" && r.URL.Path == "/api/login" {
		var body struct {
			Code string `json:"code"`
		}
		if !decode(w, r, &body) {
			s.mu.Unlock()
			return
		}
		if now.Sub(s.loginWindow) > time.Minute {
			s.attempts = 0
			s.loginWindow = now
		}
		if s.attempts >= 5 {
			s.mu.Unlock()
			fail(w, 429, "Подожди минуту")
			return
		}
		s.attempts++
		if now.After(s.codeUntil) || !same(s.code, body.Code) {
			s.mu.Unlock()
			fail(w, 401, "Неверный, использованный или просроченный код")
			return
		}
		s.session = randomToken(32)
		s.code = ""
		s.lastSeen = now
		c := s.session
		s.mu.Unlock()
		setCookie(w, c)
		replyJSON(w, map[string]bool{"ok": true})
		return
	}
	c, e := r.Cookie("pc_session")
	if e != nil || !same(s.session, c.Value) || now.Sub(s.lastSeen) > 20*time.Minute {
		s.mu.Unlock()
		fail(w, 401, "Нет действующего сеанса")
		return
	}
	s.lastSeen = now
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/apps":
		apps := publicApps(s.pc)
		s.mu.Unlock()
		replyJSON(w, map[string]any{"apps": apps})
		return
	case r.Method == "GET" && r.URL.Path == "/api/health":
		s.mu.Unlock()
		replyJSON(w, map[string]any{"ok": true, "version": "2.2"})
		return
	case r.Method == "POST" && r.URL.Path == "/api/logout":
		s.cancelPowerLocked()
		s.session = ""
		s.confirm = ""
		s.mu.Unlock()
		setCookie(w, "")
		replyJSON(w, map[string]bool{"ok": true})
		return
	case r.Method == "GET" && r.URL.Path == "/api/power":
		m := s.powerStatusLocked(now)
		s.mu.Unlock()
		replyJSON(w, m)
		return
	case r.Method == "POST" && r.URL.Path == "/api/cancel_power":
		var empty struct{}
		if !decode(w, r, &empty) {
			s.mu.Unlock()
			return
		}
		if !s.cancelPowerLocked() {
			s.mu.Unlock()
			fail(w, 409, "Нет ожидающей команды")
			return
		}
		m := s.powerStatusLocked(now)
		s.mu.Unlock()
		replyJSON(w, m)
		return
	case r.Method == "POST" && r.URL.Path == "/api/confirm":
		if s.powerState == "pending" || s.powerState == "executing" {
			s.mu.Unlock()
			fail(w, 409, "Команда питания уже ожидает")
			return
		}
		var a Action
		if !decode(w, r, &a) {
			s.mu.Unlock()
			return
		}
		if a.Kind != "shutdown" && a.Kind != "restart" {
			s.mu.Unlock()
			fail(w, 400, "Неизвестное действие")
			return
		}
		// A new confirmation has no accepted power action yet.
		s.powerState = ""
		s.powerKind = ""
		s.confirm = randomToken(16)
		s.confirmKind = a.Kind
		s.confirmUntil = now.Add(20 * time.Second)
		token := s.confirm
		s.mu.Unlock()
		replyJSON(w, map[string]string{"token": token})
		return
	case r.Method == "POST" && r.URL.Path == "/api/action":
		var a Action
		if !decode(w, r, &a) {
			s.mu.Unlock()
			return
		}
		if !validAction(a) {
			s.mu.Unlock()
			fail(w, 400, "Недопустимое действие")
			return
		}
		if a.Kind == "launch_app" && !appRegistered(s.pc, a.Key) {
			s.mu.Unlock()
			fail(w, 403, "Программа не разрешена на ПК")
			return
		}
		if a.Kind == "shutdown" || a.Kind == "restart" {
			if !same(s.confirm, a.Confirm) || s.confirmKind != a.Kind || now.After(s.confirmUntil) {
				s.mu.Unlock()
				fail(w, 409, "Подтверди действие")
				return
			}
			s.confirm = ""
			if s.powerState == "pending" || s.powerState == "executing" {
				s.mu.Unlock()
				fail(w, 409, "Команда питания уже ожидает")
				return
			}
			s.queuePowerLocked(a.Kind, now)
			m := s.powerStatusLocked(now)
			s.mu.Unlock()
			replyJSON(w, m)
			return
		}
		if r.Context().Err() != nil || !s.op.TryLock() {
			s.mu.Unlock()
			fail(w, 503, "ПК занят; команда не отправлена. Повтори вручную.")
			return
		}
		s.mu.Unlock()
		err := s.pc.Action(a)
		s.op.Unlock()
		if err != nil {
			fail(w, 500, "Windows не выполнила команду: "+err.Error())
			return
		}
		replyJSON(w, map[string]bool{"ok": true})
		return
	case r.Method == "GET" && r.URL.Path == "/api/frame":
		profile, ok := screenProfile(r.URL.Query().Get("profile"))
		if !ok {
			s.mu.Unlock()
			fail(w, 400, "Неизвестный профиль экрана")
			return
		}
		if s.frameInProgress || now.Before(s.frameNext) {
			s.mu.Unlock()
			fail(w, 429, "Слишком частые кадры")
			return
		}
		if r.Context().Err() != nil || !s.op.TryLock() {
			s.mu.Unlock()
			fail(w, 503, "ПК занят; кадр пропущен")
			return
		}
		s.frameNext = now.Add(profile.MinInterval)
		s.frameInProgress = true
		s.mu.Unlock()
		b, err := s.pc.Frame(profile)
		s.op.Unlock()
		s.mu.Lock()
		s.frameInProgress = false
		s.mu.Unlock()
		if err != nil {
			fail(w, 503, "Экран недоступен")
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-PC-Profile", profile.Name)
		w.Write(b)
		return
	case r.Method == "GET" && r.URL.Path == "/api/metrics":
		if r.Context().Err() != nil || !s.op.TryLock() {
			s.mu.Unlock()
			fail(w, 503, "ПК занят; показатели временно недоступны")
			return
		}
		s.mu.Unlock()
		m, err := s.pc.Metrics()
		s.op.Unlock()
		if err != nil {
			fail(w, 503, "Показатели недоступны")
			return
		}
		replyJSON(w, m)
		return
	default:
		s.mu.Unlock()
		fail(w, 404, "Не найдено")
	}
}
func validAction(a Action) bool {
	switch a.Kind {
	case "click", "right_click", "move", "double_click":
		return coordOK(a.X, a.Y)
	case "drag":
		return coordOK(a.X, a.Y) && coordOK(a.StartX, a.StartY)
	case "launch_app":
		return appID.MatchString(a.Key) && a.Text == "" && a.Confirm == ""
	case "key", "shortcut":
		_, ok := keyPlan(a.Kind, a.Key)
		return ok
	case "text":
		return utf8.ValidString(a.Text) && utf8.RuneCountInString(a.Text) > 0 && utf8.RuneCountInString(a.Text) <= 128 && !strings.ContainsAny(a.Text, "\x00\r\n")
	case "volume_down", "volume_up", "mute", "play_pause", "scroll_up", "scroll_down", "notepad", "calculator", "explorer", "lock", "shutdown", "restart":
		return true
	}
	return false
}

func coordOK(x, y float64) bool {
	return !math.IsNaN(x) && !math.IsNaN(y) && x >= 0 && x <= 1 && y >= 0 && y <= 1
}
