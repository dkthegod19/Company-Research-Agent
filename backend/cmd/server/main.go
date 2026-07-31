package main

import (
	"log"
	"net/http"

	"company-researcher/backend/internal/api"
	"company-researcher/backend/internal/config"
	"company-researcher/backend/internal/services"
	"company-researcher/backend/internal/storage"
)

func main() {
	cfg := config.Load()

	store := storage.NewJobStore()
	researchService := services.NewResearchService(store)
	router := api.NewRouter(researchService)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
