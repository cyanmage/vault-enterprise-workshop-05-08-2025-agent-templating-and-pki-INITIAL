package main

import (
	"net/http"
	"crypto/tls"
	"flag"
	"log"
	"bufio"
	"os"
	"fmt"
	"strings"
)

func handleSummaryView(w http.ResponseWriter, req *http.Request) {

	if req.URL.Path != "/" {
		http.NotFound(w, req)
		return
	}

	f, e := os.Open("./creds.txt")
	if e != nil {
		fmt.Fprint(w, "File not available")
		return
	}
	defer f.Close()

	var u string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		nwLine := strings.TrimSpace(line)
		if strings.HasPrefix(nwLine, "Username:"){
			u = strings.TrimSpace(strings.TrimPrefix(nwLine, "Username:"))
			break
		}
	}

	if len(u) > 0 {
		http.ServeFile(w, req, "main.html")
	} else {
		fmt.Fprint(w, "There was an error loading the user information")
	}
}


func main() {
	// Code reference: https://github.com/eliben/code-for-blog/blob/main/2021/tls/https-server.go

	addr := flag.String("addr", ":8443", "HTTPS network address")
	certFile := flag.String("certfile", "cert.pem", "certificate PEM file")
	keyFile := flag.String("keyfile", "key.pem", "key PEM file")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleSummaryView)

	srv := &http.Server{
		Addr: *addr,
		Handler: mux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			PreferServerCipherSuites: true,
		},
	}

	log.Printf("Starting server on %s", *addr)
	err := srv.ListenAndServeTLS(*certFile, *keyFile)
	log.Fatal(err)
}