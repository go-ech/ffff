package gechko

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
)

// rfc9934Example is Figure 1 of RFC 9934.
const rfc9934Example = `-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VuBCIEICjd4yGRdsoP9gU7YT7My8DHx1Tjme8GYDXrOMCi8v1V
-----END PRIVATE KEY-----
-----BEGIN ECHCONFIG-----
AD7+DQA65wAgACA8wVN2BtscOl3vQheUzHeIkVmKIiydUhDCliA4iyQRCwAEAAEA
AQALZXhhbXBsZS5jb20AAA==
-----END ECHCONFIG-----
`

func TestParsePEM_rfcExample(t *testing.T) {
	keys, list, err := ParsePEM([]byte(rfc9934Example))
	if err != nil {
		t.Fatal(err)
	}

	if len(keys) != 1 {
		t.Fatalf("got %d keys, want 1", len(keys))
	}

	cfg, err := ParseConfig(keys[0].Config)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.ID != 0xe7 || cfg.PublicName != "example.com" || cfg.KEM != KEMX25519HKDFSHA256 {
		t.Errorf("unexpected config: %+v", cfg)
	}

	// The published value of Figure 2.
	want := "AD7+DQA65wAgACA8wVN2BtscOl3vQheUzHeIkVmKIiydUhDCliA4iyQRCwAEAAEAAQALZXhhbXBsZS5jb20AAA=="
	if got := base64.StdEncoding.EncodeToString(list); got != want {
		t.Errorf("config list: got %s, want %s", got, want)
	}
}

func TestPEM_roundTripHandshake(t *testing.T) {
	key, err := GenerateKey(9, "public.example.com")
	if err != nil {
		t.Fatal(err)
	}

	data, err := key.MarshalPEM()
	if err != nil {
		t.Fatal(err)
	}

	keys, list, err := ParsePEM(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(keys) != 1 || !bytes.Equal(keys[0].Config, key.Config) {
		t.Fatal("the parsed key differs from the written one")
	}

	// The key read from the file decrypts ECH.
	state, err := handshake(t, list, []tls.EncryptedClientHelloKey{keys[0].TLSKey(true)})
	if err != nil {
		t.Fatal(err)
	}

	if !state.ECHAccepted {
		t.Error("ECH was not accepted with the key read from PEM")
	}
}

func TestParsePEM_publicOnly(t *testing.T) {
	keys, list, err := ParsePEM([]byte(rfc9934Example[strings.Index(rfc9934Example, "-----BEGIN ECHCONFIG"):]))
	if err != nil {
		t.Fatal(err)
	}

	if len(keys) != 0 || len(list) == 0 {
		t.Errorf("got %d keys and a %d-byte list, want 0 keys and the list", len(keys), len(list))
	}
}

func TestParsePEM_trailingContentIgnored(t *testing.T) {
	_, _, err := ParsePEM([]byte(rfc9934Example + "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestParsePEM_invalid(t *testing.T) {
	other, err := GenerateKey(1, "public.example.com")
	if err != nil {
		t.Fatal(err)
	}

	otherPEM, err := other.MarshalPEM()
	if err != nil {
		t.Fatal(err)
	}

	privateBlock := rfc9934Example[:strings.Index(rfc9934Example, "-----BEGIN ECHCONFIG")]
	otherConfig := string(otherPEM[bytes.Index(otherPEM, []byte("-----BEGIN ECHCONFIG")):])

	testCases := map[string]string{
		"empty":                   "",
		"private key only":        privateBlock,
		"config before key":       rfc9934Example[strings.Index(rfc9934Example, "-----BEGIN ECHCONFIG"):] + privateBlock,
		"key of another config":   privateBlock + otherConfig,
		"unknown block":           "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n",
		"not an X25519 key":       ecdsaPEM(t) + otherConfig,
		"malformed ECHConfigList": privateBlock + "-----BEGIN ECHCONFIG-----\nAAE=\n-----END ECHCONFIG-----\n",
	}

	for desc, data := range testCases {
		t.Run(desc, func(t *testing.T) {
			_, _, err := ParsePEM([]byte(data))
			if err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func ecdsaPEM(t *testing.T) string {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}
