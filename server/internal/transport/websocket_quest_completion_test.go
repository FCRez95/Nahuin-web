package transport

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type questFlowTestStore struct {
	mu            sync.Mutex
	progress      character.QuestProgress
	acceptCalls   int
	advanceCalls  []string
	completeCalls int
}

func (store *questFlowTestStore) AcceptCharacterQuest(context.Context, string, content.QuestDefinition) (character.QuestProgress, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.acceptCalls++
	return copyTestQuestProgress(store.progress), nil
}

func (store *questFlowTestStore) AdvanceCharacterQuestRequirement(_ context.Context, _, _, requirementID string) (character.QuestProgress, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.advanceCalls = append(store.advanceCalls, requirementID)
	for index := range store.progress.Requirements {
		if store.progress.Requirements[index].RequirementID == requirementID && store.progress.Requirements[index].CurrentCount < store.progress.Requirements[index].RequiredCount {
			store.progress.Requirements[index].CurrentCount++
			break
		}
	}
	allComplete := true
	for _, requirement := range store.progress.Requirements {
		allComplete = allComplete && requirement.CurrentCount == requirement.RequiredCount
	}
	if allComplete {
		store.progress.Status = character.QuestStatusReadyToTurnIn
	}
	return copyTestQuestProgress(store.progress), nil
}

func (store *questFlowTestStore) CompleteCharacterQuest(context.Context, string, string) (character.QuestProgress, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.completeCalls++
	store.progress.Status = character.QuestStatusCompleted
	if store.progress.CompletedAtUnix == 0 {
		store.progress.CompletedAtUnix = 999
	}
	return copyTestQuestProgress(store.progress), nil
}

type recordingCharacterSaver struct {
	mu        sync.Mutex
	snapshots []world.RuntimePlayer
}

type blockingCharacterSaver struct {
	started chan world.RuntimePlayer
	release chan struct{}
}

type retryCharacterSaver struct {
	mu    sync.Mutex
	calls int
}

func (saver *retryCharacterSaver) SaveRuntimePlayer(_ context.Context, _ *world.RuntimePlayer) error {
	saver.mu.Lock()
	defer saver.mu.Unlock()
	saver.calls++
	if saver.calls == 1 {
		return errors.New("temporary save failure")
	}
	return nil
}

func (saver *blockingCharacterSaver) SaveRuntimePlayer(ctx context.Context, player *world.RuntimePlayer) error {
	saver.started <- *player
	select {
	case <-saver.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (saver *recordingCharacterSaver) SaveRuntimePlayer(_ context.Context, player *world.RuntimePlayer) error {
	saver.mu.Lock()
	defer saver.mu.Unlock()
	saver.snapshots = append(saver.snapshots, *player)
	return nil
}

func TestLegacyWorldEntryCannotInvokePrivilegedQuestOrCharacterPersistence(t *testing.T) {
	t.Run("accept progress and save", func(t *testing.T) {
		progress := character.QuestProgress{
			QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive, AcceptedAtUnix: 123,
			Requirements: []character.QuestRequirementProgress{
				{RequirementID: content.QuestRequirementIDSpeakWithCrys, RequiredCount: 1, SequenceIndex: 0},
				{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, RequiredCount: 1, SequenceIndex: 1},
			},
		}
		store := &questFlowTestStore{progress: progress}
		saver := &recordingCharacterSaver{}
		server := newTestServer(t)
		server.QuestStore = store
		server.CharacterSaver = saver
		server.State.AddOrUpdatePlayer(&world.RuntimePlayer{
			PlayerID: "legacy-active", Name: "Legacy", ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition,
			Stats: character.NewBasePlayerStats(), Quests: []character.QuestProgress{copyTestQuestProgress(progress)},
		})
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialLegacyAndEnter(t, httpServer.URL, "legacy-active")
		defer conn.CloseNow()

		sendQuestRequest(t, conn, map[string]any{"requestId": "legacy-accept", "questId": progress.QuestID, "npcId": content.NPCIDRookGuardGatewayCrystal})
		var acceptFailed protocol.QuestAcceptFailedMessage
		readJSON(t, conn, &acceptFailed)
		if acceptFailed.Payload.Reason != "missing_access_token" {
			t.Fatalf("legacy acceptance returned %+v", acceptFailed)
		}

		sendNPCInteraction(t, conn, "legacy-progress", content.NPCIDRookGuardCrys)
		var interactionFailed protocol.NPCInteractionFailedMessage
		readJSON(t, conn, &interactionFailed)
		if interactionFailed.Payload.Reason != "missing_access_token" {
			t.Fatalf("legacy progression returned %+v", interactionFailed)
		}

		if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "save_and_leave_world"}); err != nil {
			t.Fatal(err)
		}
		var saveFailed protocol.SaveAndLeaveWorldFailedMessage
		readJSON(t, conn, &saveFailed)
		if saveFailed.Payload.Reason != "persistence is not authorized" {
			t.Fatalf("legacy save returned %+v", saveFailed)
		}

		store.mu.Lock()
		acceptCalls, advanceCalls, completeCalls := store.acceptCalls, len(store.advanceCalls), store.completeCalls
		store.mu.Unlock()
		saver.mu.Lock()
		saveCalls := len(saver.snapshots)
		saver.mu.Unlock()
		if acceptCalls != 0 || advanceCalls != 0 || completeCalls != 0 || saveCalls != 0 {
			t.Fatalf("legacy binding reached privileged persistence: accept=%d advance=%d complete=%d save=%d", acceptCalls, advanceCalls, completeCalls, saveCalls)
		}
	})

	t.Run("completion", func(t *testing.T) {
		progress := character.QuestProgress{
			QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 123,
			Requirements: []character.QuestRequirementProgress{
				{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 0},
				{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
			},
		}
		store := &questFlowTestStore{progress: progress}
		saver := &recordingCharacterSaver{}
		server := newTestServer(t)
		server.QuestStore = store
		server.CharacterSaver = saver
		server.State.AddOrUpdatePlayer(&world.RuntimePlayer{
			PlayerID: "legacy-ready", Name: "Legacy", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 5},
			Stats: character.NewBasePlayerStats(), Quests: []character.QuestProgress{copyTestQuestProgress(progress)},
		})
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialLegacyAndEnter(t, httpServer.URL, "legacy-ready")
		defer conn.CloseNow()

		sendCompleteQuest(t, conn, "legacy-complete")
		var failed protocol.QuestCompleteFailedMessage
		readJSON(t, conn, &failed)
		if failed.Payload.Reason != "missing_access_token" {
			t.Fatalf("legacy completion returned %+v", failed)
		}
		store.mu.Lock()
		completeCalls := store.completeCalls
		store.mu.Unlock()
		saver.mu.Lock()
		saveCalls := len(saver.snapshots)
		saver.mu.Unlock()
		if completeCalls != 0 || saveCalls != 0 {
			t.Fatalf("legacy completion reached privileged persistence: complete=%d save=%d", completeCalls, saveCalls)
		}
	})
}

