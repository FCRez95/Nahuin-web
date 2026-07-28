package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/transport"
	"nahuin/server/internal/world"
)

const processShutdownTimeout = 30 * time.Second

// idempotentCloseListener lets the process stop accepting before draining
// clients while still handing the listener to http.Server.Shutdown for normal
// HTTP handler cleanup.
type idempotentCloseListener struct {
	net.Listener
	closeOnce sync.Once
	closeErr  error
}

func (l *idempotentCloseListener) Close() error {
	l.closeOnce.Do(func() {
		l.closeErr = l.Listener.Close()
	})
	return l.closeErr
}

func main() {
	processCtx, stopProcess := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopProcess()

	deliveryConfig, err := transport.DeliveryConfigFromEnv()
	if err != nil {
		log.Fatalf(
			"failed to load message delivery configuration: %v",
			err,
		)
	}
	persistenceConfig, err := persistence.RuntimePersistenceConfigFromEnv()
	if err != nil {
		log.Fatalf("failed to load persistence configuration: %v", err)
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

	runtimeEnvironment, err := persistence.RuntimeEnvironmentFromEnv(registry.Items())
	if err != nil {
		log.Fatalf("failed to configure persistence environment: %v", err)
	}
	var persistenceCoordinator *persistence.Coordinator
	if runtimeEnvironment.Mode == persistence.RuntimeEnvironmentPersistent {
		server.CharacterLoader = runtimeEnvironment.Loader
		server.CharacterAuthorizer = runtimeEnvironment.Loader
		persistenceCoordinator, err = persistence.NewRuntimePersistenceCoordinator(
			persistenceConfig,
			runtimeEnvironment.Store,
			state,
			server,
		)
		if err != nil {
			log.Fatalf("failed to construct persistence coordinator: %v", err)
		}
		server.PersistenceCoordinator = persistenceCoordinator
		server.PersistenceSaveAndLeaveTimeout = persistenceConfig.SaveAndLeaveTimeout
		log.Printf("persistent authenticated gameplay enabled")
	} else {
		log.Printf("development-only mode: authenticated gameplay persistence is disabled")
	}

	log.Printf("player speed validation enabled: %t", server.ValidatePlayerMovementSpeed)

	gameLoopDone := make(chan struct{})
	go func() {
		defer close(gameLoopDone)
		server.StartGameLoop(processCtx)
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", server.HealthzHandler)
	mux.HandleFunc("/debug/delivery-metrics", server.DeliveryMetricsHandler)
	mux.HandleFunc("/debug/persistence-metrics", server.PersistenceMetricsHandler)
	mux.HandleFunc("/ws", server.WebsocketHandler)
	mux.HandleFunc("/dev/player", server.DevPlayerHandler)
	mux.HandleFunc("/dev/player/character-summary", server.CharacterSummaryHandler)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "0.0.0.0:8080"
	}

	rawListener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen on %s: %v", addr, err)
	}
	listener := &idempotentCloseListener{Listener: rawListener}
	log.Printf("server listening on %s", addr)

	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	serveResult := make(chan error, 1)
	go func() {
		serveResult <- httpServer.Serve(listener)
	}()

	var unexpectedServeErr error
	select {
	case <-processCtx.Done():
		log.Printf("shutdown signal received")
	case serveErr := <-serveResult:
		if serveErr != nil &&
			!errors.Is(serveErr, http.ErrServerClosed) &&
			!errors.Is(serveErr, net.ErrClosed) {
			unexpectedServeErr = serveErr
		}
		stopProcess()
	}

	// Canceling processCtx stops authoritative producers. Wait for that loop
	// before preventing new HTTP/WebSocket work and sealing client outboxes.
	<-gameLoopDone
	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		processShutdownTimeout,
	)
	defer cancelShutdown()

	transferredPlayers := server.BeginPersistenceShutdown()
	if transferredPlayers > 0 {
		log.Printf("transferred %d player snapshot(s) to persistence shutdown", transferredPlayers)
	}
	if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Printf("stop accepting HTTP connections: %v", err)
	}

	httpShutdownResult := make(chan error, 1)
	go func() {
		httpShutdownResult <- httpServer.Shutdown(shutdownCtx)
	}()

	unfinishedWriters := server.ShutdownClients(shutdownCtx)
	if unfinishedWriters > 0 {
		log.Printf(
			"delivery shutdown deadline reached with %d writer(s) unfinished",
			unfinishedWriters,
		)
	}

	if shutdownErr := <-httpShutdownResult; shutdownErr != nil &&
		!errors.Is(shutdownErr, context.DeadlineExceeded) {
		log.Printf("HTTP shutdown error: %v", shutdownErr)
	}
	if err := server.WaitSessions(shutdownCtx); err != nil {
		log.Printf("session shutdown incomplete: %v", err)
	}
	if persistenceCoordinator != nil {
		remaining, drainErr := persistenceCoordinator.SealAndDrain(shutdownCtx)
		if drainErr != nil || remaining > 0 {
			metrics := persistenceCoordinator.MetricsSnapshot()
			log.Printf(
				"persistence_shutdown_incomplete dirty_players_remaining=%d active_saves=%d pending_snapshots=%d terminal_reservations=%d permanent_failures=%d error=%v",
				remaining,
				metrics.ActiveSaves,
				metrics.PendingSnapshots,
				metrics.TerminalReservations,
				metrics.PermanentFailures,
				drainErr,
			)
		}
	}

	if unexpectedServeErr != nil {
		log.Fatalf("HTTP server stopped unexpectedly: %v", unexpectedServeErr)
	}
}
