---
title: "gechko"
---

[Encrypted Client Hello](https://www.rfc-editor.org/info/rfc9849) (ECH) encrypts the name of the site a client connects to.
Go's `crypto/tls` can already decrypt it, but a server still needs keys:
create them, rotate them, keep the old ones for a while, and publish the current ones in DNS.

gechko does this part, for any Go server: `net/http`, a reverse proxy, a Kubernetes controller.
It uses the standard library only.

## What works today

- `ECHConfig` and `ECHConfigList` encoding and parsing ([RFC 9849](https://www.rfc-editor.org/info/rfc9849))
- Key generation with `crypto/hpke` (X25519, HKDF-SHA256, AES-128-GCM)
- Keys ready for `tls.Config.EncryptedClientHelloKeys`

## Planned

- Key rotation with a grace period
- Shared storage for several replicas
- Publication in DNS HTTPS records ([RFC 9848](https://www.rfc-editor.org/info/rfc9848)) through DNS providers
- [RFC 9934](https://www.rfc-editor.org/info/rfc9934) PEM files, the format read by OpenSSL and Traefik

## Start here

- [Getting started](getting-started/): an ECH server in a few lines
- [Publish the DNS record](guides/dns/): how clients find the key
- [Rotate keys](guides/rotation/): change keys without breaking clients
- [Check that ECH works](guides/testing/)