func TestQuestCompletionPersistsDetachedCaptureAndRespondsWithFreshNarrowProgression(t *testing.T) {
	ready := character.QuestProgress{
		QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
		},
	}
	store := &questFlowTestStore{progress: ready}
	saver := &blockingCharacterSaver{started: make(chan world.RuntimePlayer, 1), release: make(chan struct{})}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {
		PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 5},
		CurrentHP: 80, CurrentMana: 70, Stats: character.NewBasePlayerStats(),
		CharacterLevel: character.Progress{Level: 1, CurrentExperience: 0, ExperienceToNext: 100}, Quests: []character.QuestProgress{ready},
	}}}
	server.QuestStore = store
	server.CharacterSaver = saver
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()
	sendCompleteQuest(t, conn, "slow-complete")

	var persisted world.RuntimePlayer
	select {
	case persisted = <-saver.started:
	case <-t.Context().Done():
		t.Fatal("saver did not start")
	}
	if persisted.CharacterLevel.CurrentExperience != 25 || persisted.CurrentHP != 80 {
		t.Fatalf("unexpected capture-point snapshot: %+v", persisted)
	}

	server.State.Lock()
	live := server.State.Players["player"]
	live.CharacterLevel.CurrentExperience = 35
	live.CurrentHP = 91
	live.Position = world.Position{X: 8, Y: 5}
	server.State.Unlock()
	close(saver.release)

	var completed protocol.QuestCompletedMessage
	readJSON(t, conn, &completed)
	if completed.Payload.Progression.CharacterLevel.CurrentExperience != 35 {
		t.Fatalf("completion response did not use fresh progression: %+v", completed.Payload.Progression)
	}
	if persisted.CharacterLevel.CurrentExperience != 25 || persisted.CurrentHP != 80 || persisted.Position != (world.Position{X: 9, Y: 5}) {
		t.Fatalf("persistence snapshot changed during save: %+v", persisted)
	}
}

func TestQuestCompletionRetriesOnlyPendingCharacterPersistenceWithoutDuplicateReward(t *testing.T) {
	ready := character.QuestProgress{
		QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
		},
	}
	store := &questFlowTestStore{progress: ready}
	saver := &retryCharacterSaver{}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {
		PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 5},
		CurrentHP: 100, CurrentMana: 100, Stats: character.NewBasePlayerStats(),
		CharacterLevel: character.Progress{Level: 1, CurrentExperience: 0, ExperienceToNext: 100}, Quests: []character.QuestProgress{ready},
	}}}
	server.QuestStore = store
	server.CharacterSaver = saver
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendCompleteQuest(t, conn, "fails-save")
	var failed protocol.QuestCompleteFailedMessage
	readJSON(t, conn, &failed)
	server.clientsMu.RLock()
	boundClient := server.playerClients["player"]
	server.clientsMu.RUnlock()
	if failed.Payload.Reason != "character_persistence_failed" || !server.isQuestPersistencePending(boundClient, ready.QuestID) {
		t.Fatalf("failed save was not retained as pending: %+v", failed)
	}
	player, _ := server.State.PlayerCopy("player")
	if player.CharacterLevel.CurrentExperience != 25 || player.Quests[0].Status != character.QuestStatusCompleted {
		t.Fatalf("failed save lost live completion: %+v", player)
	}

	sendCompleteQuest(t, conn, "retry-save")
	var completed protocol.QuestCompletedMessage
	readJSON(t, conn, &completed)
	player, _ = server.State.PlayerCopy("player")
	if completed.Payload.RewardExperience != 25 || player.CharacterLevel.CurrentExperience != 25 || saver.calls != 2 || store.completeCalls != 2 {
		t.Fatalf("retry duplicated or omitted reward/save: completed=%+v player=%+v saves=%d completions=%d", completed, player.CharacterLevel, saver.calls, store.completeCalls)
	}

	sendCompleteQuest(t, conn, "post-success")
	readJSON(t, conn, &completed)
	if saver.calls != 2 || store.completeCalls != 2 {
		t.Fatalf("post-success duplicate invoked persistence: saves=%d completions=%d", saver.calls, store.completeCalls)
	}
}

