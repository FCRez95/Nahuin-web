package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/transport"
	"nahuin/server/internal/world"
)

func main() {
	deliveryConfig, err := transport.DeliveryConfigFromEnv()
	if err != nil {
		log.Fatalf(
			"failed to load message delivery configuration: %v",
			err,
		)
	}

	registry, err := content.NewDefaultRegistry()
	if err != nil {
		log.Fatalf("failed to construct content registry: %v", err)
	}

	state := world.NewState()

	gameplayMap, err := world.LoadGameplayMap("data/maps/zone_1.json")
	if err != nil {
		log.Fatalf("failed to load gameplay map: %v", err)
	}

	rookGuardMap, err := world.LoadGameplayMap("data/maps/rookguard_zone1.json")
	if err != nil {
		log.Fatalf("failed to load rookguard gameplay map: %v", err)
	}

	rookGuardStageTwoMap, err := world.LoadGameplayMap("data/maps/rookguard_zone2.json")
	if err != nil {
		log.Fatalf("failed to load rookguard stage 2 gameplay map: %v", err)
	}

	state.SetGameplayMaps(map[string]*world.GameplayMap{
		gameplayMap.ZoneID:          gameplayMap,
		rookGuardMap.ZoneID:         rookGuardMap,
		rookGuardStageTwoMap.ZoneID: rookGuardStageTwoMap,
	})

	server, err := transport.NewServerWithDeliveryConfig(
		state,
		deliveryConfig,
		registry,
	)
	if err != nil {
		log.Fatalf("failed to construct transport server: %v", err)
	}

	if err := state.InitializeMonsterLairs(
		world.DefaultRookGuardMonsterLairs(),
		time.Now(),
	); err != nil {
		log.Fatalf("failed to initialize monster lairs: %v", err)
	}

	if characterStore, configured := persistence.NewSupabaseCharacterStoreFromEnv(); configured {
		server.CharacterLoader = characterStore
		server.CharacterAuthorizer = characterStore
		log.Printf("supabase character loading/authorization enabled")
	} else {
		log.Printf("supabase character loading/authorization disabled: missing SUPABASE_URL/SUPABASE_ANON_KEY")
	}

	if characterSaver, configured := persistence.NewSupabaseRuntimeCharacterSaverFromEnv(registry.Items()); configured {
		server.CharacterSaver = characterSaver
		log.Printf("supabase service-role character saving enabled")
	} else {
		log.Printf("supabase service-role character saving disabled: missing SUPABASE_URL/SUPABASE_SERVICE_ROLE_KEY")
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
