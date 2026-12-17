# Key generation and ECH handshake

A user creates a key with `gechko.GenerateKey(id, publicName)`, gives `key.TLSKey(true)` to `tls.Config.EncryptedClientHelloKeys`, and publishes `MarshalConfigList(key.Config)`. A client with that value connects with ECH.

## Sub-features

- `keygen-accept`: a client with the current published value gets ECH accepted, and the server sees the inner name.
- `keygen-inner-name`: the encrypted inner name reaches the server unchanged.

## How to get to it (user POV)

- Write a server as in the Getting started guide and connect with an ECH client using the published value.

## Driving it with drive.sh

Preconditions: baseline.

- **Accept.** Run `bin/drive.sh "$RUN_DIR" "$EVIDENCE_DIR" key-generation-connect connect -config current`.
  Expect `result: connected`, `clientECHAccepted: true`, `server.echAccepted: true`, `server.serverName: inner.example.test`, exit `0`.
- **Inner name.** Run `bin/drive.sh "$RUN_DIR" "$EVIDENCE_DIR" key-generation-other-name connect -config current -name public.example.test`.
  Expect `result: connected` and `server.serverName: public.example.test`: the server reports the name the client asked for, so the first step's `inner.example.test` is meaningful.

## Gotchas

- `clientECHAccepted: true` alone does not prove decryption on the server: always read `server.echAccepted`.
- The certificate covers both names; a server without a certificate for the public name breaks the retry path (see retry.md), not this one.
