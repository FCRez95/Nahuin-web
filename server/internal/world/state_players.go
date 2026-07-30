package world

import (
	"fmt"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/questflow"
)

const (
	PlayerPositionCorrectionBlockedTerrain   = "blocked_terrain"
	PlayerPositionCorrectionMonsterCollision = "monster_collision"
	PlayerPositionCorrectionNPCCollision     = "npc_collision"
	PlayerPositionCorrectionPlayerCollision  = "player_collision"
	PlayerPositionCorrectionMovementTooFast  = "movement_too_fast"
	PlayerPositionCorrectionPlayerDead       = "player_dead"
)

const (
	playerMovementSpeedTolerance         = 1.5
	playerMovementSpeedGraceSeconds      = 0.1
	playerMovementMinimumAllowedDistance = 0.1
	playerCollisionSeparationEpsilon     = 0.001
	RunningDistancePerAward              = 100.0
	MaxCharacterCoins                    = 2_147_483_647
)

type PlayerPositionValidationOptions struct {
	ValidateSpeed bool
}

type PlayerPositionUpdateResult struct {
	PlayerFound           bool
	Accepted              bool
	CorrectedPosition     Position
	Reason                string
	Player                RuntimePlayer
	RealtimeFacts         PlayerRealtimeFacts
	QuestApplications     []questflow.EventApplication
	QuestProgressionError error
	PrivateRefresh        bool
	SkillLevelChange      *character.SkillLevelChange
}

type PlayerZoneTransitionResult struct {
	PlayerFound    bool
	Accepted       bool
	Reason         string
	PreviousZoneID string
	Player         RuntimePlayer
	Departure      EntityTombstone
}

type SpellCreationStartResult struct {
	PlayerFound       bool
	CooldownActive    bool
	MutationTimeUnix  int64
	ZoneID            string
	RealtimeFacts     PlayerRealtimeFacts
	HasRealtimeFacts  bool
	CharacterMagic    magic.CharacterMagicState
	MagicLevel        int
	ManaSpent         int
	NextSpellCastUnix int64
}

type SpellCreationFailureResult struct {
	PlayerFound      bool
	MutationTimeUnix int64
	ZoneID           string
	RealtimeFacts    PlayerRealtimeFacts
	HasRealtimeFacts bool
	PublishPublic    bool
	AppliedDamage    int
	PlayerKilled     bool
}

type SpellCreationSuccessResult struct {
	PlayerFound       bool
	NextSpellCastUnix int64
}

type RuntimePlayer struct {
	PlayerID                  string                    `json:"playerId"`
	Name                      string                    `json:"name"`
	CharacterLevel            character.Progress        `json:"characterLevel"`
	ZoneID                    string                    `json:"zoneId"`
	Position                  Position                  `json:"position"`
	CurrentHP                 int                       `json:"currentHp"`
	CurrentMana               int                       `json:"currentMana"`
	Stats                     character.PlayerStats     `json:"stats"`
	Equipment                 content.PlayerEquipment   `json:"equipment"`
	Inventory                 []character.InventoryItem `json:"inventory"`
	Coins                     int                       `json:"-"`
	LastAttackUnix            int64                     `json:"-"`
	LastOffHandAttackUnix     int64                     `json:"-"`
	NextSpellCastUnix         int64                     `json:"-"`
	LastPositionUnix          int64                     `json:"-"`
	SelectedTargetID          string                    `json:"-"`
	Magic                     magic.CharacterMagicState `json:"-"`
	MagicSpecializationPoints int                       `json:"-"`
	RunningDistanceRemainder  float64                   `json:"-"`
	IsFirstLogin              bool                      `json:"-"`
	PreparedSpell             *magic.PreparedSpell      `json:"-"`
	ActiveEffects             []PlayerStatusEffect      `json:"activeEffects,omitempty"`
	Quests                    []character.QuestProgress `json:"-"`
	ReplicationVersion        EntityVersion             `json:"-"`
	persistenceRevision       int64
	persistedRevision         int64
	persistenceDirtySince     time.Time
}

