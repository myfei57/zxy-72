package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"desalplant/internal/console"
)

func main() {
	dataDir := os.Getenv("DESALPLANT_DATA")
	if dataDir == "" {
		dataDir = "data"
	}
	plant := console.NewPlant(filepath.Join(dataDir, "plant.json"))
	addr := os.Getenv("DESALPLANT_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: addr, Handler: console.NewRouter(plant)}
	log.Printf("desalplant listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
