---
title: "FAQ"
weight: 40
---

## Why does the server need a certificate for the public name?

When a client has an old or wrong key, the server cannot read the inner name.
It completes the handshake for the public name and sends its current key, and the client retries.
Without a certificate for the public name, this retry fails.

## Which algorithms are used?

X25519 for the key, HKDF-SHA256 and AES-128-GCM for the encryption:
the combination every ECH implementation must support (RFC 9849, section 9).

## Why Go 1.26?

gechko uses `crypto/hpke` from the standard library, added in Go 1.26.
The server side of ECH in `crypto/tls` exists since Go 1.24.

## Does it work with Traefik or Caddy?

Caddy has its own ECH implementation.
Traefik support is proposed in [traefik/traefik#13758](https://github.com/traefik/traefik/pull/13758), with keys in RFC 9934 PEM files:
gechko will write this format.

## Why the name?

gechko is a gecko with ECH inside: g**ech**ko.
A gecko changes its color to blend in, as ECH hides the real ClientHello behind the public name.
