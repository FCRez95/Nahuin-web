package transport

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/spatial"
	"nahuin/server/internal/world"
)

const (
	defaultInterestCellTiles       = 6.0
	defaultVisibilityEntryTiles    = 13.0
	defaultVisibilityExitTiles     = 15.0
	defaultPresentationTiles       = 16.0
	defaultMaxViewportWidthPixels  = 956.0
	defaultMaxViewportHeightPixels = 440.0
	defaultInterestTilePixels      = 44.0
	defaultCameraPlayerXRatio      = 0.50
	defaultCameraPlayerYRatio      = 0.58
)

var (
	errInterestInvariant  = errors.New("interest invariant failed")
	errVisibilityCanceled = errors.New("visibility admission canceled")
)

type InterestConfig struct {
	CellSizeTiles           float64
	VisibilityEntryTiles    float64
	VisibilityExitTiles     float64
	PresentationTiles       float64
	MaxViewportWidthPixels  float64
	MaxViewportHeightPixels float64
	TilePixels              float64
	CameraPlayerXRatio      float64
	CameraPlayerYRatio      float64
}

func defaultInterestConfig() InterestConfig {
	return InterestConfig{
		CellSizeTiles:           defaultInterestCellTiles,
		VisibilityEntryTiles:    defaultVisibilityEntryTiles,
		VisibilityExitTiles:     defaultVisibilityExitTiles,
		PresentationTiles:       defaultPresentationTiles,
		MaxViewportWidthPixels:  defaultMaxViewportWidthPixels,
		MaxViewportHeightPixels: defaultMaxViewportHeightPixels,
		TilePixels:              defaultInterestTilePixels,
		CameraPlayerXRatio:      defaultCameraPlayerXRatio,
		CameraPlayerYRatio:      defaultCameraPlayerYRatio,
	}
}

func validateInterestConfig(config InterestConfig) error {
	values := []float64{
		config.CellSizeTiles,
		config.VisibilityEntryTiles,
		config.VisibilityExitTiles,
		config.PresentationTiles,
		config.MaxViewportWidthPixels,
		config.MaxViewportHeightPixels,
		config.TilePixels,
	}
	for _, value := range values {
		if !finiteInterestValue(value) || value <= 0 {
			return fmt.Errorf("interest geometry must be finite and positive")
		}
	}
	if config.VisibilityEntryTiles >= config.VisibilityExitTiles ||
		config.VisibilityExitTiles > config.PresentationTiles {
		return fmt.Errorf("interest radii must satisfy entry < exit <= presentation")
	}
	if !finiteInterestValue(config.CameraPlayerXRatio) ||
		!finiteInterestValue(config.CameraPlayerYRatio) ||
		config.CameraPlayerXRatio < 0 ||
		config.CameraPlayerXRatio > 1 ||
		config.CameraPlayerYRatio < 0 ||
		config.CameraPlayerYRatio > 1 {
		return fmt.Errorf("camera anchor ratios must be within zero and one")
	}
	return nil
}

type visibleEntityKey struct {
	ZoneID string
	Kind   deliveryEntityKind
	ID     string
}

type viewerKey struct {
	Client          *Client
	RouteGeneration uint64
}

type cameraCenter struct {
	X float64
	Y float64
}

type viewerRecord struct {
	Key            viewerKey
	PlayerID       string
	ZoneID         string
	Center         cameraCenter
	CameraRevision world.EntityRevision
}

type visibilityCycle uint64
type visibilityTicket uint64

type membershipPhase uint8

const (
	membershipEntering membershipPhase = iota
	membershipEstablished
	membershipExiting
)

type visibleMembership struct {
	Cycle                     visibilityCycle
	Phase                     membershipPhase
	EntityRevision            world.EntityRevision
	EvaluatedAtCameraRevision world.EntityRevision
}

type audienceRevisionWatermark struct {
	Revision world.EntityRevision
	Removed  bool
	Position world.Position
}

type visibilityAdmissionKind uint8

const (
	visibilityAdmissionEntry visibilityAdmissionKind = iota
	visibilityAdmissionState
	visibilityAdmissionExit
	visibilityAdmissionRemoval
)

type routeEntityKey struct {
	Route  viewerKey
	Entity visibleEntityKey
}

type visibilityWaiter struct {
	ready    chan struct{}
	signaled bool
}

type visibilitySequence struct {
	mu       sync.Mutex
	next     visibilityTicket
	serving  visibilityTicket
	canceled bool
	waiters  map[visibilityTicket]*visibilityWaiter
}

type visibilityAdmissionPermit struct {
	Key            visibleEntityKey
	Route          viewerKey
	Cycle          visibilityCycle
	Ticket         visibilityTicket
	Kind           visibilityAdmissionKind
	Revision       world.EntityRevision
	FirstPendingAt time.Time
	Message        any
	Intent         deliveryIntent
	Purge          bool
	Sequence       *visibilitySequence
}

func newVisibilitySequence() *visibilitySequence {
	return &visibilitySequence{
		next:    1,
		serving: 1,
		waiters: make(map[visibilityTicket]*visibilityWaiter),
	}
}

func (sequence *visibilitySequence) allocate() visibilityTicket {
	sequence.mu.Lock()
	defer sequence.mu.Unlock()
	if sequence.canceled || sequence.next == 0 {
		return 0
	}
	ticket := sequence.next
	sequence.next++
	waiter := &visibilityWaiter{ready: make(chan struct{})}
	if ticket == sequence.serving {
		close(waiter.ready)
		waiter.signaled = true
	}
	sequence.waiters[ticket] = waiter
	return ticket
}