func (s *State) ValidatePlayerWorldPlacement(player *RuntimePlayer) error {
	if player == nil {
		return fmt.Errorf("runtime player is missing")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	gameplayMap := s.gameplayMapForZoneLocked(player.ZoneID)
	if gameplayMap == nil {
		return fmt.Errorf("runtime player zone %q is not installed", player.ZoneID)
	}
	if !gameplayMap.IsWalkablePosition(player.Position, playerBodyRadius) {
		return fmt.Errorf(
			"runtime player position %+v is blocked in zone %q",
			player.Position,
			player.ZoneID,
		)
	}
	return nil
}

func BuildDevPlayer() *RuntimePlayer {
	characterLevel := character.NewProgress(2, character.ExperienceToNextCharacterLevel(1))
	stats := character.NewDefaultPlayerStats()
	stats.Skills.AxeFighting = character.NewProgressPointer(15, character.ExperienceToNextSkillLevel(15))

	return &RuntimePlayer{
		PlayerID:       "player_1",
		Name:           "TestPlayer",
		CharacterLevel: characterLevel,
		ZoneID:         "zone_1",
		Position:       Position{X: 23, Y: 23},
		CurrentHP:      stats.MaxHP - 20,
		CurrentMana:    stats.MaxMana,
		Stats:          stats,
		Equipment:      content.NewStarterEquipment(),
		Magic:          magic.NewBootstrapCharacterMagic(),
	}
}

func (s *State) AddOrUpdatePlayer(player *RuntimePlayer) {
	if player == nil || player.PlayerID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.EnsureEntityRevisionAvailableLocked()
	s.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		Players: []*RuntimePlayer{player},
	})
	s.Players[player.PlayerID] = player
}

func (s *State) SetPlayerPositionBaseline(playerID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return false
	}
	player.LastPositionUnix = now.UnixMilli()
	return true
}

func (s *State) MovePlayerToZone(
	playerID string,
	expectedZoneID string,
	nextZoneID string,
	position Position,
) PlayerZoneTransitionResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return PlayerZoneTransitionResult{}
	}

	result := PlayerZoneTransitionResult{
		PlayerFound:    true,
		PreviousZoneID: player.ZoneID,
	}

	if expectedZoneID != "" && player.ZoneID != expectedZoneID {
		result.Reason = "wrong_zone"
		return result
	}

	gameplayMap := s.GameplayMaps[nextZoneID]
	if gameplayMap == nil {
		result.Reason = "zone_not_found"
		return result
	}

	if !gameplayMap.IsWalkablePosition(position, playerBodyRadius) {
		result.Reason = "blocked_spawn"
		return result
	}
	if isPositionOverlappingNPC(nextZoneID, position, playerBodyRadius, s.NPCs) {
		result.Reason = PlayerPositionCorrectionNPCCollision
		return result
	}

	durableChanged := player.ZoneID != nextZoneID || player.Position != position
	if durableChanged {
		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		s.EnsureEntityRevisionAvailableLocked()
	}
	player.ZoneID = nextZoneID
	player.Position = position
	player.SelectedTargetID = ""
	player.LastPositionUnix = time.Now().UnixMilli()
	if durableChanged {
		s.AdvancePlayerPersistenceRevisionLocked(player)
		commit := s.CommitEntityPublicationGroupLocked(time.Now(), EntityPublicationMutation{
			Entities: EntityMutationSet{
				Players: []*RuntimePlayer{player},
			},
			Removals: []EntityRemovalIntent{{
				Kind:     SpatialEntityPlayer,
				EntityID: player.PlayerID,
				ZoneID:   result.PreviousZoneID,
			}},
		})
		result.Departure = commit.Tombstones[0]
	}

	result.Accepted = true
	result.Player = copyRuntimePlayer(player)
	return result
}

func (s *State) RemovePlayer(playerID string) (RuntimePlayer, EntityTombstone, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return RuntimePlayer{}, EntityTombstone{}, false
	}

	s.EnsureEntityRevisionAvailableLocked()
	commit := s.CommitEntityRemovalLocked(time.Now(), []EntityRemovalIntent{{
		Kind:     SpatialEntityPlayer,
		EntityID: player.PlayerID,
		ZoneID:   player.ZoneID,
	}})
	playerCopy := copyRuntimePlayer(player)

	delete(s.Players, playerID)
	return playerCopy, commit.Tombstones[0], true
}

