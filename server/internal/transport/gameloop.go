package transport

import (
	"context"
	"log"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/combat"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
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
			for _, group := range effectResult.Groups {
				for _, publication := range group.Players {
					s.publishCombatPlayerAlreadyHeld(publication)
				}
				for _, spellResult := range group.Presentations {
					s.broadcastJSONToZoneAlreadyHeld(
						group.ZoneID,
						protocol.BuildSpellResultMessage(spellResult),
					)
				}
				s.broadcastJSONToZoneAlreadyHeld(
					group.ZoneID,
					protocol.BuildMonsterStateMessage([]world.RuntimeMonster{group.Monster}),
				)
				for index := range group.Loot {
					container := group.Loot[index]
					s.broadcastJSONToZoneAlreadyHeld(
						group.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(&container),
					)
				}
				for _, outcome := range group.Outcomes {
					s.sendLevelUpNotificationsAlreadyHeld(
						outcome.PlayerID,
						outcome.CharacterLeveledUp,
						outcome.SkillLevelChange,
					)
				}
			}

			lairResult := s.State.UpdateMonsterLairsWithChanges(now)
			for _, removal := range lairResult.Removals {
				s.broadcastJSONToZoneAlreadyHeld(
					removal.ZoneID,
					protocol.BuildMonsterRemovedMessage(removal.MonsterID, removal.ZoneID),
				)
			}
			movementChanged := s.State.UpdateMonsterMovement(deltaSeconds)
			if len(lairResult.Upserts) > 0 || movementChanged {
				for _, zoneID := range s.State.MonsterZoneIDs() {
					message := protocol.BuildMonsterStateMessage(s.State.MonsterCopiesInZone(zoneID))
					s.broadcastJSONToZoneAlreadyHeld(zoneID, message)
				}
			}

			attackOutcomes := combat.ProcessMonsterAttacks(s.State, s.Content)
			for _, outcome := range attackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("monster attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				for _, publication := range outcome.Players {
					s.publishCombatPlayerAlreadyHeld(publication)
				}
				s.broadcastJSONToZoneAlreadyHeld(outcome.ZoneID, protocol.MonsterAttackResultMessage{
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
				for _, publication := range outcome.Players {
					s.publishCombatPlayerAlreadyHeld(publication)
				}
				if len(outcome.Monsters) > 0 {
					s.broadcastJSONToZoneAlreadyHeld(
						outcome.ZoneID,
						protocol.BuildMonsterStateMessage(outcome.Monsters),
					)
				}
				s.broadcastJSONToZoneAlreadyHeld(outcome.ZoneID, protocol.AttackResultMessage{
					Type:    "attack_result",
					Payload: outcome.AttackResult,
				})

				for index := range outcome.Loot {
					container := outcome.Loot[index]
					s.broadcastJSONToZoneAlreadyHeld(outcome.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(&container),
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

func (s *Server) publishCombatPlayerAlreadyHeld(publication combat.PlayerPublication) {
	if publication.PublishToSelf {
		s.enqueueJSONToPlayerAlreadyHeld(
			publication.Facts.Player.PlayerID,
			protocol.BuildSelfPlayerStateMessage(publication.Facts),
		)
	}
	if publication.PublishToPublic {
		s.broadcastJSONToZoneExceptAlreadyHeld(
			publication.Facts.Player.ZoneID,
			publication.Facts.Player.PlayerID,
			protocol.BuildPublicPlayerStateMessage(publication.Facts.Player),
		)
	}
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