func (sequence *visibilitySequence) wait(
	ticket visibilityTicket,
	waitStarted func(),
	waitFinished func(),
) error {
	sequence.mu.Lock()
	waiter := sequence.waiters[ticket]
	canceled := sequence.canceled
	waiting := waiter != nil && !waiter.signaled && !canceled
	if waiting && waitStarted != nil {
		waitStarted()
	}
	sequence.mu.Unlock()
	if waiter == nil || canceled {
		return errVisibilityCanceled
	}
	if waiting && waitFinished != nil {
		defer waitFinished()
	}
	<-waiter.ready
	sequence.mu.Lock()
	defer sequence.mu.Unlock()
	if sequence.canceled || sequence.serving != ticket {
		return errVisibilityCanceled
	}
	return nil
}

func (sequence *visibilitySequence) complete(ticket visibilityTicket) {
	sequence.mu.Lock()
	defer sequence.mu.Unlock()
	if sequence.serving != ticket {
		return
	}
	delete(sequence.waiters, ticket)
	sequence.serving++
	if waiter := sequence.waiters[sequence.serving]; waiter != nil &&
		!waiter.signaled {
		close(waiter.ready)
		waiter.signaled = true
	}
}

func (sequence *visibilitySequence) cancel() {
	sequence.mu.Lock()
	defer sequence.mu.Unlock()
	if sequence.canceled {
		return
	}
	sequence.canceled = true
	for _, waiter := range sequence.waiters {
		if !waiter.signaled {
			close(waiter.ready)
			waiter.signaled = true
		}
	}
}

func javascriptRound(value float64) float64 {
	return math.Floor(value + 0.5)
}

func cameraCenterForPlayer(
	position world.Position,
	gameplayMap *world.GameplayMap,
	config InterestConfig,
) (cameraCenter, error) {
	if gameplayMap == nil ||
		gameplayMap.Width <= 0 ||
		gameplayMap.Height <= 0 ||
		!finiteInterestValue(position.X) ||
		!finiteInterestValue(position.Y) {
		return cameraCenter{}, fmt.Errorf("camera geometry is invalid")
	}
	playerStageX := (position.X + 0.5) * config.TilePixels
	playerStageY := (float64(gameplayMap.Height) - position.Y - 0.5) *
		config.TilePixels
	mapPixelWidth := float64(gameplayMap.Width) * config.TilePixels
	mapPixelHeight := float64(gameplayMap.Height) * config.TilePixels
	minWorldX := math.Min(
		0,
		config.MaxViewportWidthPixels-mapPixelWidth,
	)
	minWorldY := math.Min(
		0,
		config.MaxViewportHeightPixels-mapPixelHeight,
	)
	worldX := javascriptRound(clampInterest(
		config.MaxViewportWidthPixels*config.CameraPlayerXRatio-playerStageX,
		minWorldX,
		0,
	))
	worldY := javascriptRound(clampInterest(
		config.MaxViewportHeightPixels*config.CameraPlayerYRatio-playerStageY,
		minWorldY,
		0,
	))
	centerStageX := config.MaxViewportWidthPixels*0.5 - worldX
	centerStageY := config.MaxViewportHeightPixels*0.5 - worldY
	return cameraCenter{
		X: centerStageX/config.TilePixels - 0.5,
		Y: float64(gameplayMap.Height) -
			centerStageY/config.TilePixels -
			0.5,
	}, nil
}

func clampInterest(value, minimum, maximum float64) float64 {
	return math.Max(minimum, math.Min(value, maximum))
}

