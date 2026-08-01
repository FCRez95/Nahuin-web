package transport

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/spatial"
	"nahuin/server/internal/world"
)

func TestInterestConfigAndCameraUseJavaScriptRounding(t *testing.T) {
	config := defaultInterestConfig()
	if err := validateInterestConfig(config); err != nil {
		t.Fatal(err)
	}
	if javascriptRound(-1.5) != -1 ||
		javascriptRound(-1.5001) != -2 ||
		javascriptRound(1.5) != 2 {
		t.Fatal("javascriptRound does not match Math.round")
	}
	for _, invalid := range []InterestConfig{
		{CellSizeTiles: math.NaN()},
		func() InterestConfig {
			value := config
			value.VisibilityEntryTiles = value.VisibilityExitTiles
			return value
		}(),
		func() InterestConfig {
			value := config
			value.CameraPlayerYRatio = 1.1
			return value
		}(),
	} {
		if err := validateInterestConfig(invalid); err == nil {
			t.Fatalf("invalid config accepted: %+v", invalid)
		}
	}
	gameplayMap := &world.GameplayMap{Width: 60, Height: 40}
	if _, err := cameraCenterForPlayer(
		world.Position{X: 22, Y: 21},
		nil,
		config,
	); err == nil {
		t.Fatal("missing zone map should fail camera geometry")
	}
	center, err := cameraCenterForPlayer(
		world.Position{X: 22, Y: 21},
		gameplayMap,
		config,
	)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(center.X-22) > 0.000001 ||
		math.Abs(center.Y-21.7954545) > 0.000001 {
		t.Fatalf("camera center = %+v", center)
	}
}

func TestInterestBootstrapSeedsExactVisibleAndReverseSets(t *testing.T) {
	server, client, viewer := newInterestTestRoute(t)
	near := addInterestTestMonster(
		t,
		server.State,
		"near",
		world.Position{X: viewer.Position.X + 2, Y: viewer.Position.Y},
	)
	_ = addInterestTestMonster(
		t,
		server.State,
		"far",
		world.Position{X: viewer.Position.X + 2.01, Y: viewer.Position.Y},
	)
	copies, err := server.interestSnapshotCopies(viewer)
	if err != nil {
		t.Fatal(err)
	}
	if len(copies.Monsters) != 1 ||
		copies.Monsters[0].MonsterID != near.MonsterID {
		t.Fatalf("snapshot monsters = %+v", copies.Monsters)
	}
	if err := server.registerBootstrapInterest(
		client,
		client.routeGeneration,
		copies,
	); err != nil {
		t.Fatal(err)
	}
	route := viewerKey{
		Client:          client,
		RouteGeneration: client.routeGeneration,
	}
	key := visibleEntityKey{
		ZoneID: viewer.ZoneID,
		Kind:   deliveryMonster,
		ID:     near.MonsterID,
	}
	server.interestMu.Lock()
	_, visible := server.memberships[route][key]
	_, held := server.holders[key][route]
	server.interestMu.Unlock()
	if !visible || !held {
		t.Fatalf("visible=%t reverse-held=%t", visible, held)
	}
}

