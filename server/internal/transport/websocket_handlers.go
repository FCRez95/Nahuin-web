package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"nahuin/server/internal/combat"
	"nahuin/server/internal/interaction"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/questflow"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

func (s *Server) handleAcceptQuest(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.AcceptQuestPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.EnqueueJSON(client, protocol.BuildQuestAcceptFailedMessage("", "", "invalid_payload"))
	}
	payload.RequestID = strings.TrimSpace(payload.RequestID)
	payload.QuestID = strings.TrimSpace(payload.QuestID)
	payload.PlacementID = strings.TrimSpace(payload.PlacementID)
	fail := func(reason string) error {
		return s.EnqueueJSON(client, protocol.BuildQuestAcceptFailedMessage(payload.RequestID, payload.QuestID, reason))
	}
	if payload.RequestID == "" || len(payload.RequestID) > 128 || payload.QuestID == "" || len(payload.QuestID) > 128 || payload.PlacementID == "" || len(payload.PlacementID) > 128 {
		return fail("invalid_payload")
	}
	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return fail("player_not_in_world")
	}
	questDefinition, ok := s.Content.Quests().Get(payload.QuestID)
	if !ok {
		return fail("quest_not_found")
	}
	player, npc, playerFound, npcFound := s.State.PlayerNPCContext(
		playerID,
		payload.PlacementID,
	)
	if !playerFound {
		return fail("player_not_in_world")
	}
	if !npcFound {
		return fail("npc_not_found")
	}
	npcDefinition, ok := s.Content.NPCs().Get(npc.NPCID)
	if !ok {
		return fail("npc_not_found")
	}
	if questDefinition.QuestGiverID != npc.NPCID {
		return fail("quest_giver_mismatch")
	}
	if player.ZoneID != npc.ZoneID {
		return fail("wrong_zone")
	}
	if world.DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return fail("out_of_range")
	}
	result, err := s.State.AcceptPlayerQuest(playerID, s.Content, questDefinition, time.Now())
	if err != nil {
		log.Printf("quest acceptance failed: %v", err)
		return fail("quest_unavailable")
	}
	summary, valid := protocol.BuildQuestSummary(s.Content, result.Progress)
	if !valid {
		return fail("invalid_quest_progress")
	}
	grantedItems, err := protocol.BuildInventorySummary(s.Content.Items(), result.GrantedItems)
	if err != nil {
		log.Printf("quest acceptance inventory projection failed: %v", err)
		return fail("quest_unavailable")
	}
	message := protocol.BuildQuestAcceptedMessage(
		payload.RequestID,
		summary,
		grantedItems,
		result.NewlyAccepted,
	)
	if result.NewlyAccepted {
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	return s.EnqueueJSON(client, message)
}

func (s *Server) handleInteractNPC(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.InteractNPCPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.EnqueueJSON(client, protocol.BuildNPCInteractionFailedMessage("", "", "invalid_payload"))
	}
	payload.RequestID = strings.TrimSpace(payload.RequestID)
	payload.PlacementID = strings.TrimSpace(payload.PlacementID)
	fail := func(reason string) error {
		return s.EnqueueJSON(client, protocol.BuildNPCInteractionFailedMessage(payload.RequestID, payload.PlacementID, reason))
	}
	if payload.RequestID == "" || len(payload.RequestID) > 128 || payload.PlacementID == "" || len(payload.PlacementID) > 128 {
		return fail("invalid_payload")
	}
	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return fail("player_not_in_world")
	}
	player, npc, playerFound, npcFound := s.State.PlayerNPCContext(
		playerID,
		payload.PlacementID,
	)
	if !playerFound {
		return fail("player_not_in_world")
	}
	if !npcFound {
		return fail("npc_not_found")
	}
	interactionService := interaction.Service{Registry: s.Content}
	npcDefinition, err := interactionService.Validate(player, npc)
	if err != nil {
		switch {
		case errors.Is(err, interaction.ErrNPCNotFound):
			return fail("npc_not_found")
		case errors.Is(err, interaction.ErrWrongZone):
			return fail("wrong_zone")
		case errors.Is(err, interaction.ErrOutOfRange):
			return fail("out_of_range")
		default:
			log.Printf("NPC interaction failed: %v", err)
			return fail("interaction_unavailable")
		}
	}

	applications, err := s.State.ApplyPlayerQuestActionFacts(playerID, s.Content, []questflow.ActionFact{{
		Type:  questflow.ActionFactNPCInteraction,
		NPCID: npc.NPCID,
	}})
	if err != nil {
		log.Printf("NPC quest flow failed: %v", err)
		return fail("interaction_unavailable")
	}
	if len(applications) > 0 {
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	player, _, playerFound, _ = s.State.PlayerNPCContext(
		playerID,
		payload.PlacementID,
	)
	if !playerFound {
		return fail("player_not_in_world")
	}

	result, err := interactionService.Resolve(npc, npcDefinition, player)
	if err != nil {
		log.Printf("NPC interaction resolution failed: %v", err)
		return fail("interaction_unavailable")
	}
	message, err := protocol.BuildNPCInteractionStartedMessage(payload.RequestID, result.NPC, result.Interaction)
	if err != nil {
		log.Printf("NPC interaction payload invariant failed: %v", err)
		return fail("interaction_unavailable")
	}
	return s.EnqueueJSON(client, message)
}

