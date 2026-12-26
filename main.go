package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("hello !")
	// Load environment variables from .env
	errr := godotenv.Load(".env")
	if errr != nil {
		log.Println("Warning: .env file not found")
	}
	portString := os.Getenv("PORT")
	router := chi.NewRouter()

	server := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}

	log.Printf("Server starting on PORT %v ", portString)

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
