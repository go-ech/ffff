// Command server is the verification target: an HTTPS server that uses gechko keys
// the way a user's program does, on a loopback port.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-ech/gechko"
)

const (
	innerName  = "inner.example.test"
	publicName = "public.example.test"
)

func main() {
	dir := flag.String("dir", "", "run directory")
	flag.Parse()

	if *dir == "" {
		log.Fatal("-dir is required")
	}

	cert := writeCA(*dir)

	// Three keys: the current one, a retired one still accepted for decryption,
	// and a removed one the server no longer has.
	keys := map[string]*gechko.Key{}

	for name, id := range map[string]uint8{"retired": 1, "current": 2, "removed": 3} {
		key, err := gechko.GenerateKey(id, publicName)
		if err != nil {
			log.Fatal(err)
		}

		list, err := gechko.MarshalConfigList(key.Config)
		if err != nil {
			log.Fatal(err)
		}

		write(*dir, name+".b64", []byte(base64.StdEncoding.EncodeToString(list)))
		keys[name] = key
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{cert},
			EncryptedClientHelloKeys: []tls.EncryptedClientHelloKey{
				keys["current"].TLSKey(true),
				keys["retired"].TLSKey(false),
			},
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"serverName":  r.TLS.ServerName,
				"echAccepted": r.TLS.ECHAccepted,
			})
		}),
	}

	write(*dir, "addr", []byte(ln.Addr().String()))
	fmt.Printf("ready %s\n", ln.Addr())

	log.Fatal(server.ServeTLS(ln, "", ""))
}

// writeCA creates a self-signed certificate for the inner and public names,
// and writes it as ca.pem for the client.
func writeCA(dir string) tls.Certificate {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: publicName},
		DNSNames:              []string{innerName, publicName},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		log.Fatal(err)
	}

	write(dir, "ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}
}

func write(dir, name string, data []byte) {
	err := os.WriteFile(filepath.Join(dir, name), data, 0o600)
	if err != nil {
		log.Fatal(err)
	}
}
