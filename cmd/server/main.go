package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"example.com/pz6-gorm/internal/db"
	"example.com/pz6-gorm/internal/httpapi"
	"example.com/pz6-gorm/internal/models"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	d, err := db.Connect()
	if err != nil {
		return err
	}
	log.Println("Connected to PostgreSQL")

	sqlDB, err := d.DB()
	if err != nil {
		return fmt.Errorf("get connection pool: %w", err)
	}
	defer sqlDB.Close()

	if err := d.AutoMigrate(
		&models.User{},
		&models.Note{},
		&models.Tag{},
	); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	log.Println("AutoMigrate completed")

	r := httpapi.BuildRouter(d)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("listening on :8080")
	return server.ListenAndServe()
}
