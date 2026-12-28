package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/BAYMAX786/Project_1/controller"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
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

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           30,
	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", controller.HandlerReadiness)
	v1Router.Get("/err", controller.HandlerErr)

	router.Mount("/v1", v1Router)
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
