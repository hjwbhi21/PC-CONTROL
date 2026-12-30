package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func certificate(ip net.IP) (tls.Certificate, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 124))
	if err != nil {
		return tls.Certificate{}, "", err
	}
	c := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "PC CONTROL local session"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(24 * time.Hour), IPAddresses: []net.IP{ip}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, &c, &c, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	pk, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	pair, err := tls.X509KeyPair(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk}))
	h := sha256.Sum256(der)
	return pair, hex.EncodeToString(h[:]), err
}
func privateLAN(ip net.IP) bool { return ip.To4() != nil && ip.IsPrivate() && !ip.IsLoopback() }
func main() {
	if len(os.Args) > 1 {
		if len(os.Args) == 2 && os.Args[1] == "--configure-apps" {
			if err := localConfigure(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		} else {
			fmt.Println("Usage: PC-CONTROL.exe [--configure-apps]")
			os.Exit(1)
		}
		return
	}

	fmt.Println("PC CONTROL 2.2 | Local Wi-Fi only | CTRL+C to stop")
	pc, err := platformPC()
	if err != nil {
		fmt.Println(err)
		return
	}
	var addresses []*net.IPNet
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		a, _ := i.Addrs()
		for _, x := range a {
			n, ok := x.(*net.IPNet)
			if ok && privateLAN(n.IP) {
				fmt.Printf("%d. %s — %s\n", len(addresses)+1, i.Name, n.IP.String())
				addresses = append(addresses, n)
			}
		}
	}
	if len(addresses) == 0 {
		fmt.Println("No private IPv4 Wi-Fi / Ethernet connection.")
		return
	}
	fmt.Print("Select your home network number, 0 to exit: ")
	var index int
	if _, err = fmt.Fscan(bufio.NewReader(os.Stdin), &index); err != nil || index < 1 || index > len(addresses) {
		return
	}
	subnet := addresses[index-1]
	ip := subnet.IP
	network := &net.IPNet{IP: ip.Mask(subnet.Mask), Mask: subnet.Mask}
	host := net.JoinHostPort(ip.String(), "8443")
	cert, fingerprint, err := certificate(ip)
	if err != nil {
		fmt.Println(err)
		return
	}
	listener, err := net.Listen("tcp4", host)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()
	code := randomToken(8)
	fmt.Println("\nPhone URL: https://" + host)
	fmt.Println("Certificate SHA-256:", strings.ToUpper(fingerprint))
	fmt.Println("One-use pairing code (10 minutes):", code)
	payload, qerr := pairingPayload(ip.String(), fingerprint, code)
	if qerr == nil {
		matrix, _, err := pairingQR(payload)
		if err == nil && enableVT() {
			fmt.Println("Scan this QR with PC CONTROL on your phone. Maximize the console if needed.")
			fmt.Print(terminalQR(matrix))
		}
		fmt.Println("Manual fallback: use the three values above.")
	}
	fmt.Println("Verify certificate fingerprint on phone before entering the code. Do not expose port to internet.")
	srv := &http.Server{Handler: NewServer(host, network, code, pc), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}}
	fmt.Println("Visible session running. Close this window or press CTRL+C to stop.")
	if err = srv.Serve(tls.NewListener(listener, srv.TLSConfig)); err != nil {
		fmt.Println(err)
	}
}
