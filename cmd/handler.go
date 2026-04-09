package main

import (
	"ascii-art-web/internal"
	"fmt"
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
	}

	tmp.Execute(w, nil)
}

func AsciiArt(w http.ResponseWriter, r *http.Request) {
	InputText := r.FormValue("inputText")
	bannerType := r.FormValue("bannerType")

	result := internal.AsciiGen(InputText, bannerType)
	data := pageData{
		Result: result,
		Text:   InputText,
	}

	tmp, err := template.ParseFiles("../templates/home.html")

	if err != nil {
		log.Print(err.Error())
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
	}

	exErr := tmp.Execute(w, data)
	if exErr != nil {
		fmt.Println("500 Internal Server Error, for unhandled errors.")
	}
}
