package main

import (
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	health(rec, httptest.NewRequest("GET", "/healthz", nil))

	if rec.Body.String() != "OK" {
		t.Fatal("want ok")
	}

}
