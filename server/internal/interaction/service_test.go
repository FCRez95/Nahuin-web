package interaction

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func TestInteractResolvesAuthoritativeQuestDialogueVariants(t *testing.T) {
	service := testService(t)
	player := world.RuntimePlayer{PlayerID: "player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}
	npc := world.RuntimeNPC{PlacementID: "gateway_1", NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35}

	tests := []struct {
		name       string
		journal    []character.QuestProgress
		dialogueID string
		text       string
	}{
		{name: "offer", dialogueID: content.DialogueIDRookGuardGatewayOffer, text: "Welcome, adventurer."},
		{name: "active first objective", journal: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive}}, dialogueID: content.DialogueIDRookGuardGatewayActive, text: "Your current objective: Speak with Crys and learn more about this zone."},
		{name: "active second objective", journal: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive, Requirements: []character.QuestRequirementProgress{{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1}}}}, dialogueID: content.DialogueIDRookGuardGatewayActive, text: "Your current objective: Return to the RookGuard Gateway Crystal."},
		{name: "malformed active fallback", journal: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive, Requirements: []character.QuestRequirementProgress{{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1}, {RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 1}}}}, dialogueID: content.DialogueIDRookGuardGatewayActive, text: "Your current objective: Continue your quest."},
		{name: "ready", journal: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusReadyToTurnIn}}, dialogueID: content.DialogueIDRookGuardGatewayReady, text: "Your objectives are complete."},
		{name: "completed", journal: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusCompleted}}, dialogueID: content.DialogueIDRookGuardGatewayCompleted, text: "First Steps Beyond Stone is complete."},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			player.Quests = test.journal
			result, err := service.Interact(player, npc)
			if err != nil {
				t.Fatal(err)
			}
			dialogue := result.Interaction.Dialogue
			if result.Interaction.Type != content.NPCInteractionTypeQuestDialogue || dialogue == nil || dialogue.DialogueID != test.dialogueID || len(dialogue.Pages) == 0 || !strings.Contains(dialogue.Pages[0].Text, test.text) {
				t.Fatalf("unexpected resolved dialogue: %+v", result.Interaction)
			}
			if strings.Contains(dialogue.Pages[0].Text, "{{") {
				t.Fatalf("unresolved placeholder leaked: %+v", dialogue)
			}
		})
	}
}