func (s *Server) handleCompleteQuest(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.CompleteQuestPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.EnqueueJSON(client, protocol.BuildQuestCompleteFailedMessage("", "", "invalid_payload"))
	}
	payload.RequestID = strings.TrimSpace(payload.RequestID)
	payload.QuestID = strings.TrimSpace(payload.QuestID)
	payload.PlacementID = strings.TrimSpace(payload.PlacementID)
	fail := func(reason string) error {
		return s.EnqueueJSON(client, protocol.BuildQuestCompleteFailedMessage(payload.RequestID, payload.QuestID, reason))
	}
	if payload.RequestID == "" || len(payload.RequestID) > 128 || payload.QuestID == "" || len(payload.QuestID) > 128 || payload.PlacementID == "" || len(payload.PlacementID) > 128 {
		return fail("invalid_payload")
	}
	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return fail("player_not_in_world")
	}
	definition, ok := s.Content.Quests().Get(payload.QuestID)
	if !ok {
		return fail("quest_not_found")
	}
	player, npc, playerFound, npcFound := s.State.PlayerNPCContext(
		playerID,
		payload.PlacementID,
	)
	if !playerFound {
		return fail("player_not_in_world")
	}
	if !npcFound {
		return fail("npc_not_found")
	}
	if definition.QuestGiverID != npc.NPCID {
		return fail("quest_giver_mismatch")
	}
	npcDefinition, ok := s.Content.NPCs().Get(npc.NPCID)
	if !ok {
		return fail("npc_not_found")
	}
	if player.ZoneID != npc.ZoneID {
		return fail("wrong_zone")
	}
	if world.DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return fail("out_of_range")
	}
	result, err := s.State.CompletePlayerQuest(
		playerID,
		s.Content,
		definition.QuestID,
		time.Now(),
	)
	if err != nil {
		log.Printf("quest completion failed: %v", err)
		return fail("quest_not_ready")
	}
	summary, valid := protocol.BuildQuestSummary(s.Content, result.Progress)
	if !valid {
		return fail("invalid_quest_progress")
	}
	var learnedSkill *protocol.LearnedSkillSummary
	if result.LearnedSkill != nil {
		learnedSkill = &protocol.LearnedSkillSummary{
			SkillID: definition.RewardLearnedSkill, Progress: *result.LearnedSkill,
			NewlyLearned: result.NewlyLearned,
		}
	}
	grantedItems := make([]protocol.QuestRewardItemSummary, 0, len(result.GrantedItems))
	for _, granted := range result.GrantedItems {
		item, ok := s.Content.Items().Get(granted.ItemID)
		if !ok {
			return fail("invalid_quest_progress")
		}
		grantedItems = append(grantedItems, protocol.QuestRewardItemSummary{
			ItemID:   item.ItemID,
			Name:     item.Name,
			Quantity: granted.Quantity,
		})
	}
	message := protocol.BuildQuestCompletedMessage(
		payload.RequestID,
		summary,
		result.RewardExperience,
		grantedItems,
		result.NewlyCompleted,
		learnedSkill,
	)
	if result.HasRealtimeFacts {
		s.publishPlayerRealtimeAlreadyHeld(
			result.RealtimeFacts,
			result.PublishSelf,
			result.PublishPublic,
		)
	}
	if result.NewlyCompleted {
		if result.CharacterLeveledUp {
			s.enqueueJSONToPlayerAlreadyHeld(playerID, protocol.CharacterLevelUpMessage{
				Type: "character_level_up",
				Payload: protocol.CharacterLevelUpPayload{
					Level: result.Player.CharacterLevel.Level,
				},
			})
		}
		if result.NewlyLearned && result.LearnedSkill != nil {
			s.enqueueJSONToPlayerAlreadyHeld(playerID, protocol.SkillLevelUpMessage{
				Type: "skill_level_up",
				Payload: protocol.SkillLevelUpPayload{
					SkillID: definition.RewardLearnedSkill,
					Level:   result.LearnedSkill.Level,
				},
			})
		}
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	return s.EnqueueJSON(client, message)
}