func finiteInterestValue(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (s *Server) initializeInterest(config InterestConfig) error {
	if err := validateInterestConfig(config); err != nil {
		return err
	}
	s.interestConfig = config
	s.viewerGrids = make(map[string]*spatial.Grid[viewerKey])
	s.viewers = make(map[viewerKey]*viewerRecord)
	s.memberships = make(map[viewerKey]map[visibleEntityKey]visibleMembership)
	s.holders = make(map[visibleEntityKey]map[viewerKey]struct{})
	s.visibilityCycles = make(map[routeEntityKey]visibilityCycle)
	s.audienceWatermarks = make(
		map[visibleEntityKey]audienceRevisionWatermark,
	)
	s.visibilitySequences = make(
		map[routeEntityKey]*visibilitySequence,
	)
	return nil
}

func (s *Server) interestSnapshotCopies(
	player world.RuntimePlayer,
) (world.ZoneSnapshotCopies, error) {
	if !world.IsOnlinePlayerZone(player.ZoneID) {
		return s.State.SnapshotCopiesInZone(
			player.ZoneID,
			player.PlayerID,
			false,
		), nil
	}
	center, err := cameraCenterForPlayer(
		player.Position,
		s.State.GameplayMapForZone(player.ZoneID),
		s.interestConfig,
	)
	if err != nil {
		return world.ZoneSnapshotCopies{}, err
	}
	return s.State.InterestSnapshotCopiesInZone(
		player.ZoneID,
		player.PlayerID,
		world.Position{X: center.X, Y: center.Y},
		s.interestConfig.VisibilityEntryTiles,
	)
}

func (s *Server) registerBootstrapInterest(
	client *Client,
	generation uint64,
	copies world.ZoneSnapshotCopies,
) error {
	if !world.IsOnlinePlayerZone(copies.ZoneID) {
		return nil
	}
	if copies.Player == nil {
		return fmt.Errorf("%w: snapshot owner is missing", errInterestInvariant)
	}
	center, err := cameraCenterForPlayer(
		copies.Player.Position,
		s.State.GameplayMapForZone(copies.ZoneID),
		s.interestConfig,
	)
	if err != nil {
		return err
	}
	route := viewerKey{Client: client, RouteGeneration: generation}
	record := &viewerRecord{
		Key:            route,
		PlayerID:       copies.Player.PlayerID,
		ZoneID:         copies.ZoneID,
		Center:         center,
		CameraRevision: copies.Player.ReplicationVersion.Revision,
	}

	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	if s.viewers[route] != nil {
		return fmt.Errorf("%w: duplicate viewer route", errInterestInvariant)
	}
	grid := s.viewerGrids[copies.ZoneID]
	if grid == nil {
		grid, err = spatial.NewGrid[viewerKey](s.interestConfig.CellSizeTiles)
		if err != nil {
			return err
		}
		s.viewerGrids[copies.ZoneID] = grid
	}
	if err := grid.Upsert(route, spatial.Point(center)); err != nil {
		return err
	}
	s.viewers[route] = record
	s.memberships[route] = make(map[visibleEntityKey]visibleMembership)
	s.deliveryMetrics.initialDynamicEntities.Add(
		uint64(
			len(copies.Players) +
				len(copies.Monsters) +
				len(copies.LootContainers),
		),
	)
	for _, player := range copies.Players {
		s.seedVisibleEntityLocked(route, spatialCopyFromPlayer(player))
	}
	for _, monster := range copies.Monsters {
		s.seedVisibleEntityLocked(route, spatialCopyFromMonster(monster))
	}
	for _, container := range copies.LootContainers {
		s.seedVisibleEntityLocked(route, spatialCopyFromLoot(container))
	}
	return nil
}

func (s *Server) seedVisibleEntityLocked(
	route viewerKey,
	entity world.SpatialEntityCopy,
) {
	key := visibleKeyForSpatial(entity)
	if key.ID == "" {
		return
	}
	routeKey := routeEntityKey{Route: route, Entity: key}
	cycle := s.visibilityCycles[routeKey] + 1
	s.visibilityCycles[routeKey] = cycle
	viewer := s.viewers[route]
	s.memberships[route][key] = visibleMembership{
		Cycle:                     cycle,
		Phase:                     membershipEstablished,
		EntityRevision:            entity.Revision,
		EvaluatedAtCameraRevision: viewer.CameraRevision,
	}
	if s.holders[key] == nil {
		s.holders[key] = make(map[viewerKey]struct{})
	}
	s.holders[key][route] = struct{}{}
	s.audienceWatermarks[key] = audienceRevisionWatermark{
		Revision: entity.Revision,
		Position: entity.Position,
	}
}

func spatialCopyFromPlayer(player world.RuntimePlayer) world.SpatialEntityCopy {
	detached := player
	return world.SpatialEntityCopy{
		Kind:     world.SpatialEntityPlayer,
		ID:       player.PlayerID,
		ZoneID:   player.ZoneID,
		Position: player.Position,
		Revision: player.ReplicationVersion.Revision,
		Player:   &detached,
	}
}

func spatialCopyFromMonster(monster world.RuntimeMonster) world.SpatialEntityCopy {
	detached := monster
	return world.SpatialEntityCopy{
		Kind:       world.SpatialEntityMonster,
		ID:         monster.MonsterID,
		ZoneID:     monster.ZoneID,
		Position:   monster.Position,
		BodyRadius: monster.BodyRadius,
		Revision:   monster.ReplicationVersion.Revision,
		Monster:    &detached,
	}
}

func spatialCopyFromLoot(container world.LootContainer) world.SpatialEntityCopy {
	detached := container
	return world.SpatialEntityCopy{
		Kind:     world.SpatialEntityLoot,
		ID:       container.ContainerID,
		ZoneID:   container.ZoneID,
		Position: container.Position,
		Revision: container.ReplicationVersion.Revision,
		Loot:     &detached,
	}
}

func visibleKeyForSpatial(entity world.SpatialEntityCopy) visibleEntityKey {
	kind := deliveryEntityKind("")
	switch entity.Kind {
	case world.SpatialEntityPlayer:
		kind = deliveryPublicPlayer
	case world.SpatialEntityMonster:
		kind = deliveryMonster
	case world.SpatialEntityLoot:
		kind = deliveryLoot
	}
	return visibleEntityKey{
		ZoneID: entity.ZoneID,
		Kind:   kind,
		ID:     entity.ID,
	}
}

func spatialKindForVisible(kind deliveryEntityKind) world.SpatialEntityKind {
	switch kind {
	case deliveryPublicPlayer:
		return world.SpatialEntityPlayer
	case deliveryMonster:
		return world.SpatialEntityMonster
	case deliveryLoot:
		return world.SpatialEntityLoot
	default:
		return 0
	}
}

func (s *Server) unregisterInterestRoute(route viewerKey) {
	if route.Client == nil || route.RouteGeneration == 0 {
		return
	}
	var sequences []*visibilitySequence
	s.interestMu.Lock()
	viewer := s.viewers[route]
	if viewer != nil {
		if grid := s.viewerGrids[viewer.ZoneID]; grid != nil {
			grid.Remove(route)
		}
	}
	for key := range s.memberships[route] {
		delete(s.holders[key], route)
		if len(s.holders[key]) == 0 {
			delete(s.holders, key)
		}
	}
	delete(s.memberships, route)
	delete(s.viewers, route)
	for key, sequence := range s.visibilitySequences {
		if key.Route == route {
			sequences = append(sequences, sequence)
			delete(s.visibilitySequences, key)
		}
	}
	for key := range s.visibilityCycles {
		if key.Route == route {
			delete(s.visibilityCycles, key)
		}
	}
	s.interestMu.Unlock()
	for _, sequence := range sequences {
		sequence.cancel()
	}
}

func (s *Server) unregisterAllInterestRoutes(client *Client) {
	s.interestMu.Lock()
	routes := make([]viewerKey, 0)
	for route := range s.viewers {
		if route.Client == client {
			routes = append(routes, route)
		}
	}
	s.interestMu.Unlock()
	for _, route := range routes {
		s.unregisterInterestRoute(route)
	}
}

func (s *Server) reconcileViewerAlreadyHeld(
	client *Client,
	player world.RuntimePlayer,
) {
	if !world.IsOnlinePlayerZone(player.ZoneID) {
		return
	}
	s.deliveryMetrics.viewerReconciliations.Add(1)
	route, ok := s.currentViewerRoute(client)
	if !ok {
		s.deliveryMetrics.staleRouteRejections.Add(1)
		return
	}
	current, exists := s.State.CurrentSpatialEntity(
		player.ZoneID,
		world.SpatialEntityPlayer,
		player.PlayerID,
	)
	if !exists ||
		current.Revision != player.ReplicationVersion.Revision ||
		current.Position != player.Position {
		s.deliveryMetrics.staleCameraRejections.Add(1)
		return
	}
	center, err := cameraCenterForPlayer(
		player.Position,
		s.State.GameplayMapForZone(player.ZoneID),
		s.interestConfig,
	)
	if err != nil {
		s.terminalizeClientRoute(client, err)
		return
	}

	s.interestMu.Lock()
	currentKeys := make([]visibleEntityKey, 0, len(s.memberships[route]))
	for key := range s.memberships[route] {
		currentKeys = append(currentKeys, key)
	}
	s.interestMu.Unlock()
	entities, err := s.State.SpatialEntitiesInRadius(
		player.ZoneID,
		world.Position{X: center.X, Y: center.Y},
		s.interestConfig.VisibilityExitTiles,
		world.SpatialEntityPlayer,
		world.SpatialEntityMonster,
		world.SpatialEntityLoot,
	)
	if err != nil {
		s.terminalizeClientRoute(client, err)
		return
	}
	byKey := make(map[visibleEntityKey]world.SpatialEntityCopy)
	for _, entity := range entities {
		byKey[visibleKeyForSpatial(entity)] = entity
	}
	for _, key := range currentKeys {
		if _, exists := byKey[key]; exists {
			continue
		}
		if entity, found := s.State.CurrentSpatialEntity(
			key.ZoneID,
			spatialKindForVisible(key.Kind),
			key.ID,
		); found {
			byKey[key] = entity
		}
	}

	permits := make([]visibilityAdmissionPermit, 0)
	targets := make([]string, 0)
	s.interestMu.Lock()
	viewer := s.viewers[route]
	if viewer == nil ||
		viewer.ZoneID != player.ZoneID {
		s.deliveryMetrics.staleRouteRejections.Add(1)
		s.interestMu.Unlock()
		return
	}
	if player.ReplicationVersion.Revision < viewer.CameraRevision {
		s.deliveryMetrics.staleCameraRejections.Add(1)
		s.interestMu.Unlock()
		return
	}
	viewer.Center = center
	viewer.CameraRevision = player.ReplicationVersion.Revision
	if grid := s.viewerGrids[player.ZoneID]; grid != nil {
		if err := grid.Upsert(route, spatial.Point(center)); err != nil {
			s.interestMu.Unlock()
			s.terminalizeClientRoute(client, err)
			return
		}
	}
	keys := make([]visibleEntityKey, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sortVisibleKeys(keys)
	for _, key := range keys {
		entity := byKey[key]
		if key.Kind == deliveryPublicPlayer && key.ID == player.PlayerID {
			continue
		}
		if watermark := s.audienceWatermarks[key]; watermark.Revision > entity.Revision ||
			(watermark.Removed && watermark.Revision >= entity.Revision) {
			continue
		} else if watermark.Revision == entity.Revision &&
			watermark.Revision != 0 &&
			watermark.Position != entity.Position {
			continue
		} else if entity.Revision > watermark.Revision {
			s.audienceWatermarks[key] = audienceRevisionWatermark{
				Revision: entity.Revision,
				Position: entity.Position,
			}
		}
		added, clearTarget := s.planVisibilityLocked(
			route,
			entity,
			false,
		)
		permits = append(permits, added...)
		if clearTarget {
			targets = append(targets, key.ID)
		}
	}
	s.interestMu.Unlock()
	s.deliverVisibilityPermits(permits)
	for _, monsterID := range targets {
		s.State.ClearPlayerTargetIfMatches(player.PlayerID, monsterID)
	}
}

func (s *Server) reconcileEntityUpsertAlreadyHeld(
	entity world.SpatialEntityCopy,
) {
	key := visibleKeyForSpatial(entity)
	if key.ID == "" || !world.IsOnlinePlayerZone(key.ZoneID) {
		return
	}
	s.deliveryMetrics.entityReconciliations.Add(1)
	current, exists := s.State.CurrentSpatialEntity(
		entity.ZoneID,
		entity.Kind,
		entity.ID,
	)
	if !exists ||
		current.Revision != entity.Revision ||
		current.Position != entity.Position {
		s.deliveryMetrics.staleEntityRejections.Add(1)
		return
	}
	baselineRecipients := s.zoneRouteRecipientCount(
		entity.ZoneID,
		publicPlayerExclusion(entity),
	)
	baselineBytes, hasBaselineBytes := s.logicalBytesForInterestMessage(
		visibilityMessage(entity, false),
		deliveryIntentDefault,
	)

	s.interestMu.Lock()
	watermark := s.audienceWatermarks[key]
	if entity.Revision < watermark.Revision ||
		(watermark.Removed && entity.Revision <= watermark.Revision) {
		s.deliveryMetrics.staleEntityRejections.Add(1)
		s.interestMu.Unlock()
		return
	}
	if entity.Revision == watermark.Revision &&
		watermark.Revision != 0 &&
		watermark.Position != entity.Position {
		s.interestMu.Unlock()
		s.terminalizeHolders(key, ErrConflictingEntityRevision)
		return
	}
	s.audienceWatermarks[key] = audienceRevisionWatermark{
		Revision: entity.Revision,
		Position: entity.Position,
	}
	routes := make(map[viewerKey]struct{})
	for route := range s.holders[key] {
		routes[route] = struct{}{}
	}
	if grid := s.viewerGrids[key.ZoneID]; grid != nil {
		candidates, err := grid.Candidates(
			spatial.Point(entity.Position),
			s.interestConfig.VisibilityExitTiles,
		)
		if err != nil {
			s.interestMu.Unlock()
			s.terminalizeHolders(key, err)
			return
		}
		for _, candidate := range candidates {
			routes[candidate.Key] = struct{}{}
		}
	}
	orderedRoutes := sortedViewerKeys(routes)
	permits := make([]visibilityAdmissionPermit, 0)
	targetCleanups := make([]viewerRecord, 0)
	for _, route := range orderedRoutes {
		viewer := s.viewers[route]
		if viewer == nil ||
			(key.Kind == deliveryPublicPlayer && viewer.PlayerID == key.ID) {
			continue
		}
		added, clearTarget := s.planVisibilityLocked(route, entity, true)
		permits = append(permits, added...)
		if clearTarget {
			targetCleanups = append(targetCleanups, *viewer)
		}
	}
	s.interestMu.Unlock()
	if hasBaselineBytes {
		s.deliveryMetrics.recordZoneWideEstimate(
			baselineRecipients,
			baselineBytes,
		)
	}
	if skipped := baselineRecipients - len(permits); skipped > 0 {
		s.deliveryMetrics.nonvisibleStateSkipped.Add(uint64(skipped))
	}
	s.deliverVisibilityPermits(permits)
	for _, viewer := range targetCleanups {
		s.State.ClearPlayerTargetIfMatches(viewer.PlayerID, key.ID)
	}
}

func (s *Server) planVisibilityLocked(
	route viewerKey,
	entity world.SpatialEntityCopy,
	sendState bool,
) ([]visibilityAdmissionPermit, bool) {
	viewer := s.viewers[route]
	if viewer == nil || viewer.ZoneID != entity.ZoneID {
		return nil, false
	}
	key := visibleKeyForSpatial(entity)
	membership, holds := s.memberships[route][key]
	distancePoint := spatial.Point{X: viewer.Center.X, Y: viewer.Center.Y}
	entityPoint := spatial.Point(entity.Position)
	entryRange := spatial.WithinRadius(
		distancePoint,
		entityPoint,
		s.interestConfig.VisibilityEntryTiles,
	)
	exitRange := spatial.WithinRadius(
		distancePoint,
		entityPoint,
		s.interestConfig.VisibilityExitTiles,
	)
	if holds && membership.Phase == membershipExiting {
		if !entryRange {
			return nil, false
		}
		cycle := s.nextVisibilityCycleLocked(route, key)
		s.memberships[route][key] = visibleMembership{
			Cycle:                     cycle,
			Phase:                     membershipEntering,
			EntityRevision:            entity.Revision,
			EvaluatedAtCameraRevision: viewer.CameraRevision,
		}
		s.deliveryMetrics.visibilityEntries.Add(1)
		return []visibilityAdmissionPermit{
			s.newVisibilityPermitLocked(
				route,
				key,
				cycle,
				visibilityAdmissionEntry,
				entity.Revision,
				visibilityMessage(entity, true),
				deliveryIntentVisibilityEntry,
				false,
			),
		}, false
	}
	if holds {
		if exitRange {
			s.deliveryMetrics.visibilityRetained.Add(1)
			membership.EntityRevision = entity.Revision
			membership.EvaluatedAtCameraRevision = viewer.CameraRevision
			s.memberships[route][key] = membership
			if sendState {
				return []visibilityAdmissionPermit{
					s.newVisibilityPermitLocked(
						route,
						key,
						membership.Cycle,
						visibilityAdmissionState,
						entity.Revision,
						visibilityMessage(entity, false),
						deliveryIntentDefault,
						false,
					),
				}, false
			}
			return nil, false
		}
		membership.Phase = membershipExiting
		membership.EntityRevision = entity.Revision
		membership.EvaluatedAtCameraRevision = viewer.CameraRevision
		s.memberships[route][key] = membership
		s.deliveryMetrics.visibilityExits.Add(1)
		exitMessage, err := protocol.BuildEntityVisibilityExitMessage(
			protocolKindForVisible(key.Kind),
			key.ID,
			key.ZoneID,
		)
		if err != nil {
			panic(err)
		}
		return []visibilityAdmissionPermit{
			s.newVisibilityPermitLocked(
				route,
				key,
				membership.Cycle,
				visibilityAdmissionExit,
				entity.Revision,
				exitMessage,
				deliveryIntentVisibilityExit,
				true,
			),
		}, key.Kind == deliveryMonster
	}
	if !entryRange {
		return nil, false
	}
	cycle := s.nextVisibilityCycleLocked(route, key)
	s.memberships[route][key] = visibleMembership{
		Cycle:                     cycle,
		Phase:                     membershipEntering,
		EntityRevision:            entity.Revision,
		EvaluatedAtCameraRevision: viewer.CameraRevision,
	}
	if s.holders[key] == nil {
		s.holders[key] = make(map[viewerKey]struct{})
	}
	s.holders[key][route] = struct{}{}
	s.deliveryMetrics.visibilityEntries.Add(1)
	return []visibilityAdmissionPermit{
		s.newVisibilityPermitLocked(
			route,
			key,
			cycle,
			visibilityAdmissionEntry,
			entity.Revision,
			visibilityMessage(entity, true),
			deliveryIntentVisibilityEntry,
			false,
		),
	}, false
}

func (s *Server) reconcileEntityRemovalAlreadyHeld(
	key visibleEntityKey,
	revision world.EntityRevision,
	message any,
) {
	if !world.IsOnlinePlayerZone(key.ZoneID) {
		s.broadcastJSONToZoneAlreadyHeld(key.ZoneID, message)
		return
	}
	baselineRecipients := s.zoneRouteRecipientCount(
		key.ZoneID,
		visiblePublicPlayerExclusion(key),
	)
	baselineBytes, hasBaselineBytes := s.logicalBytesForInterestMessage(
		message,
		deliveryIntentDefault,
	)
	s.interestMu.Lock()
	if watermark := s.audienceWatermarks[key]; revision < watermark.Revision {
		s.deliveryMetrics.staleEntityRejections.Add(1)
		s.interestMu.Unlock()
		return
	}
	s.audienceWatermarks[key] = audienceRevisionWatermark{
		Revision: revision,
		Removed:  true,
	}
	routes := make(map[viewerKey]struct{})
	for route := range s.holders[key] {
		routes[route] = struct{}{}
	}
	permits := make([]visibilityAdmissionPermit, 0, len(routes))
	for _, route := range sortedViewerKeys(routes) {
		membership, ok := s.memberships[route][key]
		if !ok {
			continue
		}
		delete(s.memberships[route], key)
		permits = append(permits, s.newVisibilityPermitLocked(
			route,
			key,
			membership.Cycle,
			visibilityAdmissionRemoval,
			revision,
			message,
			deliveryIntentDefault,
			true,
		))
	}
	delete(s.holders, key)
	s.interestMu.Unlock()
	if hasBaselineBytes {
		s.deliveryMetrics.recordZoneWideEstimate(
			baselineRecipients,
			baselineBytes,
		)
	}
	if skipped := baselineRecipients - len(permits); skipped > 0 {
		s.deliveryMetrics.nonvisibleStateSkipped.Add(uint64(skipped))
	}
	s.deliverVisibilityPermits(permits)
}

func (s *Server) nextVisibilityCycleLocked(
	route viewerKey,
	key visibleEntityKey,
) visibilityCycle {
	routeKey := routeEntityKey{Route: route, Entity: key}
	next := s.visibilityCycles[routeKey] + 1
	if next == 0 {
		panic("visibility cycle exhausted")
	}
	s.visibilityCycles[routeKey] = next
	return next
}

func (s *Server) newVisibilityPermitLocked(
	route viewerKey,
	key visibleEntityKey,
	cycle visibilityCycle,
	kind visibilityAdmissionKind,
	revision world.EntityRevision,
	message any,
	intent deliveryIntent,
	purge bool,
) visibilityAdmissionPermit {
	routeKey := routeEntityKey{Route: route, Entity: key}
	sequence := s.visibilitySequences[routeKey]
	if sequence == nil {
		sequence = newVisibilitySequence()
		s.visibilitySequences[routeKey] = sequence
	}
	ticket := sequence.allocate()
	if ticket == 0 {
		panic("visibility ticket allocation failed")
	}
	s.deliveryMetrics.visibilityTicketsCreated.Add(1)
	return visibilityAdmissionPermit{
		Key:            key,
		Route:          route,
		Cycle:          cycle,
		Ticket:         ticket,
		Kind:           kind,
		Revision:       revision,
		FirstPendingAt: time.Now(),
		Message:        message,
		Intent:         intent,
		Purge:          purge,
		Sequence:       sequence,
	}
}

func visibilityMessage(entity world.SpatialEntityCopy, entry bool) any {
	switch entity.Kind {
	case world.SpatialEntityPlayer:
		if entry {
			return protocol.BuildPlayerJoinedMessage(entity.Player)
		}
		return protocol.BuildPublicPlayerStateMessage(*entity.Player)
	case world.SpatialEntityMonster:
		return protocol.BuildAuthoritativeMonsterStateMessage(
			[]world.RuntimeMonster{*entity.Monster},
		)
	case world.SpatialEntityLoot:
		if entry {
			return protocol.BuildLootContainerSpawnedMessage(entity.Loot)
		}
		return protocol.BuildLootContainerUpdatedMessage(entity.Loot)
	default:
		panic("unsupported visibility entity kind")
	}
}

func protocolKindForVisible(
	kind deliveryEntityKind,
) protocol.VisibilityEntityKind {
	switch kind {
	case deliveryPublicPlayer:
		return protocol.VisibilityEntityPlayer
	case deliveryMonster:
		return protocol.VisibilityEntityMonster
	case deliveryLoot:
		return protocol.VisibilityEntityLoot
	default:
		return ""
	}
}

func (s *Server) deliverVisibilityPermits(
	permits []visibilityAdmissionPermit,
) {
	for index := range permits {
		s.deliverVisibilityPermit(permits[index])
	}
}

func (s *Server) deliverVisibilityPermit(
	permit visibilityAdmissionPermit,
) {
	prepared, err := prepareDelivery(
		permit.Message,
		permit.Intent,
		s.deliveryConfig,
	)
	if err != nil {
		permit.Sequence.complete(permit.Ticket)
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		s.terminalizeClientRoute(permit.Route.Client, err)
		return
	}
	recipient, ok := s.visibilityRecipient(permit.Route)
	if !ok {
		permit.Sequence.cancel()
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		return
	}
	candidates, err := deliveryCandidatesForRoute(
		prepared,
		recipient.route,
		permit.FirstPendingAt,
	)
	if err != nil || len(candidates) != 1 {
		permit.Sequence.complete(permit.Ticket)
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		s.terminalizeClientRoute(
			permit.Route.Client,
			errors.Join(errInterestInvariant, err),
		)
		return
	}
	candidate := candidates[0]
	candidate.Reservation, err = s.reserveVisibilityDelivery(
		permit.Route.Client,
		candidate.Class,
		candidate.Projection.LogicalBytes,
		permit.FirstPendingAt,
	)
	if err != nil {
		permit.Sequence.complete(permit.Ticket)
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		s.terminalizeDeliveryAdmission(permit.Route.Client, err)
		return
	}
	if err := permit.Sequence.wait(
		permit.Ticket,
		s.deliveryMetrics.visibilityWaitStarted,
		s.deliveryMetrics.visibilityWaitFinished,
	); err != nil {
		candidate.Reservation.Release()
		permit.Sequence.complete(permit.Ticket)
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		return
	}
	recipient, ok = s.visibilityRecipient(permit.Route)
	if !ok {
		candidate.Reservation.Release()
		permit.Sequence.complete(permit.Ticket)
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		return
	}
	var (
		admissionResult admissionResult
		admissionErr    error
	)
	if permit.Purge {
		var purged purgeResult
		admissionResult, purged, admissionErr = recipient.target.TryAdmitVisibilityTransition(
			candidate,
			candidate.Key,
		)
		s.deliveryMetrics.visibilityPurgedEntries.Add(
			uint64(purged.Entries),
		)
		s.deliveryMetrics.visibilityPurgedBytes.Add(uint64(purged.Bytes))
	} else {
		admissionResult, admissionErr = recipient.target.TryAdmit(candidate)
	}
	permit.Sequence.complete(permit.Ticket)
	if admissionErr != nil {
		s.deliveryMetrics.visibilityTicketsCanceled.Add(1)
		s.terminalizeDeliveryAdmission(permit.Route.Client, admissionErr)
		return
	}
	if admissionResult.Disposition == admissionCovered {
		s.deliveryMetrics.visibilityTicketsCovered.Add(1)
	}
	s.deliveryMetrics.visibilityTicketsAdmitted.Add(1)
	s.deliveryMetrics.recordInterestEstimate(
		candidate.Projection.LogicalBytes,
	)
	s.completeVisibilityMembership(permit)
}

func (s *Server) reserveVisibilityDelivery(
	client *Client,
	class deliveryClass,
	logicalBytes int,
	firstPendingAt time.Time,
) (*deliveryReservation, error) {
	maxPressureAttempts := len(s.registeredClientsSnapshot())*2 + 2
	for pressureAttempts := 0; ; pressureAttempts++ {
		reservation, err := client.reserveDelivery(
			class,
			1,
			logicalBytes,
			firstPendingAt,
		)
		if !isGlobalDeliveryLimit(err) {
			return reservation, err
		}
		if pressureAttempts >= maxPressureAttempts ||
			!s.relieveGlobalDeliveryPressure() {
			return nil, err
		}
	}
}

func (s *Server) completeVisibilityMembership(
	permit visibilityAdmissionPermit,
) {
	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	membership, ok := s.memberships[permit.Route][permit.Key]
	if !ok || membership.Cycle != permit.Cycle {
		return
	}
	switch permit.Kind {
	case visibilityAdmissionEntry:
		if membership.Phase == membershipEntering {
			membership.Phase = membershipEstablished
			s.memberships[permit.Route][permit.Key] = membership
		}
	case visibilityAdmissionExit:
		if membership.Phase == membershipExiting {
			delete(s.memberships[permit.Route], permit.Key)
			delete(s.holders[permit.Key], permit.Route)
			if len(s.holders[permit.Key]) == 0 {
				delete(s.holders, permit.Key)
			}
		}
	}
}

func (s *Server) visibilityRecipient(
	route viewerKey,
) (semanticDeliveryRecipient, bool) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	client := route.Client
	if client == nil ||
		client.routeGeneration != route.RouteGeneration ||
		client.routeZoneID == "" {
		return semanticDeliveryRecipient{}, false
	}
	var target *outbox
	switch client.routeState {
	case clientRouteActive:
		target = client.outbox
	case clientRouteBootstrapping:
		target = client.bootstrapOutbox
	default:
		return semanticDeliveryRecipient{}, false
	}
	if target == nil {
		return semanticDeliveryRecipient{}, false
	}
	return semanticDeliveryRecipient{
		client: client,
		target: target,
		route: deliveryRouteContext{
			state:      client.routeState,
			generation: client.routeGeneration,
			zoneID:     client.routeZoneID,
			playerID:   client.PlayerID,
		},
	}, true
}

func (s *Server) currentViewerRoute(
	client *Client,
) (viewerKey, bool) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	if client == nil ||
		client.routeGeneration == 0 ||
		(client.routeState != clientRouteActive &&
			client.routeState != clientRouteBootstrapping) {
		return viewerKey{}, false
	}
	return viewerKey{
		Client:          client,
		RouteGeneration: client.routeGeneration,
	}, true
}

