package main

import (
 "net/http/httptest"
 "testing"
 "encoding/json"
)
func TestHealth(t *testing.T) {
 w := httptest.NewRecorder()
 routes().ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/health", nil))
 var body map[string]string
 if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil || body["status"] != "ok" { t.Fatal(w.Code, w.Body.String()) }
}
func TestUnknown(t *testing.T) {
 w := httptest.NewRecorder()
 routes().ServeHTTP(w, httptest.NewRequest("GET", "/unknown", nil))
 if w.Code != 404 { t.Fatal(w.Code) }
}
