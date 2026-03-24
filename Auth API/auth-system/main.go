package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"auth-system/config"
	"auth-system/routes"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDB()

	r := routes.SetupRoutes()

	fmt.Println("Server running on port 8080")

	http.ListenAndServe(":8080", r)
}
