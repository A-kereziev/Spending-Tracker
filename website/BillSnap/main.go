package main

import (
    "log"
    "net/http"
)

func main() {
    fs := http.FileServer(http.Dir("./web"))

    http.Handle("/", fs)

    log.Println("Serving on http://0.0.0.0:4321")
    log.Fatal(http.ListenAndServe(":4321", nil))
}