func (s *Server) visibleToClient(
	client *Client,
	kind deliveryEntityKind,
	entityID string,
) bool {
	route, ok := s.currentViewerRoute(client)
	if !ok {
		return false
	}
	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	viewer := s.viewers[route]
	if viewer == nil {
		return false
	}
	membership, ok := s.memberships[route][visibleEntityKey{
		ZoneID: viewer.ZoneID,
		Kind:   kind,
		ID:     entityID,
	}]
	return ok && membership.Phase == membershipEstablished
}

func (s *Server) terminalizeHolders(
	key visibleEntityKey,
	cause error,
) {
	s.interestMu.Lock()
	clients := make([]*Client, 0, len(s.holders[key]))
	for route := range s.holders[key] {
		clients = append(clients, route.Client)
	}
	s.interestMu.Unlock()
	for _, client := range clients {
		s.terminalizeClientRoute(client, cause)
	}
}

func (s *Server) publishAnchoredPresentationAlreadyHeld(
	zoneID string,
	message any,
	anchors []world.Position,
) {
	baselineRecipients := s.zoneRouteRecipientCount(zoneID, "")
	logicalBytes, hasLogicalBytes := s.logicalBytesForInterestMessage(
		message,
		deliveryIntentDefault,
	)
	if hasLogicalBytes {
		s.deliveryMetrics.recordZoneWideEstimate(
			baselineRecipients,
			logicalBytes,
		)
	}
	routes := make(map[viewerKey]struct{})
	s.interestMu.Lock()
	grid := s.viewerGrids[zoneID]
	for _, anchor := range anchors {
		if grid == nil {
			break
		}
		candidates, err := grid.Candidates(
			spatial.Point(anchor),
			s.interestConfig.PresentationTiles,
		)
		if err != nil {
			continue
		}
		for _, candidate := range candidates {
			s.deliveryMetrics.presentationCandidates.Add(1)
			viewer := s.viewers[candidate.Key]
			if viewer != nil && spatial.WithinRadius(
				spatial.Point(anchor),
				spatial.Point(viewer.Center),
				s.interestConfig.PresentationTiles,
			) {
				routes[candidate.Key] = struct{}{}
			}
		}
	}
	s.interestMu.Unlock()
	s.deliveryMetrics.presentationRecipients.Add(uint64(len(routes)))
	if hasLogicalBytes {
		for range routes {
			s.deliveryMetrics.recordInterestEstimate(logicalBytes)
		}
	}
	s.publishGameplayJSONAlreadyHeld(
		message,
		deliveryIntentDefault,
		"anchored presentation",
		func(client *Client) bool {
			_, ok := routes[viewerKey{
				Client:          client,
				RouteGeneration: client.routeGeneration,
			}]
			return ok
		},
	)
}

