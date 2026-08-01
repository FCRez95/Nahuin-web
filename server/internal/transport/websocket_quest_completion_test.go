package transport

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type blockingCharacterSaver struct {
	started chan world.RuntimePlayer
	release chan struct{}
}

func (saver *blockingCharacterSaver) SaveRuntimePlayer(ctx context.Context, player *world.RuntimePlayer) error {
	select {
	case saver.started <- copyTransportTestPlayer(player):
	default:
	}
	select {
	case <-saver.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (saver *blockingCharacterSaver) ValidateRuntimeSnapshot(world.PlayerPersistenceSnapshot) error {
	return nil
}

func (saver *blockingCharacterSaver) SaveRuntimeSnapshot(
	ctx context.Context,
	request persistence.SaveRuntimeSnapshotRequest,
) (persistence.SaveRuntimePlayerResult, error) {
	if err := saver.SaveRuntimePlayer(ctx, &request.Snapshot.Player); err != nil {
		return persistence.SaveRuntimePlayerResult{}, err
	}
	return persistence.SaveRuntimePlayerResult{
		PersistedRevision: request.Snapshot.Revision,
		Applied:           true,
		Covered:           true,
	}, nil
}

func TestQuestOneProgressesAndCompletesWithoutSavingUntilSaveAndLeave(t *testing.T) {
	active := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
	saver := &recordingCharacterSaver{}
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardCrysPosition)
	player.Quests = []character.QuestProgress{active}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	configureTestPersistence(t, server, saver)
	server.ValidatePlayerMovementSpeed = false
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()
	markTestPlayerDirty(server, "player")

	sendNPCInteraction(t, conn, "crys", testNPCPlacementID(content.NPCIDRookGuardCrys))
	readCharacterRefresh(t, conn)
	var information protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &information)
	if information.Payload.Interaction.Type != content.NPCInteractionTypeInformationDialogue {
		t.Fatalf("Crys did not open information dialogue: %+v", information)
	}
	progress, _ := server.State.PlayerQuestProgress("player", active.QuestID)
	if progress.Requirements[0].CurrentCount != 1 || progress.Status != character.QuestStatusActive {
		t.Fatalf("Crys did not progress runtime quest: %+v", progress)
	}

	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type:    "player_position",
		Payload: mustRaw(t, protocol.PlayerPositionPayload{X: 9, Y: 5}),
	}); err != nil {
		t.Fatal(err)
	}
	sendNPCInteraction(t, conn, "crystal", testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal))
	readCharacterRefresh(t, conn)
	var readyDialogue protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &readyDialogue)
	progress, _ = server.State.PlayerQuestProgress("player", active.QuestID)
	if progress.Status != character.QuestStatusReadyToTurnIn || progress.Requirements[1].CurrentCount != 1 {
		t.Fatalf("Crystal did not gate and progress return: %+v", progress)
	}

	sendCompleteQuest(t, conn, "complete-one")
	var refresh protocol.Message
	readJSON(t, conn, &refresh)
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("completion did not invalidate private summary: %+v", refresh)
	}
	var completed protocol.QuestCompletedMessage
	readJSON(t, conn, &completed)
	if completed.Payload.Quest.Status != character.QuestStatusCompleted ||
		completed.Payload.RewardExperience != 25 ||
		!completed.Payload.NewlyCompleted ||
		completed.Payload.LearnedSkill != nil {
		t.Fatalf("unexpected completion: %+v", completed)
	}
	sendCompleteQuest(t, conn, "complete-replay")
	readJSON(t, conn, &completed)
	if completed.Payload.RewardExperience != 0 || completed.Payload.NewlyCompleted {
		t.Fatalf("completion replay reported duplicate applied reward: %+v", completed)
	}
	saver.mu.Lock()
	if len(saver.snapshots) != 0 {
		t.Fatal("gameplay invoked the full saver")
	}
	saver.mu.Unlock()

	server.clientsMu.RLock()
	saveSession := server.playerClients["player"]
	server.clientsMu.RUnlock()
	if saveSession == nil {
		t.Fatal("save session was not registered")
	}
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "save_and_leave_world"}); err != nil {
		t.Fatal(err)
	}
	var saved protocol.SaveAndLeaveWorldSucceededMessage
	readJSON(t, conn, &saved)
	if saved.Type != "save_and_leave_world_succeeded" {
		t.Fatalf("unexpected save response: %+v", saved)
	}
	closeContext, cancelClose := context.WithTimeout(context.Background(), time.Second)
	defer cancelClose()
	err := wsjson.Read(closeContext, conn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusNormalClosure {
		t.Fatalf("save close status = %v (error %v), want StatusNormalClosure", status, err)
	}
	if !server.clientReaderStopRequested(saveSession) {
		t.Fatal("successful save did not stop the session reader")
	}
	saver.mu.Lock()
	defer saver.mu.Unlock()
	if len(saver.snapshots) != 1 ||
		len(saver.snapshots[0].Quests) != 1 ||
		saver.snapshots[0].Quests[0].Status != character.QuestStatusCompleted ||
		saver.snapshots[0].CharacterLevel.CurrentExperience != 25 {
		t.Fatalf("save did not capture the complete durable projection: %+v", saver.snapshots)
	}
}