func (s *Server) handleEnterWorld(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	if !s.beginClientEnterWorld(client) {
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("entry already attempted"),
			websocket.StatusPolicyViolation,
			entryRejectedCloseReason,
		)
	}

	var playerID string

	if err := json.Unmarshal(payloadBytes, &playerID); err == nil {
		if s.PersistenceCoordinator != nil || s.GameSessionAuthorizer != nil {
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("authenticated session required"),
				websocket.StatusPolicyViolation,
				entryRejectedCloseReason,
			)
		}
		if !s.TrySetClientPlayerID(client, playerID) {
			return s.rejectDuplicatePlayerSession(client)
		}

		s.routePublicationMu.Lock()
		player, ok := s.State.PlayerCopy(playerID)
		if !ok {
			s.routePublicationMu.Unlock()
			s.ReleaseClientPlayerID(client)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("player not found"),
				websocket.StatusPolicyViolation,
				entryRejectedCloseReason,
			)
		}
		s.State.SetPlayerPositionBaseline(playerID, time.Now())
		copies, copiesErr := s.interestSnapshotCopies(player)
		generation, routeOK := s.beginClientRouteBootstrap(client, player.ZoneID)
		if copiesErr == nil && routeOK {
			copiesErr = s.registerBootstrapInterest(
				client,
				generation,
				copies,
			)
		}
		s.routePublicationMu.Unlock()
		if copiesErr != nil || !routeOK || copies.Player == nil {
			if copiesErr != nil {
				log.Printf("enter_world interest snapshot failed: %v", copiesErr)
			}
			s.invalidateClientRoute(client)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character could not enter the world"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}

		snapshot, err := s.buildWorldSnapshotFromCopies(copies)
		if err != nil {
			log.Printf("enter_world snapshot invariant failed: %v", err)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character could not enter the world"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}
		return s.admitSnapshotDrainBootstrapAndActivate(
			client,
			generation,
			snapshot,
		)
	}

	var payload protocol.EnterWorldPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid enter_world payload: %v", err)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("invalid enter_world payload"),
			websocket.StatusPolicyViolation,
			entryRejectedCloseReason,
		)
	}
	if payload.WorldRevision == "" ||
		s.WorldRevision == "" ||
		payload.WorldRevision != s.WorldRevision {
		return s.rejectEnterWorld(
			client,
			protocol.BuildTypedEnterWorldFailedMessage(
				protocol.EnterWorldFailureWorldRevisionMismatch,
				"client World Bundle revision does not match the server",
			),
			websocket.StatusPolicyViolation,
			entryRejectedCloseReason,
		)
	}

	if s.CharacterLoader == nil {
		log.Printf("enter_world failed: character loader is not configured")
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}

	if (s.PersistenceCoordinator == nil) != (s.GameSessionAuthorizer == nil) {
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}
	var grant *gameSessionGrant
	if s.GameSessionAuthorizer != nil {
		grant = s.checkGameSession(ctx, payload.CharacterID, payload.AccessToken)
		if grant == nil {
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("unauthorized"),
				websocket.StatusPolicyViolation,
				entryRejectedCloseReason,
			)
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, grant.validUntil)
		defer cancel()
	}

	if !s.TrySetClientPlayerID(client, payload.CharacterID) {
		return s.rejectDuplicatePlayerSession(client)
	}
	if s.PersistenceCoordinator != nil {
		if err := s.PersistenceCoordinator.ResolveBeforeEntry(payload.CharacterID); err != nil {
			s.ReleaseClientPlayerID(client)
			if errors.Is(err, persistence.ErrPersistencePending) {
				return s.rejectEnterWorld(
					client,
					protocol.BuildTypedEnterWorldFailedMessage(
						protocol.EnterWorldFailurePersistencePending,
						"character persistence is pending",
					),
					websocket.StatusTryAgainLater,
					persistencePendingReason,
				)
			}
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}
	}

	loadedRevision := int64(0)
	var player *world.RuntimePlayer
	var err error
	if loader, ok := s.CharacterLoader.(VersionedCharacterLoader); ok {
		loaded, loadErr := loader.LoadRuntimePlayerWithRevision(
			ctx,
			payload.CharacterID,
			payload.AccessToken,
		)
		if loadErr != nil {
			err = loadErr
		} else {
			player = loaded.Player
			loadedRevision = loaded.PersistenceRevision
		}
	} else {
		player, err = s.CharacterLoader.LoadRuntimePlayer(
			ctx,
			payload.CharacterID,
			payload.AccessToken,
		)
	}
	if err != nil {
		s.ReleaseClientPlayerID(client)
		log.Printf("enter_world failed. character=%s reason=%v", payload.CharacterID, err)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character could not be loaded"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}
	if s.shuttingDown.Load() {
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("server is shutting down"),
			websocket.StatusGoingAway,
			serverShutdownCloseReason,
		)
	}

	if player == nil || player.PlayerID != strings.TrimSpace(payload.CharacterID) {
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character identity mismatch"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}
	if err := world.ValidateRuntimePlayerSnapshot(s.Content, player); err != nil {
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character progress is incompatible with server content"),
			websocket.StatusPolicyViolation,
			entryRejectedCloseReason,
		)
	}
	if err := s.State.ValidatePlayerWorldPlacement(player); err != nil {
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage(
				"character world position is incompatible with the active world",
			),
			websocket.StatusPolicyViolation,
			entryRejectedCloseReason,
		)
	}

	var persistenceTicket persistence.PersistenceTicket
	if s.PersistenceCoordinator != nil {
		persistenceTicket, err = s.PersistenceCoordinator.ReserveEntry(
			player.PlayerID,
			loadedRevision,
		)
		if err != nil {
			s.ReleaseClientPlayerID(client)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}
		if err := s.State.InitializePlayerPersistence(player, loadedRevision); err != nil {
			_ = s.PersistenceCoordinator.AbortEntry(persistenceTicket)
			s.ReleaseClientPlayerID(client)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}
	}
	player.LastPositionUnix = time.Now().UnixMilli()
	s.routePublicationMu.Lock()
	if grant != nil && !grant.validAt(time.Now()) {
		s.routePublicationMu.Unlock()
		_ = s.PersistenceCoordinator.AbortEntry(persistenceTicket)
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("session authorization ended"),
			gameSessionEndedCloseCode,
			"session authorization ended",
		)
	}
	s.State.AddOrUpdatePlayer(player)
	if s.PersistenceCoordinator != nil {
		if err := s.PersistenceCoordinator.ActivateEntry(persistenceTicket); err != nil {
			_, _ = s.State.RemovePlayerForPersistence(player.PlayerID)
			s.routePublicationMu.Unlock()
			_ = s.PersistenceCoordinator.AbortEntry(persistenceTicket)
			s.ReleaseClientPlayerID(client)
			return s.rejectEnterWorld(
				client,
				protocol.BuildEnterWorldFailedMessage("character persistence is unavailable"),
				websocket.StatusInternalError,
				entryUnavailableReason,
			)
		}
	}
	if s.PersistenceCoordinator != nil && !s.authorizeClientPersistence(
		client, player.PlayerID, persistenceTicket,
	) {
		frozen, removed := s.State.RemovePlayerForPersistence(player.PlayerID)
		s.routePublicationMu.Unlock()
		if removed && s.PersistenceCoordinator != nil {
			_ = s.PersistenceCoordinator.DetachOnline(persistenceTicket, frozen)
		}
		s.ReleaseClientPlayerID(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character persistence authorization failed"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}
	copies, copiesErr := s.interestSnapshotCopies(*player)
	generation, routeOK := s.beginClientRouteBootstrap(client, player.ZoneID)
	if copiesErr == nil && routeOK {
		copiesErr = s.registerBootstrapInterest(
			client,
			generation,
			copies,
		)
	}
	s.routePublicationMu.Unlock()
	if copiesErr != nil || !routeOK || copies.Player == nil {
		if copiesErr != nil {
			log.Printf("enter_world interest snapshot failed: %v", copiesErr)
		}
		s.invalidateClientRoute(client)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character could not enter the world"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}

	snapshot, err := s.buildWorldSnapshotFromCopies(copies)
	if err != nil {
		log.Printf("enter_world snapshot invariant failed: %v", err)
		return s.rejectEnterWorld(
			client,
			protocol.BuildEnterWorldFailedMessage("character could not enter the world"),
			websocket.StatusInternalError,
			entryUnavailableReason,
		)
	}
	if err := s.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		snapshot,
	); err != nil {
		return err
	}
	if grant != nil {
		client.gameSession = &gameSocketSession{
			characterID: player.PlayerID,
			grant:       grant,
			updated:     make(chan struct{}, 1),
		}
		if !client.gameSession.permitsGameplay() {
			return s.endGameSocketSession(client)
		}
	}

	if world.IsOnlinePlayerZone(player.ZoneID) {
		s.BroadcastJSONToZoneExcept(player.ZoneID,
			player.PlayerID,
			protocol.BuildPlayerJoinedMessage(copies.Player),
		)
	}
	return nil
}

func (s *Server) visiblePlayerCopiesInZone(zoneID string, excludedPlayerID string) []world.RuntimePlayer {
	if !world.IsOnlinePlayerZone(zoneID) {
		return nil
	}

	return s.State.PlayerCopiesInZone(zoneID, excludedPlayerID)
}

func (s *Server) buildWorldSnapshotFromCopies(
	copies world.ZoneSnapshotCopies,
) (protocol.WorldSnapshotMessage, error) {
	if copies.Player == nil {
		return protocol.WorldSnapshotMessage{}, fmt.Errorf("world snapshot owner is missing")
	}
	facts := world.PlayerRealtimeFactsAt(
		*copies.Player,
		s.Content.Items(),
		copies.Player.ReplicationVersion.ChangedAtUnix,
	)
	return protocol.BuildWorldSnapshot(
		s.Content,
		copies.ZoneID,
		copies.Monsters,
		copies.NPCs,
		copies.LootContainers,
		&facts,
		copies.Players,
	)
}

func (s *Server) handleAdvanceRookGuardStage(ctx context.Context, client *Client) error {
	playerID := client.PlayerID
	if playerID == "" {
		return s.EnqueueJSON(client, protocol.BuildRookGuardStageTransitionFailedMessage("player not in world"))
	}

	s.routePublicationMu.Lock()
	previousRoute, suspended := s.suspendClientRoute(client)
	if !suspended {
		s.routePublicationMu.Unlock()
		return s.EnqueueJSON(
			client,
			protocol.BuildRookGuardStageTransitionFailedMessage("player route unavailable"),
		)
	}
	result := s.State.MovePlayerToZone(
		playerID,
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		world.RookGuardStageTwoStartPosition,
	)
	if !result.PlayerFound {
		restored := s.restoreClientRoute(client, previousRoute)
		s.routePublicationMu.Unlock()
		if !restored {
			s.terminalizeClientRoute(client, ErrClientRouteStale)
			return ErrClientRouteStale
		}
		return s.EnqueueJSON(client, protocol.BuildRookGuardStageTransitionFailedMessage("player not found"))
	}
	if !result.Accepted {
		restored := s.restoreClientRoute(client, previousRoute)
		s.routePublicationMu.Unlock()
		if !restored {
			s.terminalizeClientRoute(client, ErrClientRouteStale)
			return ErrClientRouteStale
		}
		return s.EnqueueJSON(client, protocol.BuildRookGuardStageTransitionFailedMessage(result.Reason))
	}

	if world.IsOnlinePlayerZone(result.PreviousZoneID) {
		s.broadcastJSONToZoneAlreadyHeld(result.PreviousZoneID,
			protocol.BuildPlayerLeftMessage(result.Departure),
		)
	}

	copies, copiesErr := s.interestSnapshotCopies(result.Player)
	generation, routeOK := s.beginClientRouteBootstrap(client, result.Player.ZoneID)
	if copiesErr == nil && routeOK {
		copiesErr = s.registerBootstrapInterest(
			client,
			generation,
			copies,
		)
	}
	s.routePublicationMu.Unlock()
	if copiesErr != nil || !routeOK || copies.Player == nil {
		s.terminalizeClientRoute(client, ErrClientRouteUnavailable)
		return ErrClientRouteUnavailable
	}

	snapshot, err := s.buildWorldSnapshotFromCopies(copies)
	if err != nil {
		log.Printf("RookGuard stage transition snapshot invariant failed: %v", err)
		s.terminalizeClientRoute(client, err)
		return err
	}
	if err := s.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		snapshot,
	); err != nil {
		return err
	}

	if world.IsOnlinePlayerZone(result.Player.ZoneID) {
		s.BroadcastJSONToZoneExcept(result.Player.ZoneID,
			result.Player.PlayerID,
			protocol.BuildPlayerJoinedMessage(&result.Player),
		)
	}

	return nil
}

