package main

import (
	"fmt"
	qrcode "github.com/skip2/go-qrcode"
	"net"
	"regexp"
	"strings"
)

var pinFormat = regexp.MustCompile("^[0-9a-f]{64}$")
var codeFormat = regexp.MustCompile("^[0-9a-f]{16}$")

func pairingPayload(ip, pin, code string) (string, error) {
	if !privateLAN(net.ParseIP(ip)) || net.ParseIP(ip).String() != ip || !pinFormat.MatchString(pin) || !codeFormat.MatchString(code) {
		return "", fmt.Errorf("invalid pairing fields")
	}
	return "PCC1|" + ip + "|" + pin + "|" + code, nil
}
func pairingQR(payload string) ([][]bool, []byte, error) {
	q, err := qrcode.New(payload, qrcode.Medium)
	if err != nil {
		return nil, nil, err
	}
	p, err := q.PNG(420)
	if err != nil {
		return nil, nil, err
	}
	return q.Bitmap(), p, nil
}

// Half-block cells render two vertically adjacent QR modules; each module stays square.
func terminalQR(m [][]bool) string {
	var b strings.Builder
	for y := 0; y < len(m); y += 2 {
		for x := 0; x < len(m[y]); x++ {
			top := m[y][x]
			bottom := false
			if y+1 < len(m) {
				bottom = m[y+1][x]
			}
			switch {
			case top && bottom:
				b.WriteString("\x1b[40m ")
			case !top && !bottom:
				b.WriteString("\x1b[47m ")
			case top && !bottom:
				b.WriteString("\x1b[30;47m▀")
			default:
				b.WriteString("\x1b[37;40m▀")
			}
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}
