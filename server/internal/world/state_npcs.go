package world

import (
	"fmt"
	"math"
	"regexp"
	"sort"

	"nahuin/server/internal/content"
)

var npcPlacementIdentifierPattern = regexp.MustCompile(
	`^[a-z0-9]+(?:_[a-z0-9]+)*$`,
)

var (
	RookGuardGatewayCrystalPosition                = Position{X: 6, Y: 6}
	RookGuardCrysPosition                          = Position{X: 30, Y: 31}
	RookGuardMeleeInstructorPosition               = Position{X: 25, Y: 27}
	RookGuardRangedInstructorPosition              = Position{X: 38, Y: 27}
	RookGuardSupportInstructorPosition             = Position{X: 25, Y: 34}
	RookGuardEffectiveInstructorPosition           = Position{X: 38, Y: 34}
	RookGuardDualWieldingInstructorPosition        = Position{X: 31, Y: 31}
	RookGuardDualWieldingInstructorBrotherPosition = Position{X: 15, Y: 47}
	RookGuardHealerPosition                        = Position{X: 28, Y: 41}
	RookGuardShopKeeperPosition                    = Position{X: 35, Y: 41}
)

type NPCPlacementDefinition struct {
	PlacementID string
	NPCID       string
	ZoneID      string
	Position    Position
}

var defaultRookGuardNPCPlacements = []NPCPlacementDefinition{
	{PlacementID: "rookguard_gateway_crystal_1", NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: ZoneRookGuard2, Position: RookGuardGatewayCrystalPosition},
	{PlacementID: "rookguard_crys_1", NPCID: content.NPCIDRookGuardCrys, ZoneID: ZoneRookGuard2, Position: RookGuardCrysPosition},
	{PlacementID: "rookguard_melee_weapons_instructor_1", NPCID: content.NPCIDRookGuardMeleeWeaponsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardMeleeInstructorPosition},
	{PlacementID: "rookguard_ranged_weapons_instructor_1", NPCID: content.NPCIDRookGuardRangedWeaponsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardRangedInstructorPosition},
	{PlacementID: "rookguard_support_skills_instructor_1", NPCID: content.NPCIDRookGuardSupportSkillsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardSupportInstructorPosition},
	{PlacementID: "rookguard_effective_combat_instructor_1", NPCID: content.NPCIDRookGuardEffectiveCombatInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardEffectiveInstructorPosition},
	{PlacementID: "rookguard_dual_wielding_instructor_1", NPCID: content.NPCIDRookGuardDualWieldingInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardDualWieldingInstructorPosition},
	{PlacementID: "rookguard_dual_wielding_instructor_brother_1", NPCID: content.NPCIDRookGuardDualWieldingInstructorBrother, ZoneID: ZoneRookGuard2, Position: RookGuardDualWieldingInstructorBrotherPosition},
	{PlacementID: "rookguard_healer_1", NPCID: content.NPCIDRookGuardHealer, ZoneID: ZoneRookGuard2, Position: RookGuardHealerPosition},
	{PlacementID: "rookguard_shop_keeper_1", NPCID: content.NPCIDRookGuardShopKeeper, ZoneID: ZoneRookGuard2, Position: RookGuardShopKeeperPosition},
}

type RuntimeNPC struct {
	PlacementID string   `json:"placementId"`
	NPCID       string   `json:"npcId"`
	ZoneID      string   `json:"zoneId"`
	Position    Position `json:"position"`
	BodyRadius  float64  `json:"bodyRadius"`
}

func DefaultRookGuardNPCPlacements() []NPCPlacementDefinition {
	return append(
		[]NPCPlacementDefinition(nil),
		defaultRookGuardNPCPlacements...,
	)
}

