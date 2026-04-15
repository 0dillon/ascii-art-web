package main

import (
	"ascii-art-web/internal"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSuccessfullHome(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	Home(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

}
func TestAscii(t *testing.T) {
	input := "hello"

	// Using standard strings with explicit \n to prevent invisible spacing bugs
	expected := "" +
		" _              _   _          \n" +
		"| |            | | | |         \n" +
		"| |__     ___  | | | |   ___   \n" +
		"|  _ \\   / _ \\ | | | |  / _ \\  \n" +
		"| | | | |  __/ | | | | | (_) | \n" +
		"|_| |_|  \\___| |_| |_|  \\___/  \n" +
		"                               \n" +
		"                               \n"

	output := internal.AsciiGen(input, "standard")

	if !reflect.DeepEqual(expected, output) {
		t.Errorf("Failed.\n Expected:\n[%v]\n Got:\n[%v]", expected, output)
	}
}

func TestAsciiArtHandler(t *testing.T) {
	formData := strings.NewReader("inputText=hello&bannerType=standard")

	req := httptest.NewRequest("POST", "/ascii-art", formData)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()

	AsciiArt(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}
}
func TestNotFound404(t *testing.T) {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", Home)
	mux.HandleFunc("POST /ascii-art", AsciiArt)

	req := httptest.NewRequest("GET", "/this-route-is-fake", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", resp.StatusCode)
	}
}
