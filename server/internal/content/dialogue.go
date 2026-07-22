package content

import (
	"fmt"
	"sort"
	"strings"
)

const (
	DialogueSetIDRookGuardGatewayCrystal = "rookguard_gateway_crystal_dialogues"
	DialogueIDRookGuardGatewayOffer      = "rookguard_gateway_crystal_offer"
	DialogueIDRookGuardGatewayActive     = "rookguard_gateway_crystal_active"
	DialogueIDRookGuardGatewayReady      = "rookguard_gateway_crystal_ready_to_turn_in"
	DialogueIDRookGuardGatewayCompleted  = "rookguard_gateway_crystal_completed"

	DialogueActionTypeAcceptQuest   = "accept_quest"
	DialogueActionTypeCompleteQuest = "complete_quest"

	maxDialoguePages       = 16
	maxDialogueChoices     = 8
	maxDialogueTextBytes   = 2048
	maxShortContentBytes   = 128
	currentObjectiveMarker = "{{currentObjective}}"
)

type DialogueVariant string

const (
	DialogueVariantOffer         DialogueVariant = "offer"
	DialogueVariantActive        DialogueVariant = "active"
	DialogueVariantReadyToTurnIn DialogueVariant = "ready_to_turn_in"
	DialogueVariantCompleted     DialogueVariant = "completed"
)

type DialogueActionDefinition struct {
	Type    string
	QuestID string
}

type DialogueChoiceDefinition struct {
	ChoiceID string
	Label    string
	Action   *DialogueActionDefinition
}

type DialogueTaskStatusDefinition struct {
	Title       string
	Description string
}

type DialoguePageDefinition struct {
	Text       string
	AllowBack  *bool
	TaskStatus *DialogueTaskStatusDefinition
	Choices    []DialogueChoiceDefinition
}

type DialogueDefinition struct {
	ID          string
	SpeakerName string
	Pages       []DialoguePageDefinition
}

type DialogueSetDefinition struct {
	ID                  string
	QuestID             string
	OfferDialogueID     string
	ActiveDialogueID    string
	ReadyDialogueID     string
	CompletedDialogueID string
}

type DialogueRegistry struct {
	dialogues   map[string]DialogueDefinition
	dialogueIDs []string
	sets        map[string]DialogueSetDefinition
	setIDs      []string
}

func NewDialogueRegistry(dialogues []DialogueDefinition, sets []DialogueSetDefinition) (*DialogueRegistry, error) {
	registry := &DialogueRegistry{
		dialogues:   make(map[string]DialogueDefinition, len(dialogues)),
		dialogueIDs: make([]string, 0, len(dialogues)),
		sets:        make(map[string]DialogueSetDefinition, len(sets)),
		setIDs:      make([]string, 0, len(sets)),
	}

	for _, dialogue := range dialogues {
		if err := validateDialogueDefinition(dialogue); err != nil {
			return nil, err
		}
		if _, exists := registry.dialogues[dialogue.ID]; exists {
			return nil, fmt.Errorf("duplicate dialogue ID %q", dialogue.ID)
		}
		copy := copyDialogueDefinition(dialogue)
		registry.dialogues[copy.ID] = copy
		registry.dialogueIDs = append(registry.dialogueIDs, copy.ID)
	}

	for _, set := range sets {
		if err := validateDialogueSetDefinition(set); err != nil {
			return nil, err
		}
		if _, exists := registry.sets[set.ID]; exists {
			return nil, fmt.Errorf("duplicate dialogue set ID %q", set.ID)
		}
		registry.sets[set.ID] = set
		registry.setIDs = append(registry.setIDs, set.ID)
	}

	sort.Strings(registry.dialogueIDs)
	sort.Strings(registry.setIDs)
	return registry, nil
}

func (registry *DialogueRegistry) Get(dialogueID string) (DialogueDefinition, bool) {
	if registry == nil {
		return DialogueDefinition{}, false
	}
	dialogue, ok := registry.dialogues[dialogueID]
	if !ok {
		return DialogueDefinition{}, false
	}
	return copyDialogueDefinition(dialogue), true
}

func (registry *DialogueRegistry) All() []DialogueDefinition {
	if registry == nil {
		return []DialogueDefinition{}
	}
	result := make([]DialogueDefinition, 0, len(registry.dialogueIDs))
	for _, dialogueID := range registry.dialogueIDs {
		dialogue, _ := registry.Get(dialogueID)
		result = append(result, dialogue)
	}
	return result
}