func TestBrotherQuestCompletionProjectsCoinRewardDeltaAndReplayArray(t *testing.T) {
	server := newTestServer(t)
	brotherPlacementID := testNPCPlacementID(
		content.NPCIDRookGuardDualWieldingInstructorBrother,
	)
	server.State.NPCs[brotherPlacementID] = &world.RuntimeNPC{
		PlacementID: brotherPlacementID,
		NPCID:       content.NPCIDRookGuardDualWieldingInstructorBrother,
		ZoneID:      world.ZoneRookGuard2,
		Position:    world.Position{X: 1, Y: 1},
		BodyRadius:  .35,
	}
	player := validTransportPlayer(
		"player",
		world.ZoneRookGuard2,
		world.Position{X: 1, Y: 1},
	)
	definition, _ := server.Content.Quests().Get(content.QuestIDRookGuardBrothersErrand)
	player.Quests = []character.QuestProgress{readyTransportQuestProgress(
		definition,
		time.UnixMilli(1_700_000_000_000),
	)}
	server.CharacterLoader = questTestLoader{
		players: map[string]*world.RuntimePlayer{"player": player},
	}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendBrotherQuestCompletion(t, conn, "complete")
	readCharacterRefresh(t, conn)
	var completed protocol.QuestCompletedMessage
	readJSON(t, conn, &completed)
	if !completed.Payload.NewlyCompleted ||
		completed.Payload.RewardExperience != 25 ||
		len(completed.Payload.GrantedItems) != 1 ||
		completed.Payload.GrantedItems[0] != (protocol.QuestRewardItemSummary{
			ItemID:   content.ItemIDDualCoin,
			Name:     "Dual Coin",
			Quantity: 1,
		}) {
		t.Fatalf("unexpected brother completion: %+v", completed)
	}
	after, _ := server.State.PlayerCopy("player")
	if len(after.Inventory) != 1 ||
		after.Inventory[0].ItemID != content.ItemIDDualCoin ||
		after.Inventory[0].Quantity != 1 {
		t.Fatalf("brother completion did not grant coin: %+v", after)
	}

	sendBrotherQuestCompletion(t, conn, "replay")
	readJSON(t, conn, &completed)
	if completed.Payload.NewlyCompleted ||
		completed.Payload.RewardExperience != 0 ||
		completed.Payload.GrantedItems == nil ||
		len(completed.Payload.GrantedItems) != 0 {
		t.Fatalf("brother completion replay duplicated reward: %+v", completed)
	}
	afterReplay, _ := server.State.PlayerCopy("player")
	if len(afterReplay.Inventory) != 1 || afterReplay.Inventory[0].Quantity != 1 {
		t.Fatalf("brother completion replay changed inventory: %+v", afterReplay.Inventory)
	}
}

