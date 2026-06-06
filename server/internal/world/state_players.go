package world

import (
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
)

const (
	PlayerPositionCorrectionBlockedTerrain   = "blocked_terrain"
	PlayerPositionCorrectionMonsterCollision = "monster_collision"
	PlayerPositionCorrectionPlayerCollision  = "player_collision"
	PlayerPositionCorrectionMovementTooFast  = "movement_too_fast"
	PlayerPositionCorrectionPlayerDead       = "player_dead"
)

const (
	playerMovementSpeedTolerance         = 1.5
	playerMovementSpeedGraceSeconds      = 0.1
	playerMovementMinimumAllowedDistance = 0.1
	playerCollisionSeparationEpsilon     = 0.001
)

type PlayerPositionValidationOptions struct {
	ValidateSpeed bool
}

type PlayerPositionUpdateResult struct {
	PlayerFound       bool
	Accepted          bool
	CorrectedPosition Position
	Reason            string
}

type SpellCreationStartResult struct {
	PlayerFound bool
	OwnedMarks  []magic.MarkID
	MagicLevel  int
	ManaSpent   int
	CurrentHP   int
	CurrentMana int
}

type SpellCreationFailureResult struct {
	PlayerFound    bool
	CurrentHP      int
	CurrentMana    int
	BacklashDamage int
	PlayerKilled   bool
}

type SpellCreationSuccessResult struct {
	PlayerFound bool
	CurrentHP   int
	CurrentMana int
}

type RuntimePlayer struct {
	PlayerID         string                    `json:"playerId"`
	Name             string                    `json:"name"`
	CharacterLevel   character.Progress        `json:"characterLevel"`
	ZoneID           string                    `json:"zoneId"`
	Position         Position                  `json:"position"`
	CurrentHP        int                       `json:"currentHp"`
	CurrentMana      int                       `json:"currentMana"`
	Stats            character.PlayerStats     `json:"stats"`
	Equipment        content.PlayerEquipment   `json:"equipment"`
	Inventory        []character.InventoryItem `json:"inventory"`
	LastAttackUnix   int64                     `json:"-"`
	LastPositionUnix int64                     `json:"-"`
	SelectedTargetID string                    `json:"-"`
	OwnedMarks       []magic.MarkID            `json:"-"`
	PreparedSpell    *magic.PreparedSpell      `json:"-"`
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
		OwnedMarks: []magic.MarkID{
			magic.MarkFire,
			magic.MarkWater,
			magic.MarkAir,
			magic.MarkEarth,
			magic.MarkAttack,
		},
	}
}

func (s *State) AddOrUpdatePlayer(player *RuntimePlayer) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Players[player.PlayerID] = player
}

func (s *State) RemovePlayer(playerID string) (RuntimePlayer, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return RuntimePlayer{}, false
	}

	playerCopy := *player
	playerCopy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
	playerCopy.OwnedMarks = append([]magic.MarkID(nil), player.OwnedMarks...)

	delete(s.Players, playerID)
	return playerCopy, true
}

func (s *State) UpdatePlayerPosition(
	playerID string,
	position Position,
	options PlayerPositionValidationOptions,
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

	if s.GameplayMap != nil && !s.GameplayMap.IsWalkablePosition(position, playerBodyRadius) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionBlockedTerrain
		return result
	}

	if isPlayerMovementBlockedByMonster(player.Position, position, playerBodyRadius, s.Monsters) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionMonsterCollision
		return result
	}

	if isPlayerMovementBlockedByOtherPlayer(playerID, player.Position, position, playerBodyRadius, s.Players) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionPlayerCollision
		return result
	}

	if options.ValidateSpeed && !canPlayerMoveAtRequestedSpeed(player, position, now) {
		player.LastPositionUnix = now
		result.Reason = PlayerPositionCorrectionMovementTooFast
		return result
	}

	player.Position = position
	player.LastPositionUnix = now

	result.Accepted = true
	result.CorrectedPosition = position
	return result
}

