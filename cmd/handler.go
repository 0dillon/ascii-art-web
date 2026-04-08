package main

import (
	"html/template"
	"log"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	tmp, err := template.ParseFiles("../templates/home.html")

	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
	}

	tmp.Execute(w, nil)
}

func AsciiArt(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Please work"))
}