func TestEnterWorldStartsMovementValidationFromARealTimestamp(t *testing.T) {
	for _, test := range []struct {
		name  string
		enter func(*testing.T, *Server, string) *websocket.Conn
	}{
		{
			name: "authenticated",
			enter: func(t *testing.T, server *Server, baseURL string) *websocket.Conn {
				player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
				player.Quests = []character.QuestProgress{
					canonicalRunningQuestProgress(),
				}
				server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
				return dialAndEnter(t, baseURL, "player")
			},
		},
		{
			name: "legacy",
			enter: func(t *testing.T, server *Server, baseURL string) *websocket.Conn {
				player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
				player.Quests = []character.QuestProgress{
					canonicalRunningQuestProgress(),
				}
				server.State.AddOrUpdatePlayer(player)
				return dialLegacyAndEnter(t, baseURL, "player")
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := test.enter(t, server, httpServer.URL)
			defer conn.CloseNow()

			entered, found := server.State.PlayerCopy("player")
			if !found || entered.LastPositionUnix <= 0 {
				t.Fatalf("entry did not establish movement baseline: %+v", entered)
			}
			if err := wsjson.Write(context.Background(), conn, protocol.Message{
				Type: "player_position", Payload: mustRaw(t, protocol.PlayerPositionPayload{X: 9, Y: 5}),
			}); err != nil {
				t.Fatal(err)
			}
			var correction protocol.PlayerPositionCorrectionMessage
			readJSON(t, conn, &correction)
			if correction.Type != "player_position_correction" ||
				correction.Payload.Reason != world.PlayerPositionCorrectionMovementTooFast {
				t.Fatalf("first oversized update was not rejected: %+v", correction)
			}
			after, _ := server.State.PlayerCopy("player")
			if after.Position != world.RookGuardStageTwoStartPosition ||
				after.RunningDistanceRemainder != 0 ||
				after.Quests[0].Requirements[0].CurrentCount != 0 ||
				after.Quests[0].Requirements[0].PartialCount != 0 {
				t.Fatalf("rejected first update changed durable gameplay state: %+v", after)
			}
		})
	}
}

func TestSaveAndLeaveFailureReattachesExactDetachedPlayer(t *testing.T) {
	active := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
	saver := &recordingCharacterSaver{err: context.DeadlineExceeded}
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
	player.Quests = []character.QuestProgress{active}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	configureTestPersistence(t, server, saver)
	observer := validTransportPlayer(
		"observer",
		world.ZoneRookGuard2,
		world.Position{X: 2, Y: 2},
	)
	server.State.AddOrUpdatePlayer(observer)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	observerConn := dialLegacyAndEnter(t, httpServer.URL, observer.PlayerID)
	defer observerConn.CloseNow()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()
	var initialJoin protocol.PlayerStateMessage
	readJSON(t, observerConn, &initialJoin)
	if initialJoin.Type != "player_joined" ||
		initialJoin.Payload.PlayerID != player.PlayerID {
		t.Fatalf("initial observer event = %+v", initialJoin)
	}
	markTestPlayerDirty(server, "player")

	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "save_and_leave_world"}); err != nil {
		t.Fatal(err)
	}
	var failed protocol.SaveAndLeaveWorldFailedMessage
	readJSON(t, conn, &failed)
	if failed.Type != "save_and_leave_world_failed" {
		t.Fatalf("unexpected failure: %+v", failed)
	}
	var left protocol.PlayerLeftMessage
	readJSON(t, observerConn, &left)
	if left.Type != "player_left" || left.Payload.PlayerID != player.PlayerID {
		t.Fatalf("save removal event = %+v", left)
	}
	var restored protocol.PlayerStateMessage
	readJSON(t, observerConn, &restored)
	if restored.Type != "player_joined" ||
		restored.Payload.PlayerID != player.PlayerID ||
		restored.Payload.Revision <= left.Payload.Revision {
		t.Fatalf("save restoration event = %+v", restored)
	}
	reattached, found := server.State.PlayerCopy("player")
	if !found || len(reattached.Quests) != 1 || reattached.Quests[0].AcceptedAtUnix != active.AcceptedAtUnix {
		t.Fatalf("failed save did not reattach exact snapshot: %+v found=%v", reattached, found)
	}
	if playerID, authorized := server.persistenceBinding(server.playerClients["player"]); playerID != "player" || !authorized {
		t.Fatalf("failed save released binding: player=%q authorized=%v", playerID, authorized)
	}
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "ping"}); err != nil {
		t.Fatalf("failed live leave stopped the reader: %v", err)
	}
	var pong protocol.Message
	readJSON(t, conn, &pong)
	if pong.Type != "pong" {
		t.Fatalf("failed live leave response = %q, want pong", pong.Type)
	}
}