func TestQuestOneProgressesThroughNPCsAndCompletesWithOneRewardSave(t *testing.T) {
	progress := character.QuestProgress{
		QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive, AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, RequiredCount: 1, SequenceIndex: 1},
		},
	}
	store := &questFlowTestStore{progress: progress}
	saver := &recordingCharacterSaver{}
	stats := character.NewBasePlayerStats()
	player := &world.RuntimePlayer{
		PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition,
		CurrentHP: 100, CurrentMana: 100, Stats: stats,
		CharacterLevel: character.Progress{Level: 1, CurrentExperience: 0, ExperienceToNext: 100},
		Quests:         []character.QuestProgress{copyTestQuestProgress(progress)},
	}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	server.QuestStore = store
	server.CharacterSaver = saver
	server.ValidatePlayerMovementSpeed = false
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendNPCInteraction(t, conn, "crys", content.NPCIDRookGuardCrys)
	var crysProgress protocol.QuestProgressedMessage
	readJSON(t, conn, &crysProgress)
	if crysProgress.Payload.Quest.Status != character.QuestStatusActive || crysProgress.Payload.Quest.Requirements[0].CurrentCount != 1 {
		t.Fatalf("unexpected Crys progress: %+v", crysProgress)
	}
	var information protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &information)
	if information.Payload.Interaction.Type != content.NPCInteractionTypeInformationDialogue {
		t.Fatalf("Crys did not open information dialogue: %+v", information)
	}

	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "player_position", Payload: mustRaw(t, protocol.PlayerPositionPayload{X: 9, Y: 5})}); err != nil {
		t.Fatal(err)
	}
	sendNPCInteraction(t, conn, "crystal", content.NPCIDRookGuardGatewayCrystal)
	var crystalProgress protocol.QuestProgressedMessage
	readJSON(t, conn, &crystalProgress)
	if crystalProgress.Payload.Quest.Status != character.QuestStatusReadyToTurnIn || crystalProgress.Payload.Quest.Requirements[1].CurrentCount != 1 {
		t.Fatalf("unexpected Crystal progress: %+v", crystalProgress)
	}
	var readyDialogue protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &readyDialogue)
	if readyDialogue.Payload.Interaction.Dialogue == nil || readyDialogue.Payload.Interaction.Dialogue.Pages[0].Choices[0].Action.Type != content.DialogueActionTypeCompleteQuest {
		t.Fatalf("ready dialogue has no complete action: %+v", readyDialogue)
	}

	sendCompleteQuest(t, conn, "complete-one")
	var completed protocol.QuestCompletedMessage
	readJSON(t, conn, &completed)
	if completed.Payload.Quest.Status != character.QuestStatusCompleted || completed.Payload.RewardExperience != 25 || completed.Payload.Progression.CharacterLevel.CurrentExperience != 25 {
		t.Fatalf("unexpected completion: %+v", completed)
	}
	if _, found := server.State.PlayerCopy("player"); !found {
		t.Fatal("keep-playing save removed the player")
	}
	if len(saver.snapshots) != 1 || saver.snapshots[0].CharacterLevel.CurrentExperience != 25 {
		t.Fatalf("rewarded runtime snapshot was not saved once: %+v", saver.snapshots)
	}

	sendCompleteQuest(t, conn, "complete-retry")
	readJSON(t, conn, &completed)
	if len(saver.snapshots) != 1 || store.completeCalls != 1 {
		t.Fatalf("post-success duplicate invoked privileged persistence: saves=%d completions=%d", len(saver.snapshots), store.completeCalls)
	}
}

func sendCompleteQuest(t *testing.T, conn *websocket.Conn, requestID string) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "complete_quest", Payload: mustRaw(t, protocol.CompleteQuestPayload{RequestID: requestID, QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, NPCID: content.NPCIDRookGuardGatewayCrystal})}); err != nil {
		t.Fatal(err)
	}
}

func copyTestQuestProgress(progress character.QuestProgress) character.QuestProgress {
	progress.Requirements = append([]character.QuestRequirementProgress(nil), progress.Requirements...)
	return progress
}
