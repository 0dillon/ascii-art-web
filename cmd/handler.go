package main

import (
	"ascii-art-web/internal"
	"html/template"
	"log"
	"net/http"
)

type pageData struct {
	Result string
	Text   string
}

func Home(w http.ResponseWriter, r *http.Request) {
	tmp, err := template.ParseFiles("../templates/home.html")
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = tmp.Execute(w, nil)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func AsciiArt(w http.ResponseWriter, r *http.Request) {
	InputText := r.FormValue("inputText")
	bannerType := r.FormValue("bannerType")
	
	result := internal.AsciiGen(InputText, bannerType)

	if InputText == "" || result == "" {
		http.Error(w, "400 bad request: input text is empty or non-printable characters", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Result: result,
		Text:   InputText,
	}

	tmp, err := template.ParseFiles("../templates/home.html")

	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = tmp.Execute(w, data)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
}
