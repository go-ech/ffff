---
title: "Rotate keys"
weight: 20
---

An ECH key protects the privacy of past and future connections: change it regularly.
The difficulty is the DNS cache: after a change, some clients still use the old value for up to the TTL of the record.

## The steps

Go's `crypto/tls` handles this with two kinds of keys:

- **current** keys (`SendAsRetry: true`): used to decrypt, and sent to clients that need to retry.
- **retired** keys (`SendAsRetry: false`): only used to decrypt.

To rotate:

1. Create a new key with a new `config_id`.
2. Use both keys on every server: the new one as current, the old one as retired.

   ```go
   keys := []tls.EncryptedClientHelloKey{
   	newKey.TLSKey(true),  // current
   	oldKey.TLSKey(false), // retired: only decrypts
   }
   ```

3. Publish the new value in DNS.
4. Wait at least the TTL of the record, plus a margin.
5. Remove the old key.

A client that still has the old value after step 5 is not broken:
the server answers with the public name and sends the current key, and the client retries.

## How often

RFC 9849 gives no period, and warns that very frequent changes make clients easier to tell apart (section 10.3).
Caddy rotates every 30 days. Start there.

## Automation

gechko will run these steps on a schedule, with storage shared by several servers.
