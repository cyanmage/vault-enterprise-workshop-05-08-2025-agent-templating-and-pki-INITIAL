package main

import (
	"net/http"
	"crypto/tls"
	"flag"
	"log"
	"html/template"
)

type Employee struct {
	Number string `default:"00"`
	Department string `default:"00"`
	Password string `default:"00"`
}

func handleEmpView(w http.ResponseWriter, req *http.Request) {
	emp := &Employee{}

	if req.URL.Path != "/" {
		http.NotFound(w, req)
		return
	}
	
	t, _ := template.ParseFiles("main.html")
	t.Execute(w, emp)
}


func main() {
	// Code reference: https://github.com/eliben/code-for-blog/blob/main/2021/tls/https-server.go

	addr := flag.String("addr", ":8443", "HTTPS network address")
	certFile := flag.String("certfile", "cert.pem", "certificate PEM file")
	keyFile := flag.String("keyfile", "key.pem", "key PEM file")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleEmpView)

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