func (s *Server) handleSaveAndLeaveWorld(ctx context.Context, client *Client) error {
	playerID, authorized, ticket, _ := s.persistenceBindingDetails(client)
	if playerID == "" {
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("player not in world"))
	}

	if !authorized || s.requirePersistenceAuthorization(client, playerID) != nil {
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("persistence is not authorized"))
	}

	s.routePublicationMu.RLock()
	persistenceSnapshot, removed := s.State.RemovePlayerForPersistence(playerID)
	if !removed {
		s.routePublicationMu.RUnlock()
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("player not found"))
	}

	if s.PersistenceCoordinator == nil {
		_, _ = s.State.RestorePlayerFromPersistence(persistenceSnapshot)
		s.routePublicationMu.RUnlock()
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
	}

	leaveTicket, err := s.PersistenceCoordinator.BeginLeave(ticket, persistenceSnapshot)
	if err != nil {
		_, restoreErr := s.State.RestorePlayerFromPersistence(persistenceSnapshot)
		s.routePublicationMu.RUnlock()
		if restoreErr != nil {
			_ = s.PersistenceCoordinator.DetachOnline(ticket, persistenceSnapshot)
			s.ReleaseClientPlayerID(client)
			return s.stopClientAfterDrain(
				client,
				websocket.StatusInternalError,
				"character persistence restore failed",
			)
		}
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
	}
	if world.IsOnlinePlayerZone(persistenceSnapshot.Player.ZoneID) {
		s.broadcastJSONToZoneExceptAlreadyHeld(
			persistenceSnapshot.Player.ZoneID,
			playerID,
			protocol.BuildPlayerLeftMessage(
				persistenceSnapshot.Removal,
			),
		)
	}
	s.routePublicationMu.RUnlock()
	waitTimeout := s.PersistenceSaveAndLeaveTimeout
	if waitTimeout <= 0 {
		waitTimeout = persistence.DefaultRuntimePersistenceConfig().SaveAndLeaveTimeout
	}
	waitContext, cancelWait := context.WithTimeout(ctx, waitTimeout)
	waitResult := s.PersistenceCoordinator.WaitLeave(waitContext, leaveTicket)
	cancelWait()

	switch waitResult.Outcome {
	case persistence.LeaveWaitPersisted:
		resolution := s.PersistenceCoordinator.ResolveLeave(
			leaveTicket,
			persistence.LeaveFallbackDetach,
		)
		if resolution.Outcome != persistence.LeaveAlreadyCompleted {
			return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
		}
	case persistence.LeaveWaitTerminalFailure, persistence.LeaveWaitCancelled:
		fallback := persistence.LeaveFallbackRestore
		if s.shuttingDown.Load() || ctx.Err() != nil {
			fallback = persistence.LeaveFallbackDetach
		}
		s.routePublicationMu.RLock()
		resolution := s.PersistenceCoordinator.ResolveLeave(
			leaveTicket,
			fallback,
		)
		if resolution.Outcome == persistence.LeaveRestored &&
			resolution.HasRestoredPlayer &&
			world.IsOnlinePlayerZone(resolution.RestoredPlayer.ZoneID) {
			s.broadcastJSONToZoneExceptAlreadyHeld(
				resolution.RestoredPlayer.ZoneID,
				playerID,
				protocol.BuildPlayerJoinedMessage(
					&resolution.RestoredPlayer,
				),
			)
		}
		s.routePublicationMu.RUnlock()
		switch resolution.Outcome {
		case persistence.LeaveRestored:
			return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
		case persistence.LeaveAlreadyCompleted:
			// The store acknowledgement won the timeout race.
		case persistence.LeaveAlreadyDetached:
			return s.stopClientAfterDrain(
				client,
				websocket.StatusTryAgainLater,
				entryUnavailableReason,
			)
		case persistence.LeaveTerminalReserved:
			client.AbortDelivery(
				errors.New("character persistence conflict"),
				websocket.StatusInternalError,
				"character persistence conflict",
			)
			s.invalidateClientRoute(client)
			s.stopClientReader(client)
			return errStopReadingAfterDrain
		default:
			return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
		}
	case persistence.LeaveWaitDetached:
		return s.stopClientAfterDrain(
			client,
			websocket.StatusTryAgainLater,
			entryUnavailableReason,
		)
	default:
		return s.EnqueueJSON(client, protocol.BuildSaveAndLeaveWorldFailedMessage("character persistence is unavailable"))
	}

	s.ReleaseClientPlayerID(client)
	log.Printf("save_and_leave_world success. player=%s", playerID)
	return s.enqueueTerminalResponse(
		client,
		protocol.BuildSaveAndLeaveWorldSucceededMessage(),
		websocket.StatusNormalClosure,
		"",
	)
}