func (registry *DialogueRegistry) Set(dialogueSetID string) (DialogueSetDefinition, bool) {
	if registry == nil {
		return DialogueSetDefinition{}, false
	}
	set, ok := registry.sets[dialogueSetID]
	return set, ok
}

func (registry *DialogueRegistry) Sets() []DialogueSetDefinition {
	if registry == nil {
		return []DialogueSetDefinition{}
	}
	result := make([]DialogueSetDefinition, 0, len(registry.setIDs))
	for _, setID := range registry.setIDs {
		result = append(result, registry.sets[setID])
	}
	return result
}

func (registry *DialogueRegistry) Resolve(dialogueSetID string, variant DialogueVariant, replacements map[string]string) (DialogueDefinition, error) {
	set, ok := registry.Set(dialogueSetID)
	if !ok {
		return DialogueDefinition{}, fmt.Errorf("unknown dialogue set %q", dialogueSetID)
	}

	var dialogueID string
	switch variant {
	case DialogueVariantOffer:
		dialogueID = set.OfferDialogueID
	case DialogueVariantActive:
		dialogueID = set.ActiveDialogueID
	case DialogueVariantReadyToTurnIn:
		dialogueID = set.ReadyDialogueID
	case DialogueVariantCompleted:
		dialogueID = set.CompletedDialogueID
	default:
		return DialogueDefinition{}, fmt.Errorf("invalid dialogue variant %q", variant)
	}

	dialogue, ok := registry.Get(dialogueID)
	if !ok {
		return DialogueDefinition{}, fmt.Errorf("dialogue set %q references missing dialogue %q", dialogueSetID, dialogueID)
	}

	usedReplacements := map[string]bool{}
	for pageIndex := range dialogue.Pages {
		resolved, used, err := resolveDialogueText(dialogue.Pages[pageIndex].Text, replacements)
		if err != nil {
			return DialogueDefinition{}, fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
		}
		dialogue.Pages[pageIndex].Text = resolved
		for replacement := range used {
			usedReplacements[replacement] = true
		}
	}
	for replacement := range replacements {
		if replacement != "currentObjective" || !usedReplacements[replacement] {
			return DialogueDefinition{}, fmt.Errorf("unknown or unused dialogue replacement %q", replacement)
		}
	}
	return dialogue, nil
}

func resolveDialogueText(text string, replacements map[string]string) (string, map[string]bool, error) {
	used := map[string]bool{}
	for strings.Contains(text, "{{") || strings.Contains(text, "}}") {
		start := strings.Index(text, "{{")
		end := strings.Index(text, "}}")
		if start < 0 || end < 0 || end < start {
			return "", nil, fmt.Errorf("malformed dialogue placeholder")
		}
		key := text[start+2 : end]
		if key != "currentObjective" {
			return "", nil, fmt.Errorf("unknown dialogue placeholder %q", key)
		}
		value, ok := replacements[key]
		if !ok || strings.TrimSpace(value) == "" {
			return "", nil, fmt.Errorf("missing dialogue replacement %q", key)
		}
		text = text[:start] + value + text[end+2:]
		used[key] = true
	}
	return text, used, nil
}

