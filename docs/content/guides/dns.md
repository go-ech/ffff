---
title: "Publish the DNS record"
weight: 10
---

A client learns the ECH key from the DNS HTTPS record (type 65) of the site it connects to, in the `ech` parameter ([RFC 9848](https://www.rfc-editor.org/info/rfc9848)).

## The value

The value is the `ECHConfigList`, encoded in base64:

```go
list, err := gechko.MarshalConfigList(key.Config)
if err != nil {
	return err
}

value := base64.StdEncoding.EncodeToString(list)
```

## The record

Add the record on each **inner name** (the real site names), not on the public name:

```text
www.example.com.  300  IN  HTTPS  1 . alpn="h2,http/1.1" ech="AEX+DQBB..."
```

- `1 .`: priority 1, and `.` means "the same name": the client connects to `www.example.com` as usual.
- `alpn`: keep the protocols your server supports, if the record already has them.
- `ech`: the base64 value.

If the name already has an HTTPS record, add the `ech` parameter to it instead of creating a second record.

Then check what clients see:

```console
dig +short HTTPS www.example.com
```

## Rules

- **Every server behind the name must have the key.**
  The record applies to all the addresses of the name: a server without the key cannot decrypt the inner name,
  and its clients fall back to the retry with the public name.
- **The TTL is how long old values live.** Keep the old key on the servers for at least the TTL after a change.
  See [Rotate keys](../rotation/).
- **Not every DNS provider supports HTTPS records.** Cloudflare, Amazon Route 53, Google Cloud DNS, PowerDNS, and RFC 2136 servers do.
  Azure DNS and DigitalOcean do not, at the time of writing.

## Automation

gechko will publish the record through DNS providers, and update only the `ech` parameter of its own record.
Until then, publish it with your DNS provider's console, API, or tool.