func (s *Server) zoneRouteRecipientCount(
	zoneID string,
	excludedPlayerID string,
) int {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	count := 0
	for client := range s.clients {
		if client.routeZoneID != zoneID ||
			(client.routeState != clientRouteActive &&
				client.routeState != clientRouteBootstrapping) ||
			(excludedPlayerID != "" &&
				client.PlayerID == excludedPlayerID) {
			continue
		}
		count++
	}
	return count
}

func (s *Server) logicalBytesForInterestMessage(
	message any,
	intent deliveryIntent,
) (int, bool) {
	prepared, err := prepareDelivery(message, intent, s.deliveryConfig)
	if err != nil {
		return 0, false
	}
	total := 0
	for _, projection := range prepared.Projections {
		total += projection.LogicalBytes
	}
	return total, true
}

func publicPlayerExclusion(entity world.SpatialEntityCopy) string {
	if entity.Kind == world.SpatialEntityPlayer {
		return entity.ID
	}
	return ""
}

func visiblePublicPlayerExclusion(key visibleEntityKey) string {
	if key.Kind == deliveryPublicPlayer {
		return key.ID
	}
	return ""
}

func (s *Server) hasInterestViewers(zoneID string) bool {
	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	for _, viewer := range s.viewers {
		if viewer.ZoneID == zoneID {
			return true
		}
	}
	return false
}

