package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("GET /halo", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        fmt.Fprintln(w, `{"pesan": "API Golang pertama jalan bos!"}`)
    })

    fmt.Println("Server jalan di http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}