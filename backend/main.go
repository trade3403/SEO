package main

import (
 "encoding/json"
 "log"
 "net/http"
 "time"
)

func routes() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
 })
 return mux
}

func main() {
 s := &http.Server{Addr:":8080", Handler:routes(), ReadHeaderTimeout:5*time.Second, ReadTimeout:10*time.Second, WriteTimeout:10*time.Second}
 log.Fatal(s.ListenAndServe())
}