func (s *State) UpdatePlayerPosition(
	playerID string,
	position Position,
	options PlayerPositionValidationOptions,
	registry *content.Registry,
) PlayerPositionUpdateResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return PlayerPositionUpdateResult{}
	}

	now := time.Now().UnixMilli()
	result := PlayerPositionUpdateResult{
		PlayerFound:       true,
		CorrectedPosition: player.Position,
	}

	if player.CurrentHP <= 0 {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionPlayerDead
		return result
	}

	gameplayMap := s.gameplayMapForZoneLocked(player.ZoneID)
	if gameplayMap == nil ||
		!gameplayMap.IsWalkablePosition(position, playerBodyRadius) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionBlockedTerrain
		return result
	}

	candidatePlayers, candidateMonsters, candidateNPCs :=
		s.spatialCollisionCandidatesLocked(
			player.ZoneID,
			position,
			playerBodyRadius,
		)
	if isPlayerMovementBlockedByMonster(
		player.ZoneID,
		player.Position,
		position,
		playerBodyRadius,
		candidateMonsters,
	) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionMonsterCollision
		return result
	}

	if isMovementBlockedByNPC(
		player.ZoneID,
		player.Position,
		position,
		playerBodyRadius,
		candidateNPCs,
	) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionNPCCollision
		return result
	}

	if IsOnlinePlayerZone(player.ZoneID) &&
		isPlayerMovementBlockedByOtherPlayer(
			player.ZoneID,
			playerID,
			player.Position,
			position,
			playerBodyRadius,
			candidatePlayers,
		) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionPlayerCollision
		return result
	}

	var items *content.ItemRegistry
	if registry != nil {
		items = registry.Items()
	}
	if options.ValidateSpeed && !canPlayerMoveAtRequestedSpeed(player, position, now, items) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionMovementTooFast
		return result
	}

	distance := DistanceBetween(player.Position, position)
	if distance > 0 {
		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		s.EnsureEntityRevisionAvailableLocked()
	}
	player.Position = position
	player.LastPositionUnix = now

	var skillLevelChange *character.SkillLevelChange
	runningXPAwarded := false
	if character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDRunning) {
		totalDistance := player.RunningDistanceRemainder + distance
		awards := int(totalDistance / RunningDistancePerAward)
		runningXPAwarded = awards > 0
		player.RunningDistanceRemainder = totalDistance - float64(awards)*RunningDistancePerAward
		for range awards {
			if change := character.AwardRunningXP(&player.Stats.Skills); change != nil {
				skillLevelChange = change
			}
		}
	} else {
		player.RunningDistanceRemainder = 0
	}

	var applications []questflow.EventApplication
	var progressionError error
	if distance > 0 && len(player.Quests) > 0 {
		candidate, changed, err := questflow.ApplyActionFacts(
			registry,
			player.Quests,
			[]questflow.ActionFact{{Type: questflow.ActionFactDistanceTraveled, Distance: distance}},
		)
		if err != nil {
			progressionError = fmt.Errorf("apply movement quest facts: %w", err)
		} else {
			player.Quests = candidate
			applications = changed
		}
	}
	if distance > 0 {
		s.AdvancePlayerPersistenceRevisionLocked(player)
		s.CommitEntityMutationLocked(time.UnixMilli(now), EntityMutationSet{
			Players: []*RuntimePlayer{player},
		})
	}

	result.Accepted = true
	result.CorrectedPosition = position
	result.Player = copyRuntimePlayer(player)
	result.RealtimeFacts = PlayerRealtimeFactsAt(
		result.Player,
		items,
		result.Player.ReplicationVersion.ChangedAtUnix,
	)
	result.QuestApplications = applications
	result.QuestProgressionError = progressionError
	result.PrivateRefresh = runningXPAwarded || len(applications) > 0
	result.SkillLevelChange = skillLevelChange
	return result
}

func canPlayerMoveAtRequestedSpeed(
	player *RuntimePlayer,
	position Position,
	now int64,
	items *content.ItemRegistry,
) bool {
	if player == nil || player.LastPositionUnix <= 0 {
		return true
	}

	elapsedSeconds := float64(now-player.LastPositionUnix) / 1000
	if elapsedSeconds < 0 {
		return false
	}

	finalStats := PlayerFinalBattleStats(player, items, now)

	allowedDistance := finalStats.MovementSpeed *
		(elapsedSeconds + playerMovementSpeedGraceSeconds) *
		playerMovementSpeedTolerance
	if allowedDistance < playerMovementMinimumAllowedDistance {
		allowedDistance = playerMovementMinimumAllowedDistance
	}

	return DistanceBetween(player.Position, position) <= allowedDistance
}

