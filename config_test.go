package gechko

import (
	"bytes"
	"testing"
)

func TestConfig_roundTrip(t *testing.T) {
	cfg := Config{
		ID:            42,
		KEM:           KEMX25519HKDFSHA256,
		PublicKey:     bytes.Repeat([]byte{0xab}, 32),
		CipherSuites:  []CipherSuite{{KDF: KDFHKDFSHA256, AEAD: AEADAES128GCM}, {KDF: KDFHKDFSHA256, AEAD: AEADChaCha20Poly1305}},
		MaxNameLength: 32,
		PublicName:    "public.example.com",
	}

	data, err := cfg.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	got, err := ParseConfig(data)
	if err != nil {
		t.Fatal(err)
	}

	again, err := got.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(again, data) {
		t.Error("Marshal(ParseConfig(c)) differs from c")
	}

	if got.ID != 42 || got.PublicName != "public.example.com" || len(got.CipherSuites) != 2 {
		t.Errorf("unexpected config: %+v", got)
	}
}

func TestConfigList(t *testing.T) {
	a := Config{ID: 1, KEM: KEMX25519HKDFSHA256, PublicKey: []byte{1}, CipherSuites: []CipherSuite{{KDF: KDFHKDFSHA256, AEAD: AEADAES128GCM}}, PublicName: "a.example"}
	b := a
	b.ID = 2

	ca, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	cb, err := b.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	list, err := MarshalConfigList(ca, cb)
	if err != nil {
		t.Fatal(err)
	}

	configs, err := ParseConfigList(list)
	if err != nil {
		t.Fatal(err)
	}

	if len(configs) != 2 || !bytes.Equal(configs[0], ca) || !bytes.Equal(configs[1], cb) {
		t.Errorf("unexpected configs: %x", configs)
	}
}

func TestParseConfig_invalid(t *testing.T) {
	testCases := map[string][]byte{
		"empty":           {},
		"unknown version": {0xfe, 0x0c, 0x00, 0x00},
		"truncated":       {0xfe, 0x0d, 0x00, 0x05, 0x01},
		"trailing data":   append(validConfig(t), 0x00),
	}

	for desc, data := range testCases {
		t.Run(desc, func(t *testing.T) {
			_, err := ParseConfig(data)
			if err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestValidPublicName(t *testing.T) {
	testCases := map[string]bool{
		"public.example.com": true,
		"example":            true,
		"a-b.example":        true,
		"":                   false,
		"example.com.":       false,
		"-a.example":         false,
		"a_b.example":        false,
		"192.0.2.1":          false,
		"example.123":        false,
	}

	for name, valid := range testCases {
		if got := validPublicName(name); got != valid {
			t.Errorf("validPublicName(%q) = %v, want %v", name, got, valid)
		}
	}
}

func validConfig(t *testing.T) []byte {
	t.Helper()

	cfg := Config{ID: 1, KEM: KEMX25519HKDFSHA256, PublicKey: []byte{1}, CipherSuites: []CipherSuite{{KDF: KDFHKDFSHA256, AEAD: AEADAES128GCM}}, PublicName: "a.example"}

	data, err := cfg.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	return data
}
