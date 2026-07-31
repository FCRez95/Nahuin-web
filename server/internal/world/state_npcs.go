package world

import (
	"fmt"
	"sort"

	"nahuin/server/internal/content"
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

type npcPlacement struct {
	NPCID    string
	ZoneID   string
	Position Position
}

var defaultNPCPlacements = []npcPlacement{
	{NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: ZoneRookGuard2, Position: RookGuardGatewayCrystalPosition},
	{NPCID: content.NPCIDRookGuardCrys, ZoneID: ZoneRookGuard2, Position: RookGuardCrysPosition},
	{NPCID: content.NPCIDRookGuardMeleeWeaponsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardMeleeInstructorPosition},
	{NPCID: content.NPCIDRookGuardRangedWeaponsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardRangedInstructorPosition},
	{NPCID: content.NPCIDRookGuardSupportSkillsInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardSupportInstructorPosition},
	{NPCID: content.NPCIDRookGuardEffectiveCombatInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardEffectiveInstructorPosition},
	{NPCID: content.NPCIDRookGuardDualWieldingInstructor, ZoneID: ZoneRookGuard2, Position: RookGuardDualWieldingInstructorPosition},
	{NPCID: content.NPCIDRookGuardDualWieldingInstructorBrother, ZoneID: ZoneRookGuard2, Position: RookGuardDualWieldingInstructorBrotherPosition},
	{NPCID: content.NPCIDRookGuardHealer, ZoneID: ZoneRookGuard2, Position: RookGuardHealerPosition},
	{NPCID: content.NPCIDRookGuardShopKeeper, ZoneID: ZoneRookGuard2, Position: RookGuardShopKeeperPosition},
}

type RuntimeNPC struct {
	NPCID      string   `json:"npcId"`
	ZoneID     string   `json:"zoneId"`
	Position   Position `json:"position"`
	BodyRadius float64  `json:"bodyRadius"`
}

func (s *State) InitializeNPCs(registry *content.Registry) error {
	if registry == nil || registry.NPCs() == nil {
		return fmt.Errorf("content registry is required to initialize NPCs")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	npcs := make(map[string]*RuntimeNPC, len(defaultNPCPlacements))
	for _, placement := range defaultNPCPlacements {
		if _, exists := npcs[placement.NPCID]; exists {
			return fmt.Errorf("duplicate NPC placement %q", placement.NPCID)
		}
		definition, ok := registry.NPCs().Get(placement.NPCID)
		if !ok {
			return fmt.Errorf("required NPC definition %q is missing", placement.NPCID)
		}
		if definition.BodyRadius <= 0 {
			return fmt.Errorf("required NPC definition %q has invalid body radius", definition.NPCID)
		}
		gameplayMap := s.GameplayMaps[placement.ZoneID]
		if gameplayMap == nil {
			return fmt.Errorf("required NPC placement %q references missing zone map %q", placement.NPCID, placement.ZoneID)
		}
		if !gameplayMap.IsWalkablePosition(placement.Position, definition.BodyRadius) {
			return fmt.Errorf("required NPC placement %q is not walkable at %+v", placement.NPCID, placement.Position)
		}
		candidate := &RuntimeNPC{
			NPCID:      definition.NPCID,
			ZoneID:     placement.ZoneID,
			Position:   placement.Position,
			BodyRadius: definition.BodyRadius,
		}
		for _, existing := range npcs {
			if existing.ZoneID == candidate.ZoneID && DistanceBetween(existing.Position, candidate.Position) < existing.BodyRadius+candidate.BodyRadius {
				return fmt.Errorf("NPC placements %q and %q overlap", existing.NPCID, candidate.NPCID)
			}
		}
		npcs[candidate.NPCID] = candidate
	}
	s.NPCs = npcs
	s.rebuildSpatialIndexLocked()
	return nil
}

func (s *State) NPCCopy(npcID string) (RuntimeNPC, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	npc, ok := s.NPCs[npcID]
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

func (s *State) PlayerNPCContext(playerID, npcID string) (RuntimePlayer, RuntimeNPC, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player, playerFound := s.Players[playerID]
	npc, npcFound := s.NPCs[npcID]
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
	npcIDs := make([]string, 0, len(npcs))
	for npcID, npc := range npcs {
		if npc == nil || (zoneID != "" && npc.ZoneID != zoneID) {
			continue
		}
		npcIDs = append(npcIDs, npcID)
	}
	sort.Strings(npcIDs)
	result := make([]RuntimeNPC, 0, len(npcIDs))
	for _, npcID := range npcIDs {
		result = append(result, *npcs[npcID])
	}
	return result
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
