# Published value encoding

The value a user publishes in the DNS HTTPS record is the base64 `ECHConfigList`. Users and tools parse it back with `ParseConfigList` and `ParseConfig`.

## Sub-features

- `encoding-fields`: the published value decodes to the expected config_id, KEM, public name, and cipher suite.
- `encoding-roundtrip`: `ParseConfig` then `Marshal` gives the same bytes.

## How to get to it (user POV)

- Print `base64(MarshalConfigList(key.Config))` and read it back, or copy it from a DNS record.

## Driving it with drive.sh

Preconditions: baseline.

- **Current.** Run `bin/drive.sh "$RUN_DIR" "$EVIDENCE_DIR" encoding-inspect inspect -config current`.
  Expect one config with `id: 2`, `kem: 32` (DHKEM X25519), `publicName: public.example.test`, `cipherSuites: [{KDF: 1, AEAD: 1}]` (HKDF-SHA256, AES-128-GCM), `publicKeySize: 32`, `roundTrip: true`.
- **Retired.** Run `bin/drive.sh "$RUN_DIR" "$EVIDENCE_DIR" encoding-inspect-retired inspect -config retired`. Expect the same fields with `id: 1`.

## Gotchas

- The server assigns the config_ids (1 retired, 2 current, 3 removed); they are fixed in `harness/server/main.go`.
