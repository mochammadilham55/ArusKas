package main

import (
	"log"
	"net/http"
)

func main() {
	awal, err := Muat(fileData)
	if err != nil {
		log.Fatal(err)
	}
	data = awal

	static := http.FileServer(http.Dir("static"))
	http.Handle("GET /static/", http.StripPrefix("/static/", static))
	http.HandleFunc("GET /{$}", logging(home))
	http.HandleFunc("POST /tambah", logging(tambah))
	http.HandleFunc("POST /edit", logging(edit))
	http.HandleFunc("POST /hapus", logging(hapus))
	http.HandleFunc("POST /undo", logging(undo))

	log.Println("Buka http://localhost:8080")

	aman := http.NewCrossOriginProtection().Handler(http.DefaultServeMux)
	log.Fatal(http.ListenAndServe("localhost:8080", aman))
}
