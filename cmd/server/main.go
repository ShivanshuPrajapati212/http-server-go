package main

import (
	"net/http"

	"github.com/shivanshuprajapati212/http-server-go/pkg/handlers"
)

func main() {
	http.HandleFunc("/api/auth/signup", handlers.SignupHandler)

	http.ListenAndServe(":3000", nil)
}
