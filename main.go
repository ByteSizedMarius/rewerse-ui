package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	rewerse "github.com/ByteSizedMarius/rewerse-engineering/pkg"
)

func main() {
	cert := flag.String("cert", "certificate.pem", "path to client certificate")
	key := flag.String("key", "private.key", "path to client key")
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	if err := rewerse.SetCertificate(*cert, *key); err != nil {
		log.Fatal(err)
	}

	mux := setupRoutes()
	fmt.Printf("listening on http://localhost%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
