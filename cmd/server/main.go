package main

import (
	"flag"
	"log"
	"net/http"

	"dandai/internal/api"
	"dandai/internal/config"
	"dandai/internal/llm"
	"dandai/internal/orchestrator"
	"dandai/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	preset := flag.String("preset", "config/presets/relaxed.json", "session preset config path")
	flag.Parse()

	cfg, err := config.Load(*preset)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	gameStore := store.NewGameStore()
	prompter := llm.NewClient(llm.Config{})

	sessionMgr := orchestrator.NewManager(gameStore, prompter, cfg)

	router := api.NewRouter(sessionMgr, gameStore, cfg)

	handler := http.Handler(router)

	log.Printf("D&AI Game Master server starting on %s", *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
