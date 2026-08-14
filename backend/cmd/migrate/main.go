package main

import (
	"context"
	"hilltalk/backend/config"
	"hilltalk/backend/internal/migration"
	mysqlrepo "hilltalk/backend/internal/repository/mysql"
	"log"
	"time"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	store, err := mysqlrepo.New(ctx, cfg.MySQLDSN, cfg.MySQLMaxOpenConns, cfg.MySQLMaxIdleConns)
	if err != nil {
		log.Fatalf("connect MySQL: %v", err)
	}
	defer store.Close()
	if err := migration.Run(ctx, store.DB(), cfg.MigrationsDir); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Print("database migrations are up to date")
}