func TestSaveAndLeaveDetachesBeforeSaverAndRejectsConcurrentMutation(t *testing.T) {
	saver := &blockingCharacterSaver{started: make(chan world.RuntimePlayer, 1), release: make(chan struct{})}
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	configureTestPersistence(t, server, saver)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()
	markTestPlayerDirty(server, "player")

	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "save_and_leave_world"}); err != nil {
		t.Fatal(err)
	}
	var persisted world.RuntimePlayer
	select {
	case persisted = <-saver.started:
	case <-time.After(time.Second):
		t.Fatal("saver did not receive detached snapshot")
	}
	if _, found := server.State.PlayerCopy("player"); found {
		t.Fatal("player remained mutable while saver was running")
	}
	definition, _ := server.Content.Quests().Get(content.QuestIDRookGuardFirstStepsBeyondStone)
	if _, err := server.State.AcceptPlayerQuest("player", server.Content, definition, time.Now()); err == nil {
		t.Fatal("concurrent gameplay mutation succeeded after detachment")
	}
	close(saver.release)
	var saved protocol.SaveAndLeaveWorldSucceededMessage
	readJSON(t, conn, &saved)
	if len(persisted.Quests) != 0 {
		t.Fatalf("detached snapshot changed during save: %+v", persisted.Quests)
	}
}

func TestUnexpectedDisconnectPersistsFinalRuntimeState(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player": validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition),
	}}
	configureTestPersistence(t, server, saver)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	sendQuestRequest(t, conn, map[string]any{"requestId": "accept", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal)})
	readCharacterRefresh(t, conn)
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, conn, &accepted)
	conn.CloseNow()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, found := server.State.PlayerCopy("player"); !found {
			break
		}
		time.Sleep(time.Millisecond)
	}
	for time.Now().Before(deadline) {
		saver.mu.Lock()
		saved := len(saver.snapshots)
		saver.mu.Unlock()
		if saved == 1 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("unexpected disconnect did not persist exactly one final snapshot")
}

func TestInstructorCompletionProjectsLearnedSkillAndReplayEffects(t *testing.T) {
	server := newTestServer(t)
	supportPlacementID := testNPCPlacementID(
		content.NPCIDRookGuardSupportSkillsInstructor,
	)
	server.State.NPCs[supportPlacementID] = &world.RuntimeNPC{
		PlacementID: supportPlacementID,
		NPCID:       content.NPCIDRookGuardSupportSkillsInstructor, ZoneID: world.ZoneRookGuard2,
		Position: world.Position{X: 1, Y: 1}, BodyRadius: .35,
	}
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 1, Y: 1})
	player.Quests = []character.QuestProgress{{
		QuestID: content.QuestIDRookGuardRunningInitiation, Status: character.QuestStatusReadyToTurnIn,
		AcceptedAtUnix: 1_700_000_000_000,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: "travel_200_world_units", CurrentCount: 200, RequiredCount: 200, SequenceIndex: 0},
			{RequirementID: "return_to_support_skills_instructor", CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
		},
	}}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendInstructorCompletion(t, conn, "complete")
	messages := make(map[string]json.RawMessage, 4)
	for range 4 {
		var message protocol.Message
		readJSON(t, conn, &message)
		messages[message.Type] = message.Payload
	}
	var selfState protocol.SelfPlayerStateMessage
	selfState.Type = "self_player_state"
	if err := json.Unmarshal(
		messages["self_player_state"],
		&selfState.Payload,
	); err != nil {
		t.Fatal(err)
	}
	if selfState.Type != "self_player_state" {
		t.Fatalf("instructor completion self state = %+v", selfState)
	}
	var skillCue protocol.SkillLevelUpMessage
	skillCue.Type = "skill_level_up"
	if err := json.Unmarshal(
		messages["skill_level_up"],
		&skillCue.Payload,
	); err != nil {
		t.Fatal(err)
	}
	if skillCue.Type != "skill_level_up" ||
		skillCue.Payload.SkillID != content.SkillIDRunning ||
		skillCue.Payload.Level != 1 {
		t.Fatalf("instructor completion skill cue = %+v", skillCue)
	}
	if _, exists := messages["character_refresh_required"]; !exists {
		t.Fatal("instructor completion omitted character refresh")
	}
	var completed protocol.QuestCompletedMessage
	completed.Type = "quest_completed"
	if err := json.Unmarshal(
		messages["quest_completed"],
		&completed.Payload,
	); err != nil {
		t.Fatal(err)
	}
	if !completed.Payload.NewlyCompleted || completed.Payload.RewardExperience != 25 ||
		completed.Payload.LearnedSkill == nil ||
		completed.Payload.LearnedSkill.SkillID != content.SkillIDRunning ||
		!completed.Payload.LearnedSkill.NewlyLearned ||
		completed.Payload.LearnedSkill.Progress.Level != 1 {
		t.Fatalf("unexpected instructor completion: %+v", completed.Payload)
	}

	sendInstructorCompletion(t, conn, "replay")
	readJSON(t, conn, &completed)
	if completed.Payload.NewlyCompleted || completed.Payload.RewardExperience != 0 ||
		completed.Payload.LearnedSkill == nil ||
		completed.Payload.LearnedSkill.NewlyLearned ||
		completed.Payload.LearnedSkill.Progress.Level != 1 {
		t.Fatalf("completion replay duplicated effects: %+v", completed.Payload)
	}
}

