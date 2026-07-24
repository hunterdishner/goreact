package main

import (
	"context"
	"fmt"
	"log"

	"github.com/hunterdishner/goreact/app"
	"github.com/hunterdishner/goreact/config"
	"github.com/hunterdishner/goreact/db"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load(ctx)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	fmt.Printf("Connecting to database at %s\n", cfg.DatabaseURLSafe())
	dbConn, err := db.New(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer dbConn.Close()

	application := app.New(cfg, dbConn)

	fmt.Println("Starting goreact API...")
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