func (s *Server) rejectDuplicatePlayerSession(client *Client) error {
	return s.rejectEnterWorld(
		client,
		protocol.BuildEnterWorldFailedMessage(duplicateSessionCloseReason),
		websocket.StatusPolicyViolation,
		duplicateSessionCloseReason,
	)
}

func (s *Server) handlePlayerPosition(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.PlayerPositionPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid player_position payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("position update before enter_world")
		return
	}

	result := s.State.UpdatePlayerPosition(
		playerID,
		world.Position{
			X: payload.X,
			Y: payload.Y,
		},
		world.PlayerPositionValidationOptions{
			ValidateSpeed: s.ValidatePlayerMovementSpeed,
		},
		s.Content,
	)

	if !result.PlayerFound {
		log.Printf("position update for unknown player: %s", playerID)
		return
	}

	if result.Accepted {
		if result.QuestProgressionError != nil {
			log.Printf("movement quest progression failed: %v", result.QuestProgressionError)
		}
		s.sendLevelUpNotificationsAlreadyHeld(playerID, 0, result.SkillLevelChange)
		if result.PrivateRefresh {
			s.enqueueJSONToPlayerAlreadyHeld(
				playerID,
				protocol.BuildCharacterRefreshRequiredMessage(),
			)
		}
		if result.SkillLevelChange != nil {
			s.enqueueJSONToPlayerAlreadyHeld(
				playerID,
				protocol.BuildSelfPlayerStateMessage(result.RealtimeFacts),
			)
		}
		if world.IsOnlinePlayerZone(result.Player.ZoneID) {
			s.reconcileViewerAlreadyHeld(client, result.Player)
			s.broadcastJSONToZoneExceptAlreadyHeld(result.Player.ZoneID,
				result.Player.PlayerID,
				protocol.BuildPublicPlayerStateMessage(result.Player),
			)
		}
		return
	}

	log.Printf(
		"position correction. player=%s reason=%s x=%.2f y=%.2f",
		playerID,
		result.Reason,
		result.CorrectedPosition.X,
		result.CorrectedPosition.Y,
	)

	if err := s.EnqueueJSON(client, protocol.BuildPlayerPositionCorrectionMessage(
		playerID,
		result.CorrectedPosition,
		result.Reason,
	),
	); err != nil {
		log.Printf("player correction enqueue rejected: %v", err)
	}
}