func isPlayerMovementBlockedByMonster(
	zoneID string,
	currentPosition Position,
	nextPosition Position,
	playerRadius float64,
	monsters map[string]*RuntimeMonster,
) bool {
	for _, monster := range monsters {
		if monster == nil || monster.CurrentHP <= 0 || monster.State == MonsterStateDead {
			continue
		}

		if monster.ZoneID != zoneID {
			continue
		}

		minDistance := playerRadius + monster.BodyRadius
		nextDistance := DistanceBetween(nextPosition, monster.Position)
		if nextDistance >= minDistance {
			continue
		}

		currentDistance := DistanceBetween(currentPosition, monster.Position)
		if currentDistance < minDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}

		return true
	}

	return false
}

func isPlayerMovementBlockedByOtherPlayer(
	zoneID string,
	movingPlayerID string,
	currentPosition Position,
	nextPosition Position,
	movingPlayerRadius float64,
	players map[string]*RuntimePlayer,
) bool {
	for _, otherPlayer := range players {
		if otherPlayer == nil || otherPlayer.PlayerID == movingPlayerID {
			continue
		}

		if otherPlayer.CurrentHP <= 0 {
			continue
		}

		if otherPlayer.ZoneID != zoneID {
			continue
		}

		minDistance := movingPlayerRadius + playerBodyRadius
		nextDistance := DistanceBetween(nextPosition, otherPlayer.Position)
		if nextDistance >= minDistance {
			continue
		}

		currentDistance := DistanceBetween(currentPosition, otherPlayer.Position)
		if currentDistance < minDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}

		return true
	}

	return false
}

func (s *State) GetPlayer(playerID string) (*RuntimePlayer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player, ok := s.Players[playerID]
	return player, ok
}

func (s *State) PlayerCopy(playerID string) (RuntimePlayer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return RuntimePlayer{}, false
	}

	playerCopy := copyRuntimePlayer(player)

	return playerCopy, true
}

func (s *State) PlayerCopiesInZone(zoneID string, excludedPlayerID string) []RuntimePlayer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	players := make([]RuntimePlayer, 0)
	for _, player := range s.Players {
		if player == nil || player.ZoneID != zoneID || player.PlayerID == excludedPlayerID {
			continue
		}

		players = append(players, copyRuntimePlayer(player))
	}

	return players
}

func copyRuntimePlayer(player *RuntimePlayer) RuntimePlayer {
	playerCopy := *player
	playerCopy.Stats.Skills = copySkills(player.Stats.Skills)
	playerCopy.Quests = make([]character.QuestProgress, len(player.Quests))
	for index, quest := range player.Quests {
		playerCopy.Quests[index] = quest
		playerCopy.Quests[index].Requirements = append([]character.QuestRequirementProgress(nil), quest.Requirements...)
	}
	playerCopy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
	playerCopy.Magic = magic.CopyCharacterMagicState(player.Magic)
	playerCopy.ActiveEffects = append([]PlayerStatusEffect(nil), player.ActiveEffects...)
	return playerCopy
}

func copySkills(skills character.Skills) character.Skills {
	copyProgress := func(progress *character.Progress) *character.Progress {
		if progress == nil {
			return nil
		}
		value := *progress
		return &value
	}
	return character.Skills{
		Running:          copyProgress(skills.Running),
		Dodging:          copyProgress(skills.Dodging),
		Blocking:         copyProgress(skills.Blocking),
		UnarmedCombat:    copyProgress(skills.UnarmedCombat),
		AxeFighting:      copyProgress(skills.AxeFighting),
		SwordFighting:    copyProgress(skills.SwordFighting),
		ClubFighting:     copyProgress(skills.ClubFighting),
		DistanceFighting: copyProgress(skills.DistanceFighting),
		Shield:           copyProgress(skills.Shield),
		Magic:            copyProgress(skills.Magic),
		DualWielding:     copyProgress(skills.DualWielding),
	}
}

func (s *State) PlayerIDsInZone(zoneID string) map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	playerIDs := make(map[string]bool)
	for _, player := range s.Players {
		if player == nil || player.ZoneID != zoneID {
			continue
		}
		playerIDs[player.PlayerID] = true
	}

	return playerIDs
}

func (s *State) PreparePlayerSpell(playerID string, preparedSpell magic.PreparedSpell) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return false
	}

	player.PreparedSpell = &preparedSpell
	return true
}

