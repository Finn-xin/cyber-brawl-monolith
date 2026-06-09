package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"cyber-brawl-monolith/internal/config"
	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/server"
	"cyber-brawl-monolith/internal/service"
	"cyber-brawl-monolith/internal/store"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()

	os.MkdirAll("data", 0755)
	os.MkdirAll(cfg.Server.UploadDir, 0755)

	sqliteStore, err := store.NewSQLiteStore(cfg.Storage.SQLitePath)
	if err != nil {
		log.Fatalf("failed to init sqlite: %v", err)
	}
	defer sqliteStore.Close()

	var redisStore *store.RedisStore
	redisStore, err = store.NewRedisStore(cfg.Storage.RedisAddr, cfg.Storage.RedisPassword, cfg.Storage.RedisDB)
	if err != nil {
		log.Printf("WARNING: Redis unavailable, falling back to DB-only matching: %v", err)
		redisStore = nil
	} else {
		defer redisStore.Close()
	}

	awakenEngine, err := engine.NewAwakenEngine(ctx, &cfg.Engine)
	if err != nil {
		log.Fatalf("failed to init awaken engine: %v", err)
	}

	battleEngine, err := engine.NewBattleEngine(ctx, &cfg.Engine, cfg.Battle.BaseHP)
	if err != nil {
		log.Fatalf("failed to init battle engine: %v", err)
	}

	cardSvc := service.NewCardService(sqliteStore, awakenEngine, cfg.Server.UploadDir, cfg.Engine.UploadBaseURL)
	matchSvc := service.NewMatchService(redisStore, sqliteStore, cfg.Battle.MatchScoreRange)
	battleSvc := service.NewBattleService(sqliteStore, matchSvc, battleEngine, cfg.Battle.WinScore, cfg.Battle.LoseScore)

	srv := server.NewServer(cardSvc, battleSvc, cfg.Server.UploadDir)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Cyber Brawl server running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