func canPlayerMoveAtRequestedSpeed(player *RuntimePlayer, position Position, now int64) bool {
	if player == nil || player.LastPositionUnix <= 0 {
		return true
	}

	elapsedSeconds := float64(now-player.LastPositionUnix) / 1000
	if elapsedSeconds < 0 {
		return false
	}

	finalStats := character.CalculatePlayerFinalBattleStats(
		player.Stats,
		player.CharacterLevel,
		player.Equipment,
		content.HasShieldEquipped(player.Equipment),
	)

	allowedDistance := finalStats.MovementSpeed *
		(elapsedSeconds + playerMovementSpeedGraceSeconds) *
		playerMovementSpeedTolerance
	if allowedDistance < playerMovementMinimumAllowedDistance {
		allowedDistance = playerMovementMinimumAllowedDistance
	}

	return DistanceBetween(player.Position, position) <= allowedDistance
}

func isPlayerMovementBlockedByMonster(
	currentPosition Position,
	nextPosition Position,
	playerRadius float64,
	monsters map[string]*RuntimeMonster,
) bool {
	for _, monster := range monsters {
		if monster == nil || monster.CurrentHP <= 0 || monster.State == MonsterStateDead {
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

	playerCopy := *player
	playerCopy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
	playerCopy.OwnedMarks = append([]magic.MarkID(nil), player.OwnedMarks...)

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

		playerCopy := *player
		playerCopy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
		playerCopy.OwnedMarks = append([]magic.MarkID(nil), player.OwnedMarks...)
		players = append(players, playerCopy)
	}

	return players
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

func (player *RuntimePlayer) PlayerOwnsMark(markID magic.MarkID) bool {
	if player == nil {
		return false
	}

	for _, ownedMark := range player.OwnedMarks {
		if ownedMark == markID {
			return true
		}
	}

	return false
}

func (player *RuntimePlayer) PlayerOwnsAllMarks(markIDs []magic.MarkID) bool {
	if player == nil {
		return false
	}

	for _, markID := range markIDs {
		if !player.PlayerOwnsMark(markID) {
			return false
		}
	}

	return true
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
) SpellCreationStartResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return SpellCreationStartResult{}
	}

	manaSpent := requestedMana
	if manaSpent < 0 {
		manaSpent = 0
	}
	if manaSpent > player.CurrentMana {
		manaSpent = player.CurrentMana
	}

	player.CurrentMana -= manaSpent
	player.PreparedSpell = nil

	ownedMarks := append([]magic.MarkID(nil), player.OwnedMarks...)
	magicLevel := 0
	if player.Stats.Skills.Magic != nil {
		magicLevel = player.Stats.Skills.Magic.Level
	}

	return SpellCreationStartResult{
		PlayerFound: true,
		OwnedMarks:  ownedMarks,
		MagicLevel:  magicLevel,
		ManaSpent:   manaSpent,
		CurrentHP:   player.CurrentHP,
		CurrentMana: player.CurrentMana,
	}
}

func (s *State) FailPlayerSpellCreation(
	playerID string,
	backlashDamage int,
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

	player.CurrentHP -= backlashDamage
	if player.CurrentHP < 0 {
		player.CurrentHP = 0
	}
	player.PreparedSpell = nil

	return SpellCreationFailureResult{
		PlayerFound:    true,
		CurrentHP:      player.CurrentHP,
		CurrentMana:    player.CurrentMana,
		BacklashDamage: backlashDamage,
		PlayerKilled:   player.CurrentHP <= 0,
	}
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
		PlayerFound: true,
		CurrentHP:   player.CurrentHP,
		CurrentMana: player.CurrentMana,
	}
}

func (s *State) PlayerMagicBuildData(playerID string) ([]magic.MarkID, int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return nil, 0, false
	}

	ownedMarks := append([]magic.MarkID(nil), player.OwnedMarks...)
	magicLevel := 0
	if player.Stats.Skills.Magic != nil {
		magicLevel = player.Stats.Skills.Magic.Level
	}

	return ownedMarks, magicLevel, true
}
