package content

import (
	"reflect"
	"strings"
	"testing"
)

func TestNPCActionIDValid(t *testing.T) {
	if !NPCActionIDHeal.Valid() {
		t.Fatal("heal must be a canonical NPC action")
	}
	for _, id := range []NPCActionID{"", "unknown", "HEAL"} {
		if id.Valid() {
			t.Fatalf("%q must not be a canonical NPC action", id)
		}
	}
}

func TestActionDialogueRegistryValidatesSemantics(t *testing.T) {
	valid := validActionDialogue()
	tests := []struct {
		name      string
		mutate    func(*ActionDialogueDefinition)
		wantError string
	}{
		{
			name: "unknown action",
			mutate: func(definition *ActionDialogueDefinition) {
				definition.Pages[0].Choices[0].Action.ActionID = "unknown"
			},
			wantError: "invalid action ID",
		},
		{
			name: "mixed action and close",
			mutate: func(definition *ActionDialogueDefinition) {
				definition.Pages[0].Choices[0].ClosesConversation = true
			},
			wantError: "exactly one",
		},
		{
			name: "empty semantic",
			mutate: func(definition *ActionDialogueDefinition) {
				definition.Pages[0].Choices[0].Action = nil
			},
			wantError: "exactly one",
		},
		{
			name: "out of range success",
			mutate: func(definition *ActionDialogueDefinition) {
				index := 2
				definition.Pages[0].Choices[0].Action.SuccessPageIndex = &index
			},
			wantError: "out-of-range success page",
		},
		{
			name: "out of range navigation",
			mutate: func(definition *ActionDialogueDefinition) {
				definition.Pages[0].Choices[0].Action = nil
				definition.Pages[0].Choices[0].Navigation = &ActionDialogueNavigationDefinition{NextPageIndex: -1}
			},
			wantError: "out-of-range navigation",
		},
		{
			name: "duplicate choice within page",
			mutate: func(definition *ActionDialogueDefinition) {
				definition.Pages[0].Choices = append(definition.Pages[0].Choices, definition.Pages[0].Choices[0])
			},
			wantError: "duplicate choice ID",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := copyActionDialogueDefinition(valid)
			test.mutate(&definition)
			if _, err := NewActionDialogueRegistry([]ActionDialogueDefinition{definition}); err == nil ||
				!strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want substring %q", err, test.wantError)
			}
		})
	}
	if _, err := NewActionDialogueRegistry([]ActionDialogueDefinition{valid, valid}); err == nil ||
		!strings.Contains(err.Error(), "duplicate action dialogue ID") {
		t.Fatalf("duplicate error = %v", err)
	}
}

func TestActionDialogueRegistryReturnsStableDefensiveCopies(t *testing.T) {
	first := validActionDialogue()
	second := validActionDialogue()
	second.ID = "a_dialogue"
	second.SpeakerName = "Another"
	registry, err := NewActionDialogueRegistry([]ActionDialogueDefinition{first, second})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := actionDialogueIDs(registry.All()), []string{"a_dialogue", "test_action_dialogue"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("IDs = %v, want %v", got, want)
	}

	got, _ := registry.Get(first.ID)
	got.Pages[0].Text = "mutated"
	*got.Pages[0].AllowBack = false
	got.Pages[0].Choices[0].Action.ActionID = "mutated"
	*got.Pages[0].Choices[0].Action.SuccessPageIndex = 0
	got.Pages[0].Choices[1].Navigation.NextPageIndex = 0

	again, _ := registry.Get(first.ID)
	if again.Pages[0].Text == "mutated" || !*again.Pages[0].AllowBack ||
		again.Pages[0].Choices[0].Action.ActionID != NPCActionIDHeal ||
		*again.Pages[0].Choices[0].Action.SuccessPageIndex != 1 ||
		again.Pages[0].Choices[1].Navigation.NextPageIndex != 1 {
		t.Fatalf("registry state leaked through accessor: %+v", again)
	}
}

func TestRegistryRequiresDirectActionDialogueWithAnAction(t *testing.T) {
	dialogue := validActionDialogue()
	npc := NPCDefinition{
		NPCID:                "action_npc",
		Name:                 "Action NPC",
		BodyRadius:           .35,
		InteractionDistance:  1,
		VisualID:             "action_npc",
		InteractionType:      NPCInteractionTypeActionDialogue,
		InteractionContentID: dialogue.ID,
	}
	if _, err := NewRegistry(RegistryDefinitions{
		NPCs:            []NPCDefinition{npc},
		ActionDialogues: []ActionDialogueDefinition{dialogue},
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := NewRegistry(RegistryDefinitions{
		NPCs: []NPCDefinition{npc},
	}); err == nil ||
		!strings.Contains(err.Error(), "references missing action dialogue") {
		t.Fatalf("missing action dialogue error = %v", err)
	}

	noAction := copyActionDialogueDefinition(dialogue)
	noAction.Pages[0].Choices = noAction.Pages[0].Choices[1:]
	if _, err := NewRegistry(RegistryDefinitions{
		NPCs:            []NPCDefinition{npc},
		ActionDialogues: []ActionDialogueDefinition{noAction},
	}); err == nil ||
		!strings.Contains(err.Error(), "contains no actions") {
		t.Fatalf("no-action error = %v", err)
	}

	registry := mustSyntheticRegistry(t)
	if !registry.NPCOffersAction(NPCIDRookGuardHealer, NPCActionIDHeal) ||
		registry.NPCOffersAction("missing", NPCActionIDHeal) ||
		registry.NPCOffersAction(NPCIDRookGuardHealer, "unknown") {
		t.Fatal("NPC action ownership was not enforced")
	}
}

func actionDialogueIDs(
	definitions []ActionDialogueDefinition,
) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func validActionDialogue() ActionDialogueDefinition {
	success := 1
	allowBack := true
	return ActionDialogueDefinition{
		ID: "test_action_dialogue", SpeakerName: "NPC",
		Pages: []ActionDialoguePageDefinition{
			{
				Text: "Choose.", AllowBack: &allowBack,
				Choices: []ActionDialogueChoiceDefinition{
					{
						ChoiceID: "act", Label: "Act",
						Action: &ActionDialogueActionDefinition{
							ActionID: NPCActionIDHeal, SuccessPageIndex: &success,
						},
					},
					{
						ChoiceID: "next", Label: "Next",
						Navigation: &ActionDialogueNavigationDefinition{NextPageIndex: 1},
					},
					{ChoiceID: "close", Label: "Close", ClosesConversation: true},
				},
			},
			{Text: "Done."},
		},
	}
}
