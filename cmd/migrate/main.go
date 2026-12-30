package main

import (
	"context"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/hunterdishner/sillplate/config"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load(ctx)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	fmt.Printf("Running migrations as %s\n", cfg.MigrationDatabaseURLSafe())

	m, err := migrate.New("file://db/schema", cfg.MigrationDatabaseURL())
	if err != nil {
		log.Fatalf("initialize migrations: %v", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			fmt.Println("No new migrations to apply")
			return
		}
		log.Fatalf("run migrations: %v", err)
	}

	fmt.Println("Migrations applied successfully")
}
