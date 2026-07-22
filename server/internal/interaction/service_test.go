package interaction

import (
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
	npc := world.RuntimeNPC{NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35}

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
			result, err := service.Interact(player, npc, test.journal)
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
		world.RuntimeNPC{NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35},
		nil,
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

func TestInteractResolvesCrysInformationWithoutJournalState(t *testing.T) {
	service := testService(t)
	result, err := service.Interact(
		world.RuntimePlayer{PlayerID: "player", ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition},
		world.RuntimeNPC{NPCID: content.NPCIDRookGuardCrys, ZoneID: world.ZoneRookGuard2, Position: world.RookGuardCrysPosition, BodyRadius: 0.35},
		[]character.QuestProgress{{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusCompleted}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Interaction.Type != content.NPCInteractionTypeInformationDialogue || result.Interaction.Dialogue != nil || result.Interaction.Information == nil {
		t.Fatalf("unexpected information interaction: %+v", result.Interaction)
	}
	if result.Interaction.Information.Title != "Crys, the Zone Guide" || len(result.Interaction.Information.Topics) != 5 {
		t.Fatalf("unexpected information payload: %+v", result.Interaction.Information)
	}
}

func TestInteractValidatesZoneIdentityAndSixUnitRange(t *testing.T) {
	service := testService(t)
	npc := world.RuntimeNPC{NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 6}, BodyRadius: 0.35}

	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard1, Position: world.Position{X: 9, Y: 6}}, npc, nil); !errors.Is(err, ErrWrongZone) {
		t.Fatalf("expected wrong-zone error, got %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 2.99, Y: 6}}, npc, nil); !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("expected out-of-range error, got %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 3, Y: 6}}, npc, nil); err != nil {
		t.Fatalf("exactly six units should succeed: %v", err)
	}
	if _, err := service.Interact(world.RuntimePlayer{ZoneID: world.ZoneRookGuard2, Position: npc.Position}, world.RuntimeNPC{NPCID: "missing", ZoneID: world.ZoneRookGuard2}, nil); !errors.Is(err, ErrNPCNotFound) {
		t.Fatalf("expected unknown NPC error, got %v", err)
	}
}

func testService(t *testing.T) Service {
	t.Helper()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return Service{Registry: registry}
}