func validateDialogueDefinition(dialogue DialogueDefinition) error {
	if err := validateIdentifier("dialogue ID", dialogue.ID); err != nil {
		return err
	}
	if err := validateRequiredText("dialogue speaker name", dialogue.SpeakerName, maxShortContentBytes); err != nil {
		return fmt.Errorf("dialogue %q: %w", dialogue.ID, err)
	}
	if hasDialoguePlaceholder(dialogue.SpeakerName) {
		return fmt.Errorf("dialogue %q speaker name contains an unresolved placeholder", dialogue.ID)
	}
	if len(dialogue.Pages) == 0 || len(dialogue.Pages) > maxDialoguePages {
		return fmt.Errorf("dialogue %q must contain between 1 and %d pages", dialogue.ID, maxDialoguePages)
	}

	choiceIDs := map[string]struct{}{}
	for pageIndex, page := range dialogue.Pages {
		if err := validateRequiredText("dialogue page text", page.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
		}
		if _, _, err := resolveDialogueText(page.Text, map[string]string{"currentObjective": "objective"}); err != nil {
			return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
		}
		if len(page.Choices) > maxDialogueChoices {
			return fmt.Errorf("dialogue %q page %d exceeds %d choices", dialogue.ID, pageIndex, maxDialogueChoices)
		}
		if page.TaskStatus != nil {
			if err := validateRequiredText("dialogue task title", page.TaskStatus.Title, maxShortContentBytes); err != nil {
				return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
			}
			if hasDialoguePlaceholder(page.TaskStatus.Title) {
				return fmt.Errorf("dialogue %q page %d task title contains an unresolved placeholder", dialogue.ID, pageIndex)
			}
			if err := validateRequiredText("dialogue task description", page.TaskStatus.Description, maxDialogueTextBytes); err != nil {
				return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
			}
			if hasDialoguePlaceholder(page.TaskStatus.Description) {
				return fmt.Errorf("dialogue %q page %d task description contains an unresolved placeholder", dialogue.ID, pageIndex)
			}
		}
		for _, choice := range page.Choices {
			if err := validateIdentifier("dialogue choice ID", choice.ChoiceID); err != nil {
				return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
			}
			if _, exists := choiceIDs[choice.ChoiceID]; exists {
				return fmt.Errorf("dialogue %q has duplicate choice ID %q", dialogue.ID, choice.ChoiceID)
			}
			choiceIDs[choice.ChoiceID] = struct{}{}
			if err := validateRequiredText("dialogue choice label", choice.Label, maxShortContentBytes); err != nil {
				return fmt.Errorf("dialogue %q choice %q: %w", dialogue.ID, choice.ChoiceID, err)
			}
			if hasDialoguePlaceholder(choice.Label) {
				return fmt.Errorf("dialogue %q choice %q label contains an unresolved placeholder", dialogue.ID, choice.ChoiceID)
			}
			if choice.Action == nil {
				return fmt.Errorf("dialogue %q choice %q has no action", dialogue.ID, choice.ChoiceID)
			}
			if choice.Action.Type != DialogueActionTypeAcceptQuest && choice.Action.Type != DialogueActionTypeCompleteQuest {
				return fmt.Errorf("dialogue %q choice %q has invalid action type %q", dialogue.ID, choice.ChoiceID, choice.Action.Type)
			}
			if err := validateIdentifier("dialogue action quest ID", choice.Action.QuestID); err != nil {
				return fmt.Errorf("dialogue %q choice %q: %w", dialogue.ID, choice.ChoiceID, err)
			}
		}
	}
	return nil
}

func hasDialoguePlaceholder(text string) bool {
	return strings.Contains(text, "{{") || strings.Contains(text, "}}")
}

func validateDialogueSetDefinition(set DialogueSetDefinition) error {
	if err := validateIdentifier("dialogue set ID", set.ID); err != nil {
		return err
	}
	if err := validateIdentifier("dialogue set quest ID", set.QuestID); err != nil {
		return fmt.Errorf("dialogue set %q: %w", set.ID, err)
	}
	for fieldName, dialogueID := range map[string]string{
		"offer dialogue ID":     set.OfferDialogueID,
		"active dialogue ID":    set.ActiveDialogueID,
		"ready dialogue ID":     set.ReadyDialogueID,
		"completed dialogue ID": set.CompletedDialogueID,
	} {
		if err := validateIdentifier(fieldName, dialogueID); err != nil {
			return fmt.Errorf("dialogue set %q: %w", set.ID, err)
		}
	}
	return nil
}

func copyDialogueDefinition(dialogue DialogueDefinition) DialogueDefinition {
	pages := make([]DialoguePageDefinition, len(dialogue.Pages))
	for pageIndex, page := range dialogue.Pages {
		pages[pageIndex] = page
		if page.AllowBack != nil {
			allowBack := *page.AllowBack
			pages[pageIndex].AllowBack = &allowBack
		}
		if page.TaskStatus != nil {
			taskStatus := *page.TaskStatus
			pages[pageIndex].TaskStatus = &taskStatus
		}
		pages[pageIndex].Choices = make([]DialogueChoiceDefinition, len(page.Choices))
		for choiceIndex, choice := range page.Choices {
			pages[pageIndex].Choices[choiceIndex] = choice
			if choice.Action != nil {
				action := *choice.Action
				pages[pageIndex].Choices[choiceIndex].Action = &action
			}
		}
	}
	dialogue.Pages = pages
	return dialogue
}
