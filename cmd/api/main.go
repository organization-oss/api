package main

import (
    "log"
    "net/http"
    "os"

    "github.com/organization-oss/games-api/internal/server"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    mux := server.NewMux()
    log.Printf("games-api listening on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}