func (s *Server) handleSelectTarget(client *Client, payloadBytes json.RawMessage) {
	var payload protocol.SelectTargetPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid select_target payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("select_target before enter_world")
		return
	}

	s.routePublicationMu.Lock()
	defer s.routePublicationMu.Unlock()
	player, exists := s.State.PlayerCopy(playerID)
	if !exists {
		log.Printf("failed to select target for missing player: %s", playerID)
		return
	}
	if world.IsOnlinePlayerZone(player.ZoneID) &&
		s.clientUsesInterest(client) &&
		!s.visibleToClient(client, deliveryMonster, payload.TargetID) {
		s.deliveryMetrics.nonvisibleActionsRejected.Add(1)
		log.Printf(
			"failed to select nonvisible target. player=%s target=%s",
			playerID,
			payload.TargetID,
		)
		return
	}
	if !s.State.SetPlayerTarget(playerID, payload.TargetID) {
		log.Printf("failed to select target. player=%s target=%s", playerID, payload.TargetID)
		return
	}

	log.Printf("player %s selected target %s", playerID, payload.TargetID)
}

func (s *Server) handleClearTarget(client *Client, payloadBytes json.RawMessage) {
	var payload protocol.ClearTargetPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid clear_target payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("clear_target before enter_world")
		return
	}
	if !s.State.ClearPlayerTarget(playerID) {
		log.Printf("failed to clear target. player=%s", playerID)
		return
	}

	log.Printf("player %s cleared target", playerID)
}

