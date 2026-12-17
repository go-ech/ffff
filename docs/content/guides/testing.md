---
title: "Check that ECH works"
weight: 30
---

## With a Go client

This client connects with a given `ECHConfigList` and reports whether the server accepted ECH:

```go
package main

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"log"
	"os"
)

// Usage: go run ./client <host:port> <server name> <base64 ECHConfigList>
func main() {
	addr, name := os.Args[1], os.Args[2]

	list, err := base64.StdEncoding.DecodeString(os.Args[3])
	if err != nil {
		log.Fatal(err)
	}

	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName:                     name,
		MinVersion:                     tls.VersionTLS13,
		EncryptedClientHelloConfigList: list,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Println("ECH accepted:", conn.ConnectionState().ECHAccepted)
}
```

```console
go run . www.example.com:443 www.example.com AEX+DQBB...
ECH accepted: true
```

If the server does not have the key, the handshake fails with a `tls.ECHRejectionError`, whose `RetryConfigList` is the current key of the server.

## On the server

`r.TLS.ECHAccepted` tells whether a request used ECH:

```go
http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "ECH accepted: %v\n", r.TLS.ECHAccepted)
})
```

## In a browser

Browsers read the HTTPS record to find the key.
They usually do it only with DNS over HTTPS ("Secure DNS") enabled.