func sendBrotherQuestCompletion(t *testing.T, conn *websocket.Conn, requestID string) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "complete_quest",
		Payload: mustRaw(t, protocol.CompleteQuestPayload{
			RequestID:   requestID,
			QuestID:     content.QuestIDRookGuardBrothersErrand,
			PlacementID: "rookguard_dual_wielding_instructor_brother_1",
		}),
	}); err != nil {
		t.Fatal(err)
	}
}

func readyTransportQuestProgress(
	definition content.QuestDefinition,
	acceptedAt time.Time,
) character.QuestProgress {
	requirements := make([]character.QuestRequirementProgress, len(definition.Requirements))
	for index, requirement := range definition.Requirements {
		requirements[index] = character.QuestRequirementProgress{
			RequirementID: requirement.RequirementID,
			CurrentCount:  requirement.RequiredCount,
			RequiredCount: requirement.RequiredCount,
			SequenceIndex: index,
		}
	}
	return character.QuestProgress{
		QuestID:        definition.QuestID,
		Status:         character.QuestStatusReadyToTurnIn,
		Requirements:   requirements,
		AcceptedAtUnix: acceptedAt.UnixMilli(),
	}
}

func sendInstructorCompletion(t *testing.T, conn *websocket.Conn, requestID string) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "complete_quest",
		Payload: mustRaw(t, protocol.CompleteQuestPayload{
			RequestID:   requestID,
			QuestID:     content.QuestIDRookGuardRunningInitiation,
			PlacementID: "rookguard_support_skills_instructor_1",
		}),
	}); err != nil {
		t.Fatal(err)
	}
}

func sendCompleteQuest(t *testing.T, conn *websocket.Conn, requestID string) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "complete_quest",
		Payload: mustRaw(t, protocol.CompleteQuestPayload{
			RequestID:   requestID,
			QuestID:     content.QuestIDRookGuardFirstStepsBeyondStone,
			PlacementID: "rookguard_gateway_crystal_1",
		}),
	}); err != nil {
		t.Fatal(err)
	}
}

func canonicalQuestProgress(questID string) character.QuestProgress {
	return character.QuestProgress{
		QuestID: questID, Status: character.QuestStatusActive, AcceptedAtUnix: 1_700_000_000_000,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, RequiredCount: 1, SequenceIndex: 1},
		},
	}
}

func canonicalRunningQuestProgress() character.QuestProgress {
	return character.QuestProgress{
		QuestID: content.QuestIDRookGuardRunningInitiation,
		Status:  character.QuestStatusActive, AcceptedAtUnix: 1_700_000_000_000,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: "travel_200_world_units", RequiredCount: 200, SequenceIndex: 0},
			{RequirementID: "return_to_support_skills_instructor", RequiredCount: 1, SequenceIndex: 1},
		},
	}
}
