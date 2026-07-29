package transport

import (
	"context"
	"log"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/combat"
	"nahuin/server/internal/protocol"
)

const monsterMovementTick = 100 * time.Millisecond

func (s *Server) StartGameLoop(ctx context.Context) {
	ticker := time.NewTicker(monsterMovementTick)
	defer ticker.Stop()

	lastTick := time.Now()

	for {
		select {
		case <-ctx.Done():
			return

		case now := <-ticker.C:
			deltaSeconds := now.Sub(lastTick).Seconds()
			lastTick = now
			s.routePublicationMu.RLock()

			effectResult := combat.ProcessMonsterStatusEffects(s.State, s.Content.Items())
			for _, spellResult := range effectResult.SpellResults {
				s.broadcastJSONToPlayerZoneAlreadyHeld(spellResult.PlayerID, protocol.BuildSpellResultMessage(spellResult))
			}

			lairResult := s.State.UpdateMonsterLairsWithChanges(now)
			for _, removal := range lairResult.Removals {
				s.broadcastJSONToZoneAlreadyHeld(
					removal.ZoneID,
					protocol.BuildMonsterRemovedMessage(removal.MonsterID, removal.ZoneID),
				)
			}
			movementChanged := s.State.UpdateMonsterMovement(deltaSeconds)
			if effectResult.StateChanged || len(lairResult.Upserts) > 0 || movementChanged {
				for _, zoneID := range s.State.MonsterZoneIDs() {
					message := protocol.BuildMonsterStateMessage(s.State.MonsterCopiesInZone(zoneID))
					s.broadcastJSONToZoneAlreadyHeld(zoneID, message)
				}
			}

			for _, outcome := range effectResult.Outcomes {
				if outcome.CreatedLootContainer != nil {
					s.broadcastJSONToZoneAlreadyHeld(outcome.CreatedLootContainer.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer),
					)
				}

				s.sendLevelUpNotificationsAlreadyHeld(outcome.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLevelChange,
				)
			}

			attackOutcomes := combat.ProcessMonsterAttacks(s.State, s.Content)
			for _, outcome := range attackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("monster attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				s.broadcastJSONToPlayerZoneAlreadyHeld(outcome.AttackResult.PlayerID, protocol.MonsterAttackResultMessage{
					Type:    "monster_attack_result",
					Payload: outcome.AttackResult,
				})

				s.sendLevelUpNotificationsAlreadyHeld(outcome.AttackResult.PlayerID,
					false,
					outcome.SkillLevelChange,
				)
			}

			playerAttackOutcomes := combat.ProcessPlayerAutoAttacks(s.State, s.Content)
			for _, outcome := range playerAttackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("player attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				s.broadcastJSONToPlayerZoneAlreadyHeld(outcome.AttackResult.PlayerID, protocol.AttackResultMessage{
					Type:    "attack_result",
					Payload: outcome.AttackResult,
				})

				if outcome.CreatedLootContainer != nil {
					s.broadcastJSONToZoneAlreadyHeld(outcome.CreatedLootContainer.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer),
					)
				}

				s.sendLevelUpNotificationsAlreadyHeld(outcome.AttackResult.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLevelChange,
				)
			}
			s.routePublicationMu.RUnlock()
		}
	}
}

func (s *Server) broadcastJSONToPlayerZone(playerID string, message any) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.broadcastJSONToPlayerZoneAlreadyHeld(playerID, message)
}

func (s *Server) broadcastJSONToPlayerZoneAlreadyHeld(playerID string, message any) {
	if player, ok := s.State.PlayerCopy(playerID); ok {
		s.broadcastJSONToZoneAlreadyHeld(player.ZoneID, message)
		return
	}

	s.broadcastJSONAlreadyHeld(message)
}

func (s *Server) sendLevelUpNotifications(playerID string,
	characterLeveledUp bool,
	skillLevelChange *character.SkillLevelChange,
) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.sendLevelUpNotificationsAlreadyHeld(
		playerID,
		characterLeveledUp,
		skillLevelChange,
	)
}

func (s *Server) sendLevelUpNotificationsAlreadyHeld(playerID string,
	characterLeveledUp bool,
	skillLevelChange *character.SkillLevelChange,
) {
	if characterLeveledUp {
		if player, ok := s.State.PlayerCopy(playerID); ok {
			s.enqueueJSONToPlayerAlreadyHeld(playerID, protocol.CharacterLevelUpMessage{
				Type:    "character_level_up",
				Payload: protocol.PlayerToSnapshot(s.Content.Items(), player),
			})
		}
	}

	if skillLevelChange != nil {
		s.enqueueJSONToPlayerAlreadyHeld(playerID, protocol.SkillLevelUpMessage{
			Type: "skill_level_up",
			Payload: protocol.SkillLevelUpPayload{
				SkillID: skillLevelChange.SkillID,
				Level:   skillLevelChange.Level,
			},
		})
	}
}
