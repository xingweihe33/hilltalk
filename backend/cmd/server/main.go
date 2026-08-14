package main

import (
	"context"
	"errors"
	"hilltalk/backend/config"
	"hilltalk/backend/internal/migration"
	mysqlrepo "hilltalk/backend/internal/repository/mysql"
	redisrepo "hilltalk/backend/internal/repository/redis"
	"hilltalk/backend/internal/router"
	"hilltalk/backend/pkg/oss"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	startupCtx, startupCancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer startupCancel()
	mysqlStore, err := mysqlrepo.New(startupCtx, cfg.MySQLDSN, cfg.MySQLMaxOpenConns, cfg.MySQLMaxIdleConns)
	if err != nil {
		log.Fatalf("connect MySQL: %v", err)
	}
	defer mysqlStore.Close()
	if cfg.RunMigrations {
		if err := migration.Run(startupCtx, mysqlStore.DB(), cfg.MigrationsDir); err != nil {
			log.Fatalf("run migrations: %v", err)
		}
	}
	redisStore := redisrepo.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err := redisStore.Ping(startupCtx); err != nil {
		log.Fatalf("connect Redis: %v", err)
	}
	defer redisStore.Close()
	objectStore, err := oss.New(startupCtx, oss.Config{Endpoint: cfg.S3Endpoint, PublicEndpoint: cfg.S3PublicEndpoint, Region: cfg.S3Region, Bucket: cfg.S3Bucket, AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, UsePathStyle: cfg.S3UsePathStyle, ManageBucket: cfg.S3ManageBucket})
	if err != nil {
		log.Fatalf("connect object storage: %v", err)
	}
	engine := router.New(cfg, mysqlStore, redisStore, redisStore, objectStore)
	server := &http.Server{Addr: cfg.Addr, Handler: engine, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		log.Printf("hilltalk API listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
