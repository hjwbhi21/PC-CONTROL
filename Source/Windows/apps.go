package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type AppInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
type appDefinition struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Exe   string `json:"exe"`
}
type appCatalogue interface{ Apps() []AppInfo }

var appID = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,31}$")
var drivePath = regexp.MustCompile("^[A-Za-z]:\\\\")

func validAppPath(p string) bool {
	if len(p) < 8 || len(p) > 512 || !drivePath.MatchString(p) || !strings.HasSuffix(strings.ToLower(p), ".exe") {
		return false
	}
	if strings.ContainsAny(p[3:], "/:%*?\"<>|") {
		return false
	}
	parts := strings.Split(p[3:], "\\")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		for _, r := range part {
			if unicode.IsControl(r) {
				return false
			}
		}
	}
	name := strings.ToLower(parts[len(parts)-1])
	switch name {
	case "cmd.exe", "powershell.exe", "powershell_ise.exe", "pwsh.exe", "wscript.exe", "cscript.exe", "mshta.exe", "rundll32.exe", "regsvr32.exe", "schtasks.exe", "reg.exe", "regedit.exe", "net.exe", "netsh.exe", "wsl.exe", "bash.exe", "msiexec.exe", "curl.exe", "certutil.exe", "bitsadmin.exe", "python.exe", "pythonw.exe", "node.exe", "shutdown.exe":
		return false
	}
	return true
}
func parseAppCatalog(r io.Reader) ([]appDefinition, error) {
	b, err := io.ReadAll(io.LimitReader(r, 32769))
	if err != nil || len(b) > 32768 {
		return nil, fmt.Errorf("catalog too large or unreadable")
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	var cfg struct {
		Apps []appDefinition `json:"apps"`
	}
	if d.Decode(&cfg) != nil || d.Decode(new(any)) != io.EOF || len(cfg.Apps) > 20 {
		return nil, fmt.Errorf("invalid catalog")
	}
	seen := map[string]bool{}
	for _, a := range cfg.Apps {
		if !appID.MatchString(a.ID) || seen[a.ID] || strings.TrimSpace(a.Label) != a.Label || !utf8.ValidString(a.Label) || utf8.RuneCountInString(a.Label) < 1 || utf8.RuneCountInString(a.Label) > 48 || !validAppPath(a.Exe) {
			return nil, fmt.Errorf("invalid catalog entry")
		}
		for _, r := range a.Label {
			if unicode.IsControl(r) {
				return nil, fmt.Errorf("invalid label")
			}
		}
		seen[a.ID] = true
	}
	return cfg.Apps, nil
}
func publicApps(pc PC) []AppInfo {
	if a, ok := pc.(appCatalogue); ok {
		if list := a.Apps(); list != nil {
			return list
		}
	}
	return []AppInfo{}
}
func appRegistered(pc PC, id string) bool {
	for _, a := range publicApps(pc) {
		if a.ID == id {
			return true
		}
	}
	return false
}
