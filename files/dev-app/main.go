package main

import (
	"log"
	"net/http"
	"html/template"
)

type Employee struct {
	Number string `default:"00"`
	Department string `default:"00"`
	Password string `default:"00"`
}

func handlerInit(w http.ResponseWriter, r *http.Request) {
	emp := &Employee{}
	t, _ := template.ParseFiles("main.html")
	t.Execute(w, emp)
}

func main() {
	http.HandleFunc("/", handlerInit)
	log.Fatal(http.ListenAndServe(":8081", nil))
}
