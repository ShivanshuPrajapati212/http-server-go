package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/shivanshuprajapati212/http-server-go/internal/database"
	"github.com/shivanshuprajapati212/http-server-go/pkg/handlers"
)

func main() {
	client, err := database.ConnectToMongoDB()
	if err != nil {
		fmt.Println("Failed to connect to db: ", err)
		return
	}
	defer client.Disconnect(context.Background())

	fmt.Println("Connected to MongoDB")

	http.HandleFunc("POST /api/auth/signup", handlers.SignupHandler)
	http.HandleFunc("POST /api/auth/login", handlers.LoginHandler)

	http.ListenAndServe(":3000", nil)
}
