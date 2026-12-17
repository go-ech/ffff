package gechko

import (
	"bytes"
	"crypto/ecdh"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

// PEM block types of RFC 9934.
const (
	pemPrivateKey = "PRIVATE KEY"
	pemECHConfig  = "ECHCONFIG"
)

// MarshalPEM encodes the key as an ECH PEM file (RFC 9934):
// the private key as PKCS #8, then the ECHConfigList with the key's config.
//
// This is the format read by OpenSSL ("openssl ech") and by Traefik.
// The file holds the private key: write it with restricted permissions.
func (k *Key) MarshalPEM() ([]byte, error) {
	cfg, err := ParseConfig(k.Config)
	if err != nil {
		return nil, err
	}

	if cfg.KEM != KEMX25519HKDFSHA256 {
		return nil, fmt.Errorf("gechko: PEM encoding supports X25519 keys only, not KEM %#04x", cfg.KEM)
	}

	priv, err := ecdh.X25519().NewPrivateKey(k.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("gechko: invalid private key: %w", err)
	}

	if !bytes.Equal(priv.PublicKey().Bytes(), cfg.PublicKey) {
		return nil, errors.New("gechko: the private key does not match the config")
	}

	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, fmt.Errorf("gechko: encode private key: %w", err)
	}

	list, err := MarshalConfigList(k.Config)
	if err != nil {
		return nil, err
	}

	out := pem.EncodeToMemory(&pem.Block{Type: pemPrivateKey, Bytes: der})
	out = append(out, pem.EncodeToMemory(&pem.Block{Type: pemECHConfig, Bytes: list})...)

	return out, nil
}

// ParsePEM decodes an ECH PEM file (RFC 9934).
//
// It returns the ECHConfigList of the file, and one Key for each config of the list that matches the private key.
// keys is empty when the file has no private key.
// Anything after the ECHCONFIG block is ignored, as the RFC recommends.
func ParsePEM(data []byte) (keys []*Key, configList []byte, err error) {
	block, rest := pem.Decode(data)
	if block == nil {
		return nil, nil, errors.New("gechko: no PEM block")
	}

	var priv *ecdh.PrivateKey

	if block.Type == pemPrivateKey {
		priv, err = parsePrivateKey(block.Bytes)
		if err != nil {
			return nil, nil, err
		}

		block, _ = pem.Decode(rest)
		if block == nil {
			return nil, nil, errors.New("gechko: missing ECHCONFIG block after the private key")
		}
	}

	if block.Type != pemECHConfig {
		return nil, nil, fmt.Errorf("gechko: unexpected PEM block %q", block.Type)
	}

	// The RFC ignores the content after the ECHCONFIG block, but a private key there is a file written in the wrong order:
	// reading it as a file without private key would silently disable ECH.
	if priv == nil && bytes.Contains(rest, []byte("-----BEGIN "+pemPrivateKey+"-----")) {
		return nil, nil, errors.New("gechko: the private key must come before the ECHCONFIG block")
	}

	configs, err := ParseConfigList(block.Bytes)
	if err != nil {
		return nil, nil, err
	}

	if priv == nil {
		return nil, block.Bytes, nil
	}

	public := priv.PublicKey().Bytes()

	for _, raw := range configs {
		cfg, err := ParseConfig(raw)
		if err != nil {
			// A config of another version: clients skip it, and so do we.
			continue
		}

		if cfg.KEM == KEMX25519HKDFSHA256 && bytes.Equal(cfg.PublicKey, public) {
			keys = append(keys, &Key{Config: raw, PrivateKey: priv.Bytes()})
		}
	}

	if len(keys) == 0 {
		return nil, nil, errors.New("gechko: no config of the ECHConfigList matches the private key")
	}

	return keys, block.Bytes, nil
}

func parsePrivateKey(der []byte) (*ecdh.PrivateKey, error) {
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("gechko: decode private key: %w", err)
	}

	priv, ok := key.(*ecdh.PrivateKey)
	if !ok || priv.Curve() != ecdh.X25519() {
		return nil, fmt.Errorf("gechko: unsupported private key %T: X25519 only", key)
	}

	return priv, nil
}