func (s *State) InitializeNPCs(
	placements []NPCPlacementDefinition,
	registry *content.Registry,
) error {
	if registry == nil || registry.NPCs() == nil {
		return fmt.Errorf("content registry is required to initialize NPCs")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.npcsInitialized {
		return fmt.Errorf("NPCs are already initialized")
	}
	if s.monsterLairsInitialized {
		return fmt.Errorf("NPCs must be initialized before monster lairs")
	}

	npcs := make(map[string]*RuntimeNPC, len(placements))
	for _, placement := range placements {
		for label, value := range map[string]string{
			"placement ID": placement.PlacementID,
			"NPC ID":       placement.NPCID,
			"zone ID":      placement.ZoneID,
		} {
			if !validNPCPlacementIdentifier(value) {
				return fmt.Errorf(
					"NPC placement %q has invalid %s %q",
					placement.PlacementID,
					label,
					value,
				)
			}
		}
		if _, exists := npcs[placement.PlacementID]; exists {
			return fmt.Errorf(
				"duplicate NPC placement ID %q",
				placement.PlacementID,
			)
		}
		if math.IsNaN(placement.Position.X) ||
			math.IsInf(placement.Position.X, 0) ||
			math.IsNaN(placement.Position.Y) ||
			math.IsInf(placement.Position.Y, 0) {
			return fmt.Errorf(
				"NPC placement %q has an invalid position",
				placement.PlacementID,
			)
		}
		definition, ok := registry.NPCs().Get(placement.NPCID)
		if !ok {
			return fmt.Errorf("required NPC definition %q is missing", placement.NPCID)
		}
		if definition.BodyRadius <= 0 ||
			math.IsNaN(definition.BodyRadius) ||
			math.IsInf(definition.BodyRadius, 0) {
			return fmt.Errorf("required NPC definition %q has invalid body radius", definition.NPCID)
		}
		gameplayMap := s.GameplayMaps[placement.ZoneID]
		if gameplayMap == nil {
			return fmt.Errorf("required NPC placement %q references missing zone map %q", placement.PlacementID, placement.ZoneID)
		}
		if !gameplayMap.IsWalkablePosition(placement.Position, definition.BodyRadius) {
			return fmt.Errorf("required NPC placement %q is not walkable at %+v", placement.PlacementID, placement.Position)
		}
		candidate := &RuntimeNPC{
			PlacementID: placement.PlacementID,
			NPCID:       definition.NPCID,
			ZoneID:      placement.ZoneID,
			Position:    placement.Position,
			BodyRadius:  definition.BodyRadius,
		}
		for _, existing := range npcs {
			if existing.ZoneID == candidate.ZoneID && DistanceBetween(existing.Position, candidate.Position) < existing.BodyRadius+candidate.BodyRadius {
				return fmt.Errorf("NPC placements %q and %q overlap", existing.PlacementID, candidate.PlacementID)
			}
		}
		npcs[candidate.PlacementID] = candidate
	}
	s.NPCs = npcs
	s.npcsInitialized = true
	s.rebuildSpatialIndexLocked()
	return nil
}

func (s *State) NPCsInitialized() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.npcsInitialized
}

func (s *State) NPCCopy(placementID string) (RuntimeNPC, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	npc, ok := s.NPCs[placementID]
	if !ok || npc == nil {
		return RuntimeNPC{}, false
	}
	return *npc, true
}

func (s *State) NPCCopies() []RuntimeNPC {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return copyNPCsSorted(s.NPCs, "")
}

func (s *State) NPCCopiesInZone(zoneID string) []RuntimeNPC {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return copyNPCsSorted(s.NPCs, zoneID)
}

func (s *State) PlayerNPCContext(playerID, placementID string) (RuntimePlayer, RuntimeNPC, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player, playerFound := s.Players[playerID]
	npc, npcFound := s.NPCs[placementID]
	var playerCopy RuntimePlayer
	if playerFound && player != nil {
		playerCopy = copyRuntimePlayer(player)
	} else {
		playerFound = false
	}
	var npcCopy RuntimeNPC
	if npcFound && npc != nil {
		npcCopy = *npc
	} else {
		npcFound = false
	}
	return playerCopy, npcCopy, playerFound, npcFound
}

func copyNPCsSorted(npcs map[string]*RuntimeNPC, zoneID string) []RuntimeNPC {
	placementIDs := make([]string, 0, len(npcs))
	for placementID, npc := range npcs {
		if npc == nil || (zoneID != "" && npc.ZoneID != zoneID) {
			continue
		}
		placementIDs = append(placementIDs, placementID)
	}
	sort.Strings(placementIDs)
	result := make([]RuntimeNPC, 0, len(placementIDs))
	for _, placementID := range placementIDs {
		result = append(result, *npcs[placementID])
	}
	return result
}

func validNPCPlacementIdentifier(value string) bool {
	return len(value) <= 128 &&
		npcPlacementIdentifierPattern.MatchString(value)
}

func isMovementBlockedByNPC(
	zoneID string,
	currentPosition Position,
	nextPosition Position,
	movingBodyRadius float64,
	npcs map[string]*RuntimeNPC,
) bool {
	for _, npc := range npcs {
		if npc == nil || npc.ZoneID != zoneID {
			continue
		}
		minimumDistance := movingBodyRadius + npc.BodyRadius
		nextDistance := DistanceBetween(nextPosition, npc.Position)
		if nextDistance >= minimumDistance {
			continue
		}
		currentDistance := DistanceBetween(currentPosition, npc.Position)
		if currentDistance < minimumDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}
		return true
	}
	return false
}

func isPositionOverlappingNPC(
	zoneID string,
	position Position,
	movingBodyRadius float64,
	npcs map[string]*RuntimeNPC,
) bool {
	for _, npc := range npcs {
		if npc == nil || npc.ZoneID != zoneID {
			continue
		}
		if DistanceBetween(position, npc.Position) < movingBodyRadius+npc.BodyRadius {
			return true
		}
	}
	return false
}
