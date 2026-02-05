package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/brahimrizqHireme/go-rest-api/internal/app"
	"github.com/brahimrizqHireme/go-rest-api/internal/configs"
	"github.com/brahimrizqHireme/go-rest-api/internal/db"
)


func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	database, err := db.Open(cfg.Database.DSN(), cfg.AppEnv)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Migrate(database); err != nil {
		log.Fatal(err)
	}

	if err := db.Seed(database); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      app.NewRouter(database),
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	log.Printf("API running on :%s", cfg.Server.Port)
	log.Fatal(server.ListenAndServe())
}
