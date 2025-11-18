package main

import (
	"log"
	"net/http"

	"github.com/jaliyaL/hello-world-service/internal/hello"
)

func main() {
	http.HandleFunc("/hello-world", hello.HelloWorldHandler)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
