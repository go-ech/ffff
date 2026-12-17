package gechko

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/cryptobyte"
)

// configVersion is the ECHConfig version of RFC 9849.
const configVersion = 0xfe0d

// HPKE identifiers (RFC 9180) used by the generated keys.
const (
	KEMX25519HKDFSHA256 uint16 = 0x0020

	KDFHKDFSHA256 uint16 = 0x0001

	AEADAES128GCM        uint16 = 0x0001
	AEADAES256GCM        uint16 = 0x0002
	AEADChaCha20Poly1305 uint16 = 0x0003
)

// CipherSuite is an HPKE symmetric cipher suite.
type CipherSuite struct {
	KDF  uint16
	AEAD uint16
}

// Config is an ECHConfig (RFC 9849, section 4).
type Config struct {
	ID            uint8
	KEM           uint16
	PublicKey     []byte
	CipherSuites  []CipherSuite
	MaxNameLength uint8
	PublicName    string
	// Extensions is the raw extensions list, without its length prefix.
	Extensions []byte
}

// Marshal encodes the ECHConfig.
//
//	struct {
//	    uint16 version;  // 0xfe0d
//	    uint16 length;
//	    ECHConfigContents contents;
//	} ECHConfig;
func (c *Config) Marshal() ([]byte, error) {
	err := c.validate()
	if err != nil {
		return nil, err
	}

	var b cryptobyte.Builder

	b.AddUint16(configVersion)
	b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
		// HpkeKeyConfig
		b.AddUint8(c.ID)
		b.AddUint16(c.KEM)
		b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
			b.AddBytes(c.PublicKey)
		})
		b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
			for _, s := range c.CipherSuites {
				b.AddUint16(s.KDF)
				b.AddUint16(s.AEAD)
			}
		})

		b.AddUint8(c.MaxNameLength)
		b.AddUint8LengthPrefixed(func(b *cryptobyte.Builder) {
			b.AddBytes([]byte(c.PublicName))
		})
		b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
			b.AddBytes(c.Extensions)
		})
	})

	return b.Bytes()
}

func (c *Config) validate() error {
	if len(c.PublicKey) == 0 || len(c.PublicKey) > 1<<16-1 {
		return errors.New("gechko: invalid public key length")
	}

	if len(c.CipherSuites) == 0 || len(c.CipherSuites) > (1<<16-4)/4 {
		return errors.New("gechko: invalid number of cipher suites")
	}

	if !validPublicName(c.PublicName) {
		return fmt.Errorf("gechko: invalid public name %q", c.PublicName)
	}

	if len(c.Extensions) > 1<<16-1 {
		return errors.New("gechko: extensions too long")
	}

	return nil
}

// ParseConfig decodes an ECHConfig with the version of RFC 9849.
func ParseConfig(data []byte) (*Config, error) {
	s := cryptobyte.String(data)

	var (
		version  uint16
		contents cryptobyte.String
	)

	if !s.ReadUint16(&version) || !s.ReadUint16LengthPrefixed(&contents) || !s.Empty() {
		return nil, errors.New("gechko: malformed ECHConfig")
	}

	if version != configVersion {
		return nil, fmt.Errorf("gechko: unsupported ECHConfig version %#04x", version)
	}

	var (
		c                                  Config
		publicKey, suites, name, extension cryptobyte.String
	)

	if !contents.ReadUint8(&c.ID) ||
		!contents.ReadUint16(&c.KEM) ||
		!contents.ReadUint16LengthPrefixed(&publicKey) ||
		!contents.ReadUint16LengthPrefixed(&suites) ||
		!contents.ReadUint8(&c.MaxNameLength) ||
		!contents.ReadUint8LengthPrefixed(&name) ||
		!contents.ReadUint16LengthPrefixed(&extension) ||
		!contents.Empty() {
		return nil, errors.New("gechko: malformed ECHConfigContents")
	}

	if len(suites)%4 != 0 {
		return nil, errors.New("gechko: malformed cipher suites")
	}

	for !suites.Empty() {
		var cs CipherSuite

		suites.ReadUint16(&cs.KDF)
		suites.ReadUint16(&cs.AEAD)

		c.CipherSuites = append(c.CipherSuites, cs)
	}

	c.PublicKey = []byte(publicKey)
	c.PublicName = string(name)
	c.Extensions = []byte(extension)

	err := c.validate()
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// MarshalConfigList encodes marshaled ECHConfigs as an ECHConfigList:
// the value published in the "ech" parameter of a DNS HTTPS record (RFC 9848),
// and given to clients in tls.Config.EncryptedClientHelloConfigList.
func MarshalConfigList(configs ...[]byte) ([]byte, error) {
	if len(configs) == 0 {
		return nil, errors.New("gechko: empty ECHConfigList")
	}

	var b cryptobyte.Builder

	b.AddUint16LengthPrefixed(func(b *cryptobyte.Builder) {
		for _, c := range configs {
			b.AddBytes(c)
		}
	})

	return b.Bytes()
}

// ParseConfigList splits an ECHConfigList into marshaled ECHConfigs.
// Configs with an unknown version are kept as is: a client skips them.
func ParseConfigList(data []byte) ([][]byte, error) {
	s := cryptobyte.String(data)

	var list cryptobyte.String
	if !s.ReadUint16LengthPrefixed(&list) || !s.Empty() || list.Empty() {
		return nil, errors.New("gechko: malformed ECHConfigList")
	}

	var configs [][]byte

	for !list.Empty() {
		start := list

		var (
			version uint16
			body    cryptobyte.String
		)

		if !list.ReadUint16(&version) || !list.ReadUint16LengthPrefixed(&body) {
			return nil, errors.New("gechko: malformed ECHConfig in list")
		}

		configs = append(configs, []byte(start[:len(start)-len(list)]))
	}

	return configs, nil
}

// validPublicName checks the public_name rules of RFC 9849, section 4:
// a DNS name of 1 to 255 bytes, whose last label is not numeric (it would read as an IPv4 address).
func validPublicName(name string) bool {
	if name == "" || len(name) > 255 {
		return false
	}

	labels := strings.Split(name, ".")

	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}

		for i := range len(label) {
			if !isLDH(label[i]) {
				return false
			}
		}
	}

	last := labels[len(labels)-1]

	return strings.Trim(last, "0123456789") != ""
}

// isLDH reports whether c is a letter, a digit, or a hyphen: the characters of a DNS label.
func isLDH(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '-':
		return true
	default:
		return false
	}
}
