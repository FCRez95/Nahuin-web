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

const monsterMovementTick = 150 * time.Millisecond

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
					s.publishPlayerRealtimeAlreadyHeld(
						publication.Facts,
						publication.PublishToSelf,
						publication.PublishToPublic,
					)
				}
				for _, spellResult := range group.Presentations {
					s.broadcastJSONToZoneAlreadyHeld(
						group.ZoneID,
						protocol.BuildSpellResultMessage(spellResult),
					)
				}
				s.broadcastLatestMonsterStateAlreadyHeld(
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
						characterLevelFromPublications(
							group.Players,
							outcome.PlayerID,
							outcome.CharacterLeveledUp,
						),
						outcome.SkillLevelChange,
					)
					if outcome.PrivateRefresh {
						s.enqueueJSONToPlayerAlreadyHeld(
							outcome.PlayerID,
							protocol.BuildCharacterRefreshRequiredMessage(),
						)
					}
				}
			}

			lairResult := s.State.UpdateMonsterLairsWithChanges(now)
			for _, group := range lairResult.Groups {
				for _, removal := range group.Removals {
					s.broadcastJSONToZoneAlreadyHeld(
						group.ZoneID,
						protocol.BuildMonsterRemovedMessage(
							removal,
						),
					)
				}
				if len(group.Upserts) > 0 {
					for index := range group.Upserts {
						s.broadcastMonsterLifecycleAlreadyHeld(
							group.ZoneID,
							protocol.BuildMonsterStateMessage(
								[]world.RuntimeMonster{group.Upserts[index]},
							),
						)
					}
				}
			}
			for _, group := range s.State.UpdateMonsterMovement(deltaSeconds) {
				s.broadcastLatestMonsterStateAlreadyHeld(
					group.ZoneID,
					protocol.BuildMonsterStateMessage(group.Monsters),
				)
			}

			for _, group := range s.State.UpdatePlayerStatusEffects(
				now,
				s.Content.Items(),
			) {
				s.publishPlayerRealtimeAlreadyHeld(
					group.Facts,
					true,
					group.PublishPublic,
				)
			}

			attackOutcomes := combat.ProcessMonsterAttacks(s.State, s.Content)
			for _, outcome := range attackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("monster attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				for _, publication := range outcome.Players {
					s.publishPlayerRealtimeAlreadyHeld(
						publication.Facts,
						publication.PublishToSelf,
						publication.PublishToPublic,
					)
				}
				s.broadcastJSONToZoneAlreadyHeld(outcome.ZoneID, protocol.MonsterAttackResultMessage{
					Type:    "monster_attack_result",
					Payload: outcome.AttackResult,
				})
				s.sendLevelUpNotificationsAlreadyHeld(outcome.AttackResult.PlayerID,
					0,
					outcome.SkillLevelChange,
				)
				if outcome.PrivateRefresh {
					s.enqueueJSONToPlayerAlreadyHeld(
						outcome.AttackResult.PlayerID,
						protocol.BuildCharacterRefreshRequiredMessage(),
					)
				}
			}

			playerAttackOutcomes := combat.ProcessPlayerAutoAttacks(s.State, s.Content)
			s.publishPlayerAttackOutcomesAlreadyHeld(playerAttackOutcomes)
			s.routePublicationMu.RUnlock()
		}
	}
}

func (s *Server) publishPlayerAttackOutcomesAlreadyHeld(
	outcomes []combat.PlayerAttackOutcome,
) {
	for _, outcome := range outcomes {
		if outcome.QuestProgressionError != nil {
			log.Printf("player attack quest progression failed: %v", outcome.QuestProgressionError)
		}
		for _, publication := range outcome.Players {
			s.publishPlayerRealtimeAlreadyHeld(
				publication.Facts,
				publication.PublishToSelf,
				publication.PublishToPublic,
			)
		}
		if len(outcome.Monsters) > 0 {
			s.broadcastLatestMonsterStateAlreadyHeld(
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

		s.sendPlayerAttackLevelUpNotificationsAlreadyHeld(
			outcome.AttackResult.AttackerID,
			characterLevelFromPublications(
				outcome.Players,
				outcome.AttackResult.AttackerID,
				outcome.CharacterLeveledUp,
			),
			outcome.SkillLevelChanges,
		)
		if outcome.PrivateRefresh {
			s.enqueueJSONToPlayerAlreadyHeld(
				outcome.AttackResult.AttackerID,
				protocol.BuildCharacterRefreshRequiredMessage(),
			)
		}
	}
}

func (s *Server) publishPlayerRealtimeAlreadyHeld(
	facts world.PlayerRealtimeFacts,
	publishToSelf bool,
	publishToPublic bool,
) {
	if publishToSelf {
		s.enqueueJSONToPlayerAlreadyHeld(
			facts.Player.PlayerID,
			protocol.BuildSelfPlayerStateMessage(facts),
		)
	}
	if publishToPublic {
		s.broadcastJSONToZoneExceptAlreadyHeld(
			facts.Player.ZoneID,
			facts.Player.PlayerID,
			protocol.BuildPublicPlayerStateMessage(facts.Player),
		)
	}
}

func (s *Server) sendPlayerAttackLevelUpNotificationsAlreadyHeld(
	playerID string,
	characterLevel int,
	skillLevelChanges []character.SkillLevelChange,
) {
	s.sendLevelUpNotificationsAlreadyHeld(playerID, characterLevel, nil)
	for index := range skillLevelChanges {
		s.sendLevelUpNotificationsAlreadyHeld(playerID, 0, &skillLevelChanges[index])
	}
}

func (s *Server) sendLevelUpNotificationsAlreadyHeld(playerID string,
	characterLevel int,
	skillLevelChange *character.SkillLevelChange,
) {
	if characterLevel > 0 {
		s.enqueueJSONToPlayerAlreadyHeld(playerID, protocol.CharacterLevelUpMessage{
			Type: "character_level_up",
			Payload: protocol.CharacterLevelUpPayload{
				Level: characterLevel,
			},
		})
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

func characterLevelFromPublications(
	publications []combat.PlayerPublication,
	playerID string,
	leveledUp bool,
) int {
	if !leveledUp {
		return 0
	}
	for _, publication := range publications {
		if publication.Facts.Player.PlayerID == playerID {
			return publication.Facts.Player.CharacterLevel.Level
		}
	}
	return 0
}