func (s *State) BeginPlayerSpellCreation(
	playerID string,
	requestedMana int,
	itemRegistries ...*content.ItemRegistry,
) SpellCreationStartResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return SpellCreationStartResult{}
	}

	now := time.Now().UnixMilli()
	if player.NextSpellCastUnix > 0 && now < player.NextSpellCastUnix {
		return SpellCreationStartResult{
			PlayerFound:       true,
			CooldownActive:    true,
			NextSpellCastUnix: player.NextSpellCastUnix,
		}
	}

	manaSpent := requestedMana
	if manaSpent < 0 {
		manaSpent = 0
	}
	if manaSpent > player.CurrentMana {
		manaSpent = player.CurrentMana
	}

	if manaSpent > 0 {
		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		s.EnsureEntityRevisionAvailableLocked()
	}
	player.CurrentMana -= manaSpent
	player.PreparedSpell = nil
	if manaSpent > 0 {
		s.AdvancePlayerPersistenceRevisionLocked(player)
		s.CommitEntityMutationLocked(time.UnixMilli(now), EntityMutationSet{
			Players: []*RuntimePlayer{player},
		})
	}

	characterMagic := magic.CopyCharacterMagicState(player.Magic)
	magicLevel := 0
	if player.Stats.Skills.Magic != nil {
		magicLevel = player.Stats.Skills.Magic.Level
	}

	result := SpellCreationStartResult{
		PlayerFound:       true,
		MutationTimeUnix:  now,
		ZoneID:            player.ZoneID,
		CharacterMagic:    characterMagic,
		MagicLevel:        magicLevel,
		ManaSpent:         manaSpent,
		NextSpellCastUnix: player.NextSpellCastUnix,
	}
	if manaSpent > 0 && len(itemRegistries) > 0 && itemRegistries[0] != nil {
		result.RealtimeFacts = PlayerRealtimeFactsAt(
			*player,
			itemRegistries[0],
			player.ReplicationVersion.ChangedAtUnix,
		)
		result.HasRealtimeFacts = true
	}
	return result
}

func (s *State) FailPlayerSpellCreation(
	playerID string,
	backlashDamage int,
	itemRegistries ...*content.ItemRegistry,
) SpellCreationFailureResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return SpellCreationFailureResult{}
	}

	if backlashDamage < 0 {
		backlashDamage = 0
	}

	now := time.Now().UnixMilli()
	wasAlive := player.CurrentHP > 0
	nextHP := player.CurrentHP - backlashDamage
	if nextHP < 0 {
		nextHP = 0
	}
	if nextHP != player.CurrentHP {
		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		s.EnsureEntityRevisionAvailableLocked()
	}
	previousHP := player.CurrentHP
	player.CurrentHP = nextHP
	player.PreparedSpell = nil
	if player.CurrentHP != previousHP {
		s.AdvancePlayerPersistenceRevisionLocked(player)
		s.CommitEntityMutationLocked(time.UnixMilli(now), EntityMutationSet{
			Players: []*RuntimePlayer{player},
		})
	}

	result := SpellCreationFailureResult{
		PlayerFound:      true,
		MutationTimeUnix: now,
		ZoneID:           player.ZoneID,
		PublishPublic:    wasAlive != (player.CurrentHP > 0),
		AppliedDamage:    previousHP - player.CurrentHP,
		PlayerKilled:     player.CurrentHP <= 0,
	}
	if previousHP != player.CurrentHP && len(itemRegistries) > 0 && itemRegistries[0] != nil {
		result.RealtimeFacts = PlayerRealtimeFactsAt(
			*player,
			itemRegistries[0],
			player.ReplicationVersion.ChangedAtUnix,
		)
		result.HasRealtimeFacts = true
	}
	return result
}

func (s *State) CompletePlayerSpellCreation(
	playerID string,
	preparedSpell magic.PreparedSpell,
) SpellCreationSuccessResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return SpellCreationSuccessResult{}
	}

	player.PreparedSpell = &preparedSpell
	return SpellCreationSuccessResult{
		PlayerFound:       true,
		NextSpellCastUnix: player.NextSpellCastUnix,
	}
}

func (s *State) PlayerMagicBuildData(playerID string) (magic.CharacterMagicState, int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return magic.CharacterMagicState{}, 0, false
	}

	characterMagic := magic.CopyCharacterMagicState(player.Magic)
	magicLevel := 0
	if player.Stats.Skills.Magic != nil {
		magicLevel = player.Stats.Skills.Magic.Level
	}

	return characterMagic, magicLevel, true
}