func TestInstalledWorldBootstrapInterestDoesNotExposeAllAuthoredMonsters(t *testing.T) {
	bundle := installedTestWorld(t)
	state := world.NewState()
	if err := state.SetGameplayMaps(bundle.GameplayMaps()); err != nil {
		t.Fatal(err)
	}
	if err := state.InitializeNPCs(
		world.DefaultRookGuardNPCPlacements(),
		bundle.ContentRegistry(),
	); err != nil {
		t.Fatal(err)
	}
	server := NewServer(state, bundle.ContentRegistry())
	if err := state.InitializeMonsterLairs(
		bundle.MonsterLairDefinitions(),
		bundle.ContentRegistry().Monsters(),
		time.UnixMilli(1_000),
	); err != nil {
		t.Fatal(err)
	}
	monsters := state.MonsterCopiesInZone(world.ZoneRookGuard2)
	if len(monsters) != 151 {
		t.Fatalf("installed world monsters=%d want=151", len(monsters))
	}

	maxVisible := 0
	for _, monster := range monsters {
		viewer := world.RuntimePlayer{
			PlayerID:  "viewer",
			Name:      "Viewer",
			ZoneID:    world.ZoneRookGuard2,
			Position:  monster.Position,
			CurrentHP: 10,
		}
		copies, err := server.interestSnapshotCopies(viewer)
		if err != nil {
			t.Fatal(err)
		}
		if len(copies.Monsters) > maxVisible {
			maxVisible = len(copies.Monsters)
		}
	}
	if maxVisible == 0 || maxVisible >= len(monsters) || maxVisible > 40 {
		t.Fatalf(
			"installed bootstrap interest exposed max=%d of %d monsters",
			maxVisible,
			len(monsters),
		)
	}
	t.Logf(
		"maximum installed initial visibility was %d of %d monsters",
		maxVisible,
		len(monsters),
	)
}

func TestInterestHysteresisExitAndSameRevisionViewerReentry(t *testing.T) {
	server, client, viewer := newInterestTestRoute(t)
	monster := addInterestTestMonster(
		t,
		server.State,
		"monster",
		world.Position{X: viewer.Position.X + 2, Y: viewer.Position.Y},
	)
	copies, err := server.interestSnapshotCopies(viewer)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.registerBootstrapInterest(
		client,
		client.routeGeneration,
		copies,
	); err != nil {
		t.Fatal(err)
	}

	moved := moveInterestTestPlayer(
		t,
		server.State,
		viewer.PlayerID,
		world.Position{X: viewer.Position.X - 3.01, Y: viewer.Position.Y},
	)
	server.reconcileViewerAlreadyHeld(client, moved)
	if got := queuedMessageTypes(t, client); len(got) != 1 ||
		got[0] != "entity_visibility_exit" {
		t.Fatalf("exit messages = %v", got)
	}

	returned := moveInterestTestPlayer(
		t,
		server.State,
		viewer.PlayerID,
		viewer.Position,
	)
	server.reconcileViewerAlreadyHeld(client, returned)
	types := queuedMessageTypes(t, client)
	if len(types) != 2 ||
		types[0] != "entity_visibility_exit" ||
		types[1] != "monster_state" {
		t.Fatalf("exit/reentry messages = %v", types)
	}
	var entry protocol.MonsterStateMessage
	client.outbox.mu.Lock()
	entryPayload := append(
		[]byte(nil),
		client.outbox.slots[(client.outbox.head+1)%len(client.outbox.slots)].payload...,
	)
	client.outbox.mu.Unlock()
	if err := json.Unmarshal(entryPayload, &entry); err != nil {
		t.Fatal(err)
	}
	if len(entry.Payload.Monsters) != 1 ||
		entry.Payload.Monsters[0].Revision !=
			monster.ReplicationVersion.Revision {
		t.Fatalf("same-revision reentry = %+v", entry)
	}
}

func TestVisibleActionAdmissionRequiresEstablishedMembership(t *testing.T) {
	server, client, viewer := newInterestTestRoute(t)
	monster := addInterestTestMonster(
		t,
		server.State,
		"action-target",
		world.Position{X: viewer.Position.X + 1, Y: viewer.Position.Y},
	)
	copies, err := server.interestSnapshotCopies(viewer)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.registerBootstrapInterest(
		client,
		client.routeGeneration,
		copies,
	); err != nil {
		t.Fatal(err)
	}
	if !server.visibleToClient(
		client,
		deliveryMonster,
		monster.MonsterID,
	) {
		t.Fatal("established snapshot membership was not actionable")
	}
	route := viewerKey{
		Client:          client,
		RouteGeneration: client.routeGeneration,
	}
	key := visibleEntityKey{
		ZoneID: viewer.ZoneID,
		Kind:   deliveryMonster,
		ID:     monster.MonsterID,
	}
	server.interestMu.Lock()
	membership := server.memberships[route][key]
	membership.Phase = membershipEntering
	server.memberships[route][key] = membership
	server.interestMu.Unlock()
	if server.visibleToClient(client, deliveryMonster, monster.MonsterID) {
		t.Fatal("entering membership became actionable before entry admission")
	}
}