func (s *Server) interestCoverageComplete(zoneID string) bool {
	s.clientsMu.RLock()
	routes := make([]viewerKey, 0)
	for client := range s.clients {
		if client.routeZoneID != zoneID ||
			(client.routeState != clientRouteActive &&
				client.routeState != clientRouteBootstrapping) {
			continue
		}
		routes = append(routes, viewerKey{
			Client:          client,
			RouteGeneration: client.routeGeneration,
		})
	}
	s.clientsMu.RUnlock()
	if len(routes) == 0 {
		return false
	}
	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	for _, route := range routes {
		if s.viewers[route] == nil {
			return false
		}
	}
	return true
}

func (s *Server) clientUsesInterest(client *Client) bool {
	route, ok := s.currentViewerRoute(client)
	if !ok {
		return false
	}
	s.interestMu.Lock()
	defer s.interestMu.Unlock()
	return s.viewers[route] != nil
}

func presentationAnchors(message any) ([]world.Position, bool) {
	switch typed := message.(type) {
	case protocol.AttackResultMessage:
		return []world.Position{
			typed.Payload.AttackerPosition,
			typed.Payload.TargetPosition,
		}, true
	case protocol.MonsterAttackResultMessage:
		return []world.Position{
			typed.Payload.MonsterPosition,
			typed.Payload.PlayerPosition,
		}, true
	case protocol.SpellResultMessage:
		return []world.Position{
			typed.Payload.SourcePosition,
			typed.Payload.TargetPosition,
		}, true
	case protocol.HealingAppliedMessage:
		return []world.Position{typed.Payload.PlayerPosition}, true
	default:
		return nil, false
	}
}

func sortVisibleKeys(keys []visibleEntityKey) {
	sort.Slice(keys, func(left, right int) bool {
		if keys[left].ZoneID != keys[right].ZoneID {
			return keys[left].ZoneID < keys[right].ZoneID
		}
		if keys[left].Kind != keys[right].Kind {
			return keys[left].Kind < keys[right].Kind
		}
		return keys[left].ID < keys[right].ID
	})
}

func sortedViewerKeys(values map[viewerKey]struct{}) []viewerKey {
	result := make([]viewerKey, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Slice(result, func(left, right int) bool {
		leftRegistration := result[left].Client.deliveryRegistration
		rightRegistration := result[right].Client.deliveryRegistration
		if leftRegistration != rightRegistration {
			return leftRegistration < rightRegistration
		}
		return result[left].RouteGeneration <
			result[right].RouteGeneration
	})
	return result
}
