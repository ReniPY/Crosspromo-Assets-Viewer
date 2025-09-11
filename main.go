package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ReniPY/Crosspromo-Assets-Viewer/pkg/db"
	"github.com/ReniPY/Crosspromo-Assets-Viewer/pkg/server"
)

func main() {
	client, database := db.Connect()
	collection := database.Collection("appDynamicData")

	// Импорт JSON при необходимости
	if os.Getenv("IMPORT_JSON") == "true" {
		if err := db.ImportJSON(client, database.Name(), "appDynamicData", "mock/assets.json"); err != nil {
			log.Fatalf("Failed to import JSON: %v", err)
		}
	}

	// gRPC сервер
	go server.RunGRPCServer(collection, ":50051")

	// REST-wrapper
	restServer := server.NewRestServer("localhost:50051")
	http.Handle("/api/assets", restServer)

	// Статика фронта
	fs := http.FileServer(http.Dir("./frontend/dist"))
	http.Handle("/", fs)

	log.Println("REST server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
