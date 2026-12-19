package main

import (
	"flag"
	"log"
)

func main() {
	// 127.0.0.1 accepts only this machine; "tailscale serve" forwards to it.
	addr := flag.String("addr", "127.0.0.1:8080", "web server address")
	flag.Parse()
	log.Fatal(serve(*addr))
}
