package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"sistemas-de-logs/database"
	"sistemas-de-logs/handlers"
	"sistemas-de-logs/monitor"
	"sistemas-de-logs/repository"
)

func main() {
	db, err := database.Connect()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	logRepo := repository.NewLogRepository(db)
	logHandler := handlers.NewLogHandler(logRepo)

	siteRepo := repository.NewSiteRepository(db)
	siteHandler := handlers.NewSiteHandler(siteRepo)

	siteMonitor := monitor.New(db)

	mux := http.NewServeMux()

	mux.HandleFunc("/logs", logHandler.Logs)
	mux.HandleFunc("/logs/", logHandler.LogByID)

	
	mux.HandleFunc("/sites", siteHandler.List)
	mux.HandleFunc("/sites/create", siteHandler.Create)
	mux.HandleFunc("/sites/delete", siteHandler.Delete)
	mux.HandleFunc("/database/reset", siteHandler.Reset)

	
	mux.Handle("/", http.FileServer(http.Dir("./frontend")))


	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			sites, err := siteRepo.FindActive()

			if err != nil {
				log.Println("Erro ao buscar sites:", err)
			} else {
				for _, site := range sites {
					go siteMonitor.Check(site)
				}
			}

			<-ticker.C
		}
	}()

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Printf(
		"Sistema de Logs rodando em http://localhost:%s",
		port,
	)

	log.Fatal(http.ListenAndServe(":"+port, mux))
} 	