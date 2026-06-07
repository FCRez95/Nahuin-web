package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/transport"
	"nahuin/server/internal/world"
)

func main() {
	state := world.NewState()
	gameplayMap, err := world.LoadGameplayMap("data/maps/zone_1.json")
	if err != nil {
		log.Fatalf("failed to load gameplay map: %v", err)
	}
	state.SetGameplayMap(gameplayMap)
	server := transport.NewServer(state)
	if characterStore, configured := persistence.NewSupabaseCharacterStoreFromEnv(); configured {
		server.CharacterLoader = characterStore
		server.CharacterSaver = characterStore
		log.Printf("supabase character persistence enabled")
	} else {
		log.Printf("supabase character persistence disabled: missing SUPABASE_URL/SUPABASE_ANON_KEY")
	}
	log.Printf("player speed validation enabled: %t", server.ValidatePlayerMovementSpeed)

	go server.StartGameLoop(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", server.HealthzHandler)
	mux.HandleFunc("/ws", server.WebsocketHandler)
	mux.HandleFunc("/dev/player", server.DevPlayerHandler)
	mux.HandleFunc("/dev/player/character-summary", server.CharacterSummaryHandler)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "0.0.0.0:8080"
	}

	log.Printf("server listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