func TestVisibilityExitPurgesLatestStateTransactionally(t *testing.T) {
	outbox, _ := newSemanticTestOutbox(t)
	route := deliveryRouteContext{
		state:      clientRouteActive,
		generation: 1,
		zoneID:     "zone",
		playerID:   "viewer",
	}
	statePrepared, err := prepareDelivery(
		protocol.BuildPublicPlayerStateMessage(world.RuntimePlayer{
			PlayerID: "other",
			ZoneID:   "zone",
			ReplicationVersion: world.EntityVersion{
				Revision:      1,
				ChangedAtUnix: time.Now().UnixMilli(),
			},
		}),
		deliveryIntentDefault,
		DefaultDeliveryConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}
	stateCandidates, err := deliveryCandidatesForRoute(
		statePrepared,
		route,
		time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(stateCandidates[0]); err != nil {
		t.Fatal(err)
	}
	exit, err := protocol.BuildEntityVisibilityExitMessage(
		protocol.VisibilityEntityPlayer,
		"other",
		"zone",
	)
	if err != nil {
		t.Fatal(err)
	}
	exitPrepared, err := prepareDelivery(
		exit,
		deliveryIntentVisibilityExit,
		DefaultDeliveryConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}
	exitCandidates, err := deliveryCandidatesForRoute(
		exitPrepared,
		route,
		time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, purged, err := outbox.TryAdmitVisibilityTransition(
		exitCandidates[0],
		exitCandidates[0].Key,
	); err != nil {
		t.Fatal(err)
	} else if purged.Entries != 1 {
		t.Fatalf("purged = %+v", purged)
	}
}

func TestRepresentativeInterestFanoutReducesSlowWriterObligations(
	t *testing.T,
) {
	server := newTestServer(t)
	limits := OutboxLimits{
		MaxEntries:    256,
		MaxBytes:      4 * 1024 * 1024,
		MaxFrameBytes: 64 * 1024,
		MaxAge:        time.Minute,
	}
	players := make([]world.RuntimePlayer, 0, 100)
	clients := make([]*Client, 0, 100)
	for row := 0; row < 10; row++ {
		for column := 0; column < 10; column++ {
			index := row*10 + column
			player := world.RuntimePlayer{
				PlayerID: fmt.Sprintf("viewer-%03d", index),
				Name:     fmt.Sprintf("Viewer %03d", index),
				ZoneID:   world.ZoneRookGuard2,
				Position: world.Position{
					X: 2 + float64(column)*5,
					Y: 2 + float64(row)*5,
				},
				CurrentHP: 10,
			}
			server.State.AddOrUpdatePlayer(&player)
			detached, ok := server.State.PlayerCopy(player.PlayerID)
			if !ok {
				t.Fatalf("player %s missing after add", player.PlayerID)
			}
			players = append(players, detached)
			client := registerQueuedRouteClient(
				t,
				server,
				player.PlayerID,
				limits,
			)
			server.clientsMu.Lock()
			client.routeState = clientRouteActive
			client.routeZoneID = player.ZoneID
			client.routeGeneration = 1
			client.deliveryRegistration = uint64(index + 1)
			server.clientsMu.Unlock()
			clients = append(clients, client)
		}
	}
	for index, player := range players {
		copies, err := server.interestSnapshotCopies(player)
		if err != nil {
			t.Fatalf("viewer %d snapshot: %v", index, err)
		}
		if err := server.registerBootstrapInterest(
			clients[index],
			clients[index].routeGeneration,
			copies,
		); err != nil {
			t.Fatalf("viewer %d interest registration: %v", index, err)
		}
	}

	near := addInterestTestMonster(
		t,
		server.State,
		"load-near",
		world.Position{X: 12, Y: 12},
	)
	server.reconcileEntityUpsertAlreadyHeld(
		spatialCopyForInterestMonster(near),
	)
	distant := addInterestTestMonster(
		t,
		server.State,
		"load-distant",
		world.Position{X: 43, Y: 43},
	)
	server.reconcileEntityUpsertAlreadyHeld(
		spatialCopyForInterestMonster(distant),
	)

	for _, position := range []world.Position{
		{X: 14, Y: 12},
		{X: 28, Y: 28},
		{X: 44, Y: 8},
	} {
		near = moveInterestTestMonster(
			t,
			server.State,
			near.MonsterID,
			position,
		)
		server.reconcileEntityUpsertAlreadyHeld(
			spatialCopyForInterestMonster(near),
		)
	}
	movedViewer := moveInterestTestPlayer(
		t,
		server.State,
		players[0].PlayerID,
		world.Position{X: 43, Y: 43},
	)
	server.reconcileViewerAlreadyHeld(clients[0], movedViewer)
	playerEntity, ok := server.State.CurrentSpatialEntity(
		movedViewer.ZoneID,
		world.SpatialEntityPlayer,
		movedViewer.PlayerID,
	)
	if !ok {
		t.Fatal("moved viewer missing from world index")
	}
	server.reconcileEntityUpsertAlreadyHeld(playerEntity)
	server.publishAnchoredPresentationAlreadyHeld(
		world.ZoneRookGuard2,
		protocol.HealingAppliedMessage{
			Type: "healing_applied",
			Payload: protocol.HealingAppliedPayload{
				SourceKind:     "test",
				PlayerID:       movedViewer.PlayerID,
				PlayerPosition: movedViewer.Position,
				Amount:         1,
			},
		},
		[]world.Position{movedViewer.Position},
	)

	metrics := server.deliveryMetricsSnapshot().Interest
	if metrics.ZoneWideRecipients == 0 ||
		metrics.InterestRecipients >= metrics.ZoneWideRecipients {
		t.Fatalf(
			"recipient estimates: interest=%d zone-wide=%d",
			metrics.InterestRecipients,
			metrics.ZoneWideRecipients,
		)
	}
	if metrics.InterestLogicalBytes >= metrics.ZoneWideLogicalBytes {
		t.Fatalf(
			"logical byte estimates: interest=%d zone-wide=%d",
			metrics.InterestLogicalBytes,
			metrics.ZoneWideLogicalBytes,
		)
	}
	if metrics.NonvisibleStateSkipped == 0 ||
		metrics.PresentationRecipients >= 100 {
		t.Fatalf("interest reduction evidence missing: %+v", metrics)
	}
	if metrics.CurrentWaiters != 0 {
		t.Fatalf("visibility waiters leaked: %+v", metrics)
	}
	t.Logf(
		"viewers=100 zoneWideRecipients=%d interestRecipients=%d zoneWideLogicalBytes=%d interestLogicalBytes=%d",
		metrics.ZoneWideRecipients,
		metrics.InterestRecipients,
		metrics.ZoneWideLogicalBytes,
		metrics.InterestLogicalBytes,
	)
	assertInterestMembershipMatchesFinalGeometry(
		t,
		server,
		near,
		distant,
	)
}

func assertInterestMembershipMatchesFinalGeometry(
	t *testing.T,
	server *Server,
	monsters ...world.RuntimeMonster,
) {
	t.Helper()
	server.interestMu.Lock()
	defer server.interestMu.Unlock()
	for _, monster := range monsters {
		key := visibleEntityKey{
			ZoneID: monster.ZoneID,
			Kind:   deliveryMonster,
			ID:     monster.MonsterID,
		}
		for route, viewer := range server.viewers {
			_, holds := server.memberships[route][key]
			distanceCenter := spatial.Point{
				X: viewer.Center.X,
				Y: viewer.Center.Y,
			}
			entityPoint := spatial.Point(monster.Position)
			if spatial.WithinRadius(
				distanceCenter,
				entityPoint,
				server.interestConfig.VisibilityEntryTiles,
			) && !holds {
				t.Fatalf(
					"viewer in entry range does not hold %s",
					monster.MonsterID,
				)
			}
			if !spatial.WithinRadius(
				distanceCenter,
				entityPoint,
				server.interestConfig.VisibilityExitTiles,
			) && holds {
				t.Fatalf(
					"viewer outside exit range still holds %s",
					monster.MonsterID,
				)
			}
		}
	}
}

func newInterestTestRoute(
	t *testing.T,
) (*Server, *Client, world.RuntimePlayer) {
	t.Helper()
	server := newTestServer(t)
	config := defaultInterestConfig()
	config.VisibilityEntryTiles = 2
	config.VisibilityExitTiles = 3
	config.PresentationTiles = 4
	config.MaxViewportWidthPixels = 44
	config.MaxViewportHeightPixels = 44
	config.CameraPlayerXRatio = 0.5
	config.CameraPlayerYRatio = 0.5
	if err := server.initializeInterest(config); err != nil {
		t.Fatal(err)
	}
	viewer := world.RuntimePlayer{
		PlayerID:  "viewer",
		Name:      "Viewer",
		ZoneID:    world.ZoneRookGuard2,
		Position:  world.Position{X: 20, Y: 20},
		CurrentHP: 10,
	}
	server.State.AddOrUpdatePlayer(&viewer)
	viewer, _ = server.State.PlayerCopy(viewer.PlayerID)
	client := registerQueuedRouteClient(
		t,
		server,
		viewer.PlayerID,
		routeTestOutboxLimits(),
	)
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = viewer.ZoneID
	client.routeGeneration = 1
	server.clientsMu.Unlock()
	return server, client, viewer
}

func addInterestTestMonster(
	t *testing.T,
	state *world.State,
	id string,
	position world.Position,
) world.RuntimeMonster {
	t.Helper()
	monster := world.CreateMonsterInZone(
		world.ZoneRookGuard2,
		id,
		testMonster(t, "slime"),
		position,
	)
	state.Lock()
	state.EnsureEntityRevisionAvailableLocked()
	state.Monsters[id] = monster
	state.CommitEntityMutationLocked(time.Now(), world.EntityMutationSet{
		Monsters: []*world.RuntimeMonster{monster},
	})
	state.Unlock()
	return world.DetachRuntimeMonster(monster)
}

func moveInterestTestPlayer(
	t *testing.T,
	state *world.State,
	playerID string,
	position world.Position,
) world.RuntimePlayer {
	t.Helper()
	state.Lock()
	player := state.Players[playerID]
	state.EnsureEntityRevisionAvailableLocked()
	player.Position = position
	state.CommitEntityMutationLocked(time.Now(), world.EntityMutationSet{
		Players: []*world.RuntimePlayer{player},
	})
	state.Unlock()
	copy, ok := state.PlayerCopy(playerID)
	if !ok {
		t.Fatal("moved player missing")
	}
	return copy
}

func moveInterestTestMonster(
	t *testing.T,
	state *world.State,
	monsterID string,
	position world.Position,
) world.RuntimeMonster {
	t.Helper()
	state.Lock()
	monster := state.Monsters[monsterID]
	if monster == nil {
		state.Unlock()
		t.Fatalf("monster %s missing", monsterID)
	}
	state.EnsureEntityRevisionAvailableLocked()
	monster.Position = position
	state.CommitEntityMutationLocked(time.Now(), world.EntityMutationSet{
		Monsters: []*world.RuntimeMonster{monster},
	})
	copy := world.DetachRuntimeMonster(monster)
	state.Unlock()
	return copy
}

func spatialCopyForInterestMonster(
	monster world.RuntimeMonster,
) world.SpatialEntityCopy {
	return world.SpatialEntityCopy{
		Kind:     world.SpatialEntityMonster,
		ID:       monster.MonsterID,
		ZoneID:   monster.ZoneID,
		Position: monster.Position,
		Revision: monster.ReplicationVersion.Revision,
		Monster:  &monster,
	}
}
