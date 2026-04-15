package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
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
func TestSuccessfullAscii(t *testing.T) {
	data := url.Values{}
	data.Set("InputType", "I am Micheal")
	data.Set("bannerType", "standard")

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(data.Encode()))

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded" )

	w := httptest.NewRecorder()
	AsciiArt(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

}
