# Retry after key removal

After the grace period, the old key is removed. A client still holding its value cannot use ECH: the server completes the handshake with the public name and sends its current key as retry config, and the client can retry.

## Sub-features

- `retry-config`: the rejection carries the server's current `ECHConfigList`, and only that one.

## How to get to it (user POV)

- Remove a retired key from the server and connect with an old DNS value.

## Driving it with drive.sh

Preconditions: baseline (`removed` was generated but is not loaded).

- **Removed value.** Run `bin/drive.sh "$RUN_DIR" "$EVIDENCE_DIR" retry-removed connect -config removed`.
  Expect `result: ech-rejected`, `retryEqualsCurrent: true`, exit `0`.
- **Second view.** Compare `retryConfigList` in the evidence with `$RUN_DIR/current.b64`: they are the same string.

## Gotchas

- Go's client returns `tls.ECHRejectionError` instead of retrying by itself; the harness reports it instead of reconnecting.
- The retry only works because `ca.pem` covers `public.example.test`.