func (s *Server) handlePickupLoot(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.PickupLootPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid pickup_loot payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("pickup_loot before enter_world")
		return
	}
	if player, exists := s.State.PlayerCopy(playerID); exists &&
		world.IsOnlinePlayerZone(player.ZoneID) &&
		s.clientUsesInterest(client) &&
		!s.visibleToClient(client, deliveryLoot, payload.ContainerID) {
		s.deliveryMetrics.nonvisibleActionsRejected.Add(1)
		log.Printf(
			"pickup_loot ignored for nonvisible container. player=%s container=%s",
			playerID,
			payload.ContainerID,
		)
		return
	}

	result := s.State.PickupLoot(
		playerID,
		payload.ContainerID,
		payload.ItemInstanceID,
		payload.PickupAll,
	)

	if !result.PickedUp {
		log.Printf(
			"pickup_loot ignored. player=%s container=%s item=%s pickupAll=%t",
			playerID,
			payload.ContainerID,
			payload.ItemInstanceID,
			payload.PickupAll,
		)
		return
	}

	log.Printf(
		"pickup_loot success. player=%s container=%s item=%s pickupAll=%t",
		playerID,
		payload.ContainerID,
		payload.ItemInstanceID,
		payload.PickupAll,
	)

	if result.UpdatedContainer != nil {
		s.broadcastJSONToZoneAlreadyHeld(
			result.ZoneID,
			protocol.BuildLootContainerUpdatedMessage(result.UpdatedContainer),
		)
	}

	if result.RemovedContainerID != "" {
		s.broadcastJSONToZoneAlreadyHeld(
			result.ZoneID,
			protocol.BuildLootContainerRemovedMessage(result.Removal),
		)
	}
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildCharacterRefreshRequiredMessage(),
	)
}

func (s *Server) handleSpendMagicSpecializationPoint(
	ctx context.Context,
	client *Client,
	payloadBytes json.RawMessage,
) {
	var payload protocol.SpendMagicSpecializationPointPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid spend_magic_specialization_point payload: %v", err)
		_ = s.EnqueueJSON(client, protocol.BuildMagicSpecializationPointSpendFailedMessage("invalid payload"))
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("spend_magic_specialization_point before enter_world")
		_ = s.EnqueueJSON(client, protocol.BuildMagicSpecializationPointSpendFailedMessage("player not in world"))
		return
	}

	result := s.State.SpendMagicSpecializationPoint(
		playerID,
		magic.MarkID(payload.ElementMarkID),
		magic.MarkID(payload.SpecializationMarkID),
	)
	if !result.Spent {
		log.Printf(
			"spend_magic_specialization_point failed. player=%s element=%s specialization=%s reason=%s",
			playerID,
			payload.ElementMarkID,
			payload.SpecializationMarkID,
			result.Reason,
		)
		_ = s.EnqueueJSON(client, protocol.BuildMagicSpecializationPointSpendFailedMessage(result.Reason))
		return
	}

	log.Printf(
		"spend_magic_specialization_point success. player=%s element=%s specialization=%s depth=%d points=%d",
		playerID,
		payload.ElementMarkID,
		payload.SpecializationMarkID,
		result.Path.Depth,
		result.SpecializationPoints,
	)
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildCharacterRefreshRequiredMessage(),
	)
}

