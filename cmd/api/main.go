package main

import (
	"fmt"
	"log"

	"github.com/huguescodeur/ecom/internal/api"
	"github.com/huguescodeur/ecom/internal/config"
	"github.com/huguescodeur/ecom/internal/db"
)

func main() {
	cfg := config.Load()

	// dsn := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable&connect_timeout=5", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable connect_timeout=5",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)

	database, err := db.SQLStorage(dsn)
	if err != nil {

		log.Fatal(err)
	}
	defer database.Close()

	port := ":" + cfg.AppPort

	server := api.NewAPIServer(port, database)
	server.Run()
}