func TestInteractProjectsSemanticOfferChoiceAndNPC(t *testing.T) {
	service := testService(t)
	result, err := service.Interact(
		world.RuntimePlayer{PlayerID: "player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}},
		world.RuntimeNPC{PlacementID: "gateway_1", NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.NPC.Name != "RookGuard Gateway Crystal" || result.NPC.InteractionDistance != 6 || result.NPC.VisualID != content.NPCIDRookGuardGatewayCrystal {
		t.Fatalf("unexpected NPC projection: %+v", result.NPC)
	}
	if result.Interaction.Dialogue == nil || len(result.Interaction.Dialogue.Pages) != 5 || len(result.Interaction.Dialogue.Pages[3].Choices) != 1 {
		t.Fatalf("unexpected offer pages: %+v", result.Interaction)
	}
	choice := result.Interaction.Dialogue.Pages[3].Choices[0]
	if choice.ChoiceID != "accept_rookguard_first_steps_beyond_stone" || choice.Action.Type != content.DialogueActionTypeAcceptQuest || choice.Action.QuestID != content.QuestIDRookGuardFirstStepsBeyondStone {
		t.Fatalf("unexpected semantic choice: %+v", choice)
	}
	if result.Interaction.Dialogue.Pages[3].AllowBack == nil || *result.Interaction.Dialogue.Pages[3].AllowBack || result.Interaction.Dialogue.Pages[3].TaskStatus == nil {
		t.Fatalf("dialogue semantics were not projected: %+v", result.Interaction.Dialogue.Pages[3])
	}
}

func TestInstructorDialogueGroupsResolveNavigationCurrentObjectivesAndCompletion(t *testing.T) {
	service := testService(t)
	npcDefinition, _ := service.Registry.NPCs().Get(content.NPCIDRookGuardMeleeWeaponsInstructor)
	npc := world.RuntimeNPC{
		PlacementID: "melee_1",
		NPCID:       content.NPCIDRookGuardMeleeWeaponsInstructor,
		ZoneID:      world.ZoneRookGuard2, BodyRadius: .35,
	}

	offerResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{})
	if err != nil {
		t.Fatal(err)
	}
	offer := offerResult.Interaction.Dialogue
	if offer == nil || offer.DialogueID != "rookguard_melee_weapons_instructor_offer" ||
		len(offer.Pages) != 5 || len(offer.Pages[0].Choices) != 3 {
		t.Fatalf("unexpected instructor offer: %+v", offer)
	}
	firstChoice := offer.Pages[0].Choices[0]
	if firstChoice.Action != nil || firstChoice.NextPageIndex == nil || *firstChoice.NextPageIndex != 1 {
		t.Fatalf("lesson selection was not projected as navigation: %+v", firstChoice)
	}
	accept := offer.Pages[1].Choices[0]
	if accept.Action == nil || accept.Action.QuestID != content.QuestIDRookGuardAxeFightingInitiation ||
		accept.NextPageIndex == nil || *accept.NextPageIndex != 4 {
		t.Fatalf("lesson acceptance did not route to confirmation: %+v", accept)
	}
	back := offer.Pages[1].Choices[1]
	if back.Action != nil || back.NextPageIndex == nil || *back.NextPageIndex != 0 {
		t.Fatalf("lesson Back was not local navigation: %+v", back)
	}

	activeResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{Quests: []character.QuestProgress{{
		QuestID: content.QuestIDRookGuardAxeFightingInitiation, Status: character.QuestStatusActive,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: "land_20_axe_hits", CurrentCount: 3, RequiredCount: 20},
			{RequirementID: "defeat_5_monsters_with_axe", CurrentCount: 1, RequiredCount: 5},
			{RequirementID: "return_to_melee_weapons_instructor", CurrentCount: 0, RequiredCount: 1},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	active := activeResult.Interaction.Dialogue
	expected := "Your unfinished objectives: Land 20 damaging hits with an axe (3/20); Defeat 5 monsters with an axe (1/5)."
	if active == nil || active.DialogueID != content.QuestIDRookGuardAxeFightingInitiation+"_active" ||
		active.Pages[0].Text != expected {
		t.Fatalf("unexpected active objectives: %+v", active)
	}

	readyResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{Quests: []character.QuestProgress{{
		QuestID: content.QuestIDRookGuardAxeFightingInitiation, Status: character.QuestStatusReadyToTurnIn,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	ready := readyResult.Interaction.Dialogue
	if ready == nil || ready.Pages[0].Text != "You completed Axe Fighting Initiation. Complete the lesson to learn Axe Fighting and receive 25 experience." {
		t.Fatalf("unexpected ready copy: %+v", ready)
	}

	completed := []character.QuestProgress{
		{QuestID: content.QuestIDRookGuardAxeFightingInitiation, Status: character.QuestStatusCompleted},
		{QuestID: content.QuestIDRookGuardSwordFightingInitiation, Status: character.QuestStatusCompleted},
		{QuestID: content.QuestIDRookGuardClubFightingInitiation, Status: character.QuestStatusCompleted},
	}
	completedResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{Quests: completed})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue := completedResult.Interaction.Dialogue; dialogue == nil ||
		dialogue.DialogueID != "rookguard_melee_weapons_instructor_all_completed" ||
		dialogue.Pages[0].Text != "You have completed every lesson I offer." {
		t.Fatalf("unexpected all-completed dialogue: %+v", dialogue)
	}

	filteredResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{Quests: completed[:1]})
	if err != nil {
		t.Fatal(err)
	}
	filtered := filteredResult.Interaction.Dialogue
	if filtered == nil || len(filtered.Pages[0].Choices) != 2 ||
		filtered.Pages[0].Choices[0].NextPageIndex == nil ||
		*filtered.Pages[0].Choices[0].NextPageIndex != 2 {
		t.Fatalf("completed lesson was not filtered without remapping pages: %+v", filtered)
	}
}

func TestRangedOneLessonGroupUsesDirectOfferAndCompletedDialogues(t *testing.T) {
	service := testService(t)
	npcDefinition, _ := service.Registry.NPCs().Get(content.NPCIDRookGuardRangedWeaponsInstructor)
	npc := world.RuntimeNPC{PlacementID: "ranged_1", NPCID: npcDefinition.NPCID, ZoneID: world.ZoneRookGuard2, BodyRadius: .35}
	offerResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue := offerResult.Interaction.Dialogue; dialogue == nil ||
		dialogue.DialogueID != content.QuestIDRookGuardDistanceFightingInitiation+"_offer" ||
		len(dialogue.Pages[0].Choices) != 1 || dialogue.Pages[0].Choices[0].Action == nil {
		t.Fatalf("unexpected direct Ranged offer: %+v", dialogue)
	}
	completedResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{Quests: []character.QuestProgress{{
		QuestID: content.QuestIDRookGuardDistanceFightingInitiation,
		Status:  character.QuestStatusCompleted,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue := completedResult.Interaction.Dialogue; dialogue == nil ||
		dialogue.DialogueID != content.QuestIDRookGuardDistanceFightingInitiation+"_completed" {
		t.Fatalf("unexpected direct Ranged completed dialogue: %+v", dialogue)
	}
}

func TestDualWieldingOfferIsHiddenUntilInventoryEligibilityAndProgressWinsAfterAcceptance(t *testing.T) {
	service := testService(t)
	npcDefinition, ok := service.Registry.NPCs().Get(content.NPCIDRookGuardDualWieldingInstructor)
	if !ok {
		t.Fatal("missing Dual Wielding Instructor")
	}
	npc := world.RuntimeNPC{
		PlacementID: "dual_1",
		NPCID:       content.NPCIDRookGuardDualWieldingInstructor,
		ZoneID:      world.ZoneRookGuard2, BodyRadius: .35,
	}

	unavailableResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{})
	if err != nil {
		t.Fatal(err)
	}
	unavailable := unavailableResult.Interaction.Dialogue
	if unavailable == nil ||
		unavailable.DialogueID != content.DialogueIDRookGuardDualWieldingUnavailable ||
		len(unavailable.Pages) != 1 ||
		unavailable.Pages[0].Text != "I have nothing to say to you." ||
		unavailable.Pages[0].TaskStatus != nil ||
		len(unavailable.Pages[0].Choices) != 0 {
		t.Fatalf("unexpected hidden refusal: %+v", unavailable)
	}
	encoded, err := json.Marshal(unavailableResult.Interaction)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{
		content.QuestIDRookGuardDualWieldingInitiation,
		"Dual Wielding Initiation",
		"Speak with the Melee Weapons Instructor",
		"Accept lesson",
		content.DialogueActionTypeAcceptQuest,
		content.ItemIDDualCoin,
	} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("hidden metadata %q leaked in %s", secret, encoded)
		}
	}

	eligiblePlayer := world.RuntimePlayer{Inventory: []character.InventoryItem{{
		InstanceID: "persisted-coin-row", ItemID: content.ItemIDDualCoin, Quantity: 1,
	}}}
	offerResult, err := service.Resolve(npc, npcDefinition, eligiblePlayer)
	if err != nil {
		t.Fatal(err)
	}
	offer := offerResult.Interaction.Dialogue
	if offer == nil || offer.DialogueID != content.DialogueIDRookGuardDualWieldingOffer ||
		len(offer.Pages) != 2 || offer.Pages[0].TaskStatus == nil ||
		offer.Pages[0].TaskStatus.Title != "Dual Wielding Initiation" ||
		len(offer.Pages[0].Choices) != 1 ||
		offer.Pages[0].Choices[0].Action == nil {
		t.Fatalf("unexpected eligible offer: %+v", offer)
	}
	if eligiblePlayer.Inventory[0].Quantity != 1 {
		t.Fatalf("talking consumed the reveal item: %+v", eligiblePlayer.Inventory)
	}

	activeResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{
		Quests: []character.QuestProgress{{
			QuestID: content.QuestIDRookGuardDualWieldingInitiation,
			Status:  character.QuestStatusActive,
			Requirements: []character.QuestRequirementProgress{
				{
					RequirementID: content.QuestRequirementIDSpeakWithMeleeForDualWielding,
					RequiredCount: 1,
				},
				{
					RequirementID: content.QuestRequirementIDReturnToDualWieldingInstructor,
					RequiredCount: 1,
				},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue := activeResult.Interaction.Dialogue; dialogue == nil ||
		dialogue.DialogueID != content.DialogueIDRookGuardDualWieldingActive {
		t.Fatalf("active dialogue required a consumed coin: %+v", dialogue)
	}

	readyResult, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{
		Quests: []character.QuestProgress{{
			QuestID: content.QuestIDRookGuardDualWieldingInitiation,
			Status:  character.QuestStatusReadyToTurnIn,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue := readyResult.Interaction.Dialogue; dialogue == nil ||
		dialogue.DialogueID != content.DialogueIDRookGuardDualWieldingReady {
		t.Fatalf("ready dialogue required a consumed coin: %+v", dialogue)
	}
}

func TestInteractResolvesCrysInformationWithoutJournalState(t *testing.T) {
	service := testService(t)
	result, err := service.Interact(
		world.RuntimePlayer{PlayerID: "player", ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition, Quests: []character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusCompleted}}},
		world.RuntimeNPC{PlacementID: "crys_1", NPCID: content.NPCIDRookGuardCrys, ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition, BodyRadius: 0.35},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Interaction.Type != content.NPCInteractionTypeInformationDialogue || result.Interaction.Dialogue != nil || result.Interaction.Information == nil {
		t.Fatalf("unexpected information interaction: %+v", result.Interaction)
	}
	if result.Interaction.Information.Title != "Crys, the Zone Guide" || len(result.Interaction.Information.Topics) != 10 {
		t.Fatalf("unexpected information payload: %+v", result.Interaction.Information)
	}
}

func TestInteractResolvesHealerActionDialogueForLivingAndDeadPlayers(t *testing.T) {
	service := testService(t)
	npcDefinition, ok := service.Registry.NPCs().Get(content.NPCIDRookGuardHealer)
	if !ok {
		t.Fatal("missing Healer definition")
	}
	npc := world.RuntimeNPC{
		PlacementID: "healer_1",
		NPCID:       content.NPCIDRookGuardHealer, ZoneID: world.ZoneRookGuard2,
		Position: world.Position{X: 10, Y: 10}, BodyRadius: 0.35,
	}
	for _, currentHP := range []int{50, 0} {
		name := "dead"
		if currentHP > 0 {
			name = "living"
		}
		t.Run(name, func(t *testing.T) {
			player := world.RuntimePlayer{
				PlayerID: "player", ZoneID: world.ZoneRookGuard2,
				Position: world.Position{X: 10, Y: 9}, CurrentHP: currentHP,
			}
			result, err := service.Interact(player, npc)
			if err != nil {
				t.Fatal(err)
			}
			dialogue := result.Interaction.ActionDialogue
			if result.Interaction.Type != content.NPCInteractionTypeActionDialogue ||
				result.Interaction.Dialogue != nil || result.Interaction.Information != nil ||
				dialogue == nil || dialogue.ActionDialogueID != content.ActionDialogueIDRookGuardHealer ||
				len(dialogue.Pages) != 2 || dialogue.Pages[1].AllowBack == nil || *dialogue.Pages[1].AllowBack {
				t.Fatalf("unexpected Healer interaction at HP %d: %+v", currentHP, result.Interaction)
			}
			choice := dialogue.Pages[0].Choices[0]
			if choice.Action == nil || choice.Action.ActionID != content.NPCActionIDHeal ||
				choice.NextPageIndex == nil || *choice.NextPageIndex != 1 {
				t.Fatalf("unexpected Healer action: %+v", choice)
			}
			if closeChoice := dialogue.Pages[0].Choices[1]; !closeChoice.ClosesConversation {
				t.Fatalf("decline choice does not close: %+v", closeChoice)
			}
		})
	}

	result, err := service.Resolve(npc, npcDefinition, world.RuntimePlayer{})
	if err != nil || result.Interaction.ActionDialogue == nil {
		t.Fatalf("direct action dialogue resolution failed: result=%+v err=%v", result, err)
	}
}

func TestInteractResolvesMerchantWithPrivatePlayerState(t *testing.T) {
	service := testService(t)
	position := world.Position{X: 35, Y: 41}
	result, err := service.Interact(
		world.RuntimePlayer{
			PlayerID: "player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 35, Y: 40},
			CurrentHP: 100, Coins: 7,
			Inventory: []character.InventoryItem{{InstanceID: "stack", ItemID: "cloth_boots", Quantity: 2}},
		},
		world.RuntimeNPC{PlacementID: "shop_1", NPCID: content.NPCIDRookGuardShopKeeper, ZoneID: world.ZoneRookGuard2, Position: position, BodyRadius: .35},
	)
	if err != nil {
		t.Fatal(err)
	}
	merchant := result.Interaction.Merchant
	if result.Interaction.Type != content.NPCInteractionTypeMerchant || merchant == nil ||
		merchant.Coins != 7 || merchant.MerchantID != content.MerchantIDRookGuardShopKeeper ||
		len(merchant.Items) != 11 || len(merchant.Inventory) != 1 {
		t.Fatalf("unexpected merchant interaction: %+v", result.Interaction)
	}
}

func TestInteractValidatesZoneIdentityAndSixUnitRange(t *testing.T) {
	service := testService(t)
	npc := world.RuntimeNPC{PlacementID: "gateway_1", NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35}

	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard1, Position: world.Position{X: 9, Y: 6}}, npc); !errors.Is(err, ErrWrongZone) {
		t.Fatalf("expected wrong-zone error, got %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 2.99, Y: 6}}, npc); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("expected out-of-range error, got %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 3, Y: 6}}, npc); err != nil {
		t.Fatalf("exactly six units should succeed: %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: npc.Position}, world.RuntimeNPC{PlacementID: "missing_1", NPCID: "missing", ZoneID: world.ZoneRookGuard2}); !errors.Is(err, ErrNPCNotFound) {
		t.Fatalf("expected unknown NPC error, got %v", err)
	}
}

func testService(t *testing.T) Service {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return Service{Registry: registry}
}