func (s *Server) handleCreateSpell(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.CreateSpellPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid create_spell payload: %v", err)
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage("", "invalid create_spell payload", 0))
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("create_spell before enter_world")
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage("", "player not in world", 0))
	}

	creation := s.State.BeginPlayerSpellCreation(
		playerID,
		payload.ManaCharged,
		s.Content.Items(),
	)
	if !creation.PlayerFound {
		log.Printf("create_spell failed. player not found: %s", playerID)
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage(playerID, "player not found", 0))
	}
	if creation.CooldownActive {
		log.Printf("create_spell failed. player=%s reason=spell cooldown", playerID)
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage(
			playerID,
			"spell cooldown",
			creation.NextSpellCastUnix,
		),
		)
	}

	request := magic.SpellBuildRequest{
		PlayerID: playerID,
		Path: magic.SpellPath{
			Element:        magic.MarkID(payload.Path.Element),
			Specialization: magic.MarkID(payload.Path.Specialization),
			Aim:            magic.MarkID(payload.Path.Aim),
			ExtraEffect:    magic.MarkID(payload.Path.ExtraEffect),
		},
		ManaCharged: creation.ManaSpent,
		MagicLevel:  creation.MagicLevel,
	}

	result, err := magic.BuildPreparedSpell(request, creation.CharacterMagic)
	if err != nil {
		failure := s.State.FailPlayerSpellCreation(
			playerID,
			creation.ManaSpent,
			s.Content.Items(),
		)
		log.Printf("create_spell failed. player=%s reason=%v", playerID, err)
		s.publishSpellCreationFailureAlreadyHeld(failure, playerID)
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage(
			playerID,
			err.Error(),
			0,
		),
		)
	}

	success := s.State.CompletePlayerSpellCreation(playerID, result.PreparedSpell)
	if !success.PlayerFound {
		failure := s.State.FailPlayerSpellCreation(
			playerID,
			creation.ManaSpent,
			s.Content.Items(),
		)
		log.Printf("create_spell failed. could not store prepared spell. player=%s", playerID)
		s.publishSpellCreationFailureAlreadyHeld(failure, playerID)
		return s.EnqueueJSON(client, protocol.BuildSpellCreationFailedMessage(
			playerID,
			"could not store prepared spell",
			0,
		),
		)
	}

	log.Printf(
		"create_spell success. player=%s spell=%s mana_spent=%d damage=%d-%d healing=%d-%d",
		playerID,
		result.PreparedSpell.SpellID,
		creation.ManaSpent,
		result.PreparedSpell.DamageMin,
		result.PreparedSpell.DamageMax,
		result.PreparedSpell.HealingMin,
		result.PreparedSpell.HealingMax,
	)

	if creation.HasRealtimeFacts {
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildSelfPlayerStateMessage(creation.RealtimeFacts),
		)
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	return s.EnqueueJSON(client, protocol.BuildSpellCreatedMessage(
		playerID,
		result.PreparedSpell,
		success.NextSpellCastUnix,
	),
	)
}

func (s *Server) publishSpellCreationFailureAlreadyHeld(
	failure world.SpellCreationFailureResult,
	playerID string,
) {
	if !failure.HasRealtimeFacts {
		return
	}
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildSelfPlayerStateMessage(failure.RealtimeFacts),
	)
	if failure.PublishPublic {
		s.broadcastJSONToZoneExceptAlreadyHeld(
			failure.ZoneID,
			playerID,
			protocol.BuildPublicPlayerStateMessage(failure.RealtimeFacts.Player),
		)
	}
	if failure.AppliedDamage > 0 {
		player := failure.RealtimeFacts.Player
		s.broadcastJSONToZoneAlreadyHeld(
			failure.ZoneID,
			protocol.BuildSpellResultMessage(protocol.SpellResultPayload{
				EventKind:      "backlash",
				SourceKind:     "spell",
				TargetID:       playerID,
				TargetKind:     "player",
				SourcePosition: player.Position,
				TargetPosition: player.Position,
				Amount:         failure.AppliedDamage,
				Killed:         failure.PlayerKilled,
			}),
		)
	}
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildCharacterRefreshRequiredMessage(),
	)
}

func (s *Server) handleCastSpell(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.SpellCastPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid spell_cast payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("spell_cast before enter_world")
		return
	}

	outcome, casted := combat.ProcessPreparedSpellCast(s.State, s.Content, playerID)
	if !casted {
		log.Printf("spell_cast ignored. player=%s", playerID)
		return
	}

	s.enqueueJSONToPlayerAlreadyHeld(
		outcome.PlayerID,
		protocol.BuildSpellCastSucceededMessage(
			outcome.PlayerID,
			outcome.SpellID,
			outcome.NextSpellCastUnix,
		),
	)
	for _, publication := range outcome.Players {
		s.publishPlayerRealtimeAlreadyHeld(
			publication.Facts,
			publication.PublishToSelf,
			publication.PublishToPublic,
		)
	}
	if outcome.PrivateRefresh {
		s.enqueueJSONToPlayerAlreadyHeld(
			outcome.PlayerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	if len(outcome.Monsters) > 0 {
		s.broadcastLatestMonsterStateAlreadyHeld(
			outcome.ZoneID,
			protocol.BuildMonsterStateMessage(outcome.Monsters),
		)
	}
	for _, presentation := range outcome.Presentations {
		s.broadcastJSONToZoneAlreadyHeld(
			outcome.ZoneID,
			protocol.BuildSpellResultMessage(presentation),
		)
	}

	for index := range outcome.Loot {
		container := outcome.Loot[index]
		s.broadcastJSONToZoneAlreadyHeld(outcome.ZoneID,
			protocol.BuildLootContainerSpawnedMessage(&container),
		)
	}

	s.sendLevelUpNotificationsAlreadyHeld(outcome.PlayerID,
		characterLevelFromPublications(
			outcome.Players,
			outcome.PlayerID,
			outcome.CharacterLeveledUp,
		),
		outcome.SkillLevelChange,
	)
}
