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

	maxDialoguePages        = 16
	maxDialogueChoices      = 8
	maxDialogueTextBytes    = 2048
	maxShortContentBytes    = 128
	currentObjectiveMarker  = "{{currentObjective}}"
	currentObjectivesMarker = "{{currentObjectives}}"
	questTitleMarker        = "{{questTitle}}"
	skillNameMarker         = "{{skillName}}"
)

var dialogueReplacementKeys = map[string]struct{}{
	"currentObjective":  {},
	"currentObjectives": {},
	"questTitle":        {},
	"skillName":         {},
}

type DialogueVariant string

const (
	DialogueVariantOffer         DialogueVariant = "offer"
	DialogueVariantActive        DialogueVariant = "active"
	DialogueVariantReadyToTurnIn DialogueVariant = "ready_to_turn_in"
	DialogueVariantCompleted     DialogueVariant = "completed"
)

type DialogueActionDefinition struct {
	Type             string
	QuestID          string
	SuccessPageIndex *int
}

type DialogueNavigationDefinition struct {
	QuestID       string
	NextPageIndex int
}

type DialogueChoiceDefinition struct {
	ChoiceID   string
	Label      string
	Action     *DialogueActionDefinition
	Navigation *DialogueNavigationDefinition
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

type QuestDialogueGroupDefinition struct {
	ID                     string
	QuestGiverID           string
	LessonSetIDs           []string
	OfferDialogueID        string
	AllCompletedDialogueID string
}

type DialogueRegistry struct {
	dialogues   map[string]DialogueDefinition
	dialogueIDs []string
	sets        map[string]DialogueSetDefinition
	setIDs      []string
	groups      map[string]QuestDialogueGroupDefinition
	groupIDs    []string
}

func NewDialogueRegistry(
	dialogues []DialogueDefinition,
	sets []DialogueSetDefinition,
	groups []QuestDialogueGroupDefinition,
) (*DialogueRegistry, error) {
	registry := &DialogueRegistry{
		dialogues:   make(map[string]DialogueDefinition, len(dialogues)),
		dialogueIDs: make([]string, 0, len(dialogues)),
		sets:        make(map[string]DialogueSetDefinition, len(sets)),
		setIDs:      make([]string, 0, len(sets)),
		groups:      make(map[string]QuestDialogueGroupDefinition, len(groups)),
		groupIDs:    make([]string, 0, len(groups)),
	}

	for _, dialogue := range dialogues {
		if err := validateDialogueDefinition(dialogue); err != nil {
			return nil, err
		}
		if _, exists := registry.dialogues[dialogue.ID]; exists {
			return nil, fmt.Errorf("duplicate dialogue ID %q", dialogue.ID)
		}
		copied := copyDialogueDefinition(dialogue)
		registry.dialogues[copied.ID] = copied
		registry.dialogueIDs = append(registry.dialogueIDs, copied.ID)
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
	ownedSets := map[string]string{}
	for _, group := range groups {
		if err := validateQuestDialogueGroupDefinition(group); err != nil {
			return nil, err
		}
		if _, exists := registry.groups[group.ID]; exists {
			return nil, fmt.Errorf("duplicate dialogue group ID %q", group.ID)
		}
		group = copyQuestDialogueGroupDefinition(group)
		for _, setID := range group.LessonSetIDs {
			if owner, exists := ownedSets[setID]; exists {
				return nil, fmt.Errorf("dialogue set %q belongs to both groups %q and %q", setID, owner, group.ID)
			}
			ownedSets[setID] = group.ID
		}
		registry.groups[group.ID] = group
		registry.groupIDs = append(registry.groupIDs, group.ID)
	}

	sort.Strings(registry.dialogueIDs)
	sort.Strings(registry.setIDs)
	sort.Strings(registry.groupIDs)
	if err := registry.validateGroupStructure(); err != nil {
		return nil, err
	}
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

func (registry *DialogueRegistry) Group(groupID string) (QuestDialogueGroupDefinition, bool) {
	if registry == nil {
		return QuestDialogueGroupDefinition{}, false
	}
	group, ok := registry.groups[groupID]
	if !ok {
		return QuestDialogueGroupDefinition{}, false
	}
	return copyQuestDialogueGroupDefinition(group), true
}

func (registry *DialogueRegistry) Groups() []QuestDialogueGroupDefinition {
	if registry == nil {
		return []QuestDialogueGroupDefinition{}
	}
	result := make([]QuestDialogueGroupDefinition, 0, len(registry.groupIDs))
	for _, groupID := range registry.groupIDs {
		group, _ := registry.Group(groupID)
		result = append(result, group)
	}
	return result
}

func (registry *DialogueRegistry) Resolve(dialogueSetID string, variant DialogueVariant, replacements map[string]string) (DialogueDefinition, error) {
	set, ok := registry.Set(dialogueSetID)
	if !ok {
		return DialogueDefinition{}, fmt.Errorf("unknown dialogue set %q", dialogueSetID)
	}
	dialogueID := ""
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
	return registry.ResolveDialogue(dialogueID, replacements)
}

func (registry *DialogueRegistry) ResolveDialogue(dialogueID string, replacements map[string]string) (DialogueDefinition, error) {
	dialogue, ok := registry.Get(dialogueID)
	if !ok {
		return DialogueDefinition{}, fmt.Errorf("unknown dialogue %q", dialogueID)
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
		if _, known := dialogueReplacementKeys[replacement]; !known || !usedReplacements[replacement] {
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
		if _, ok := dialogueReplacementKeys[key]; !ok {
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
	dummyReplacements := map[string]string{
		"currentObjective": "objective", "currentObjectives": "objectives",
		"questTitle": "quest", "skillName": "skill",
	}
	for pageIndex, page := range dialogue.Pages {
		if err := validateRequiredText("dialogue page text", page.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
		}
		if _, _, err := resolveDialogueText(page.Text, dummyReplacements); err != nil {
			return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
		}
		if len(page.Choices) > maxDialogueChoices {
			return fmt.Errorf("dialogue %q page %d exceeds %d choices", dialogue.ID, pageIndex, maxDialogueChoices)
		}
		if page.TaskStatus != nil {
			if err := validateRequiredText("dialogue task title", page.TaskStatus.Title, maxShortContentBytes); err != nil {
				return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
			}
			if err := validateRequiredText("dialogue task description", page.TaskStatus.Description, maxDialogueTextBytes); err != nil {
				return fmt.Errorf("dialogue %q page %d: %w", dialogue.ID, pageIndex, err)
			}
			if hasDialoguePlaceholder(page.TaskStatus.Title) || hasDialoguePlaceholder(page.TaskStatus.Description) {
				return fmt.Errorf("dialogue %q page %d task status contains an unresolved placeholder", dialogue.ID, pageIndex)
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
			if (choice.Action == nil) == (choice.Navigation == nil) {
				return fmt.Errorf("dialogue %q choice %q must contain exactly one action or navigation", dialogue.ID, choice.ChoiceID)
			}
			if choice.Action != nil {
				if choice.Action.Type != DialogueActionTypeAcceptQuest && choice.Action.Type != DialogueActionTypeCompleteQuest {
					return fmt.Errorf("dialogue %q choice %q has invalid action type %q", dialogue.ID, choice.ChoiceID, choice.Action.Type)
				}
				if err := validateIdentifier("dialogue action quest ID", choice.Action.QuestID); err != nil {
					return fmt.Errorf("dialogue %q choice %q: %w", dialogue.ID, choice.ChoiceID, err)
				}
				if choice.Action.SuccessPageIndex != nil && (*choice.Action.SuccessPageIndex < 0 || *choice.Action.SuccessPageIndex >= len(dialogue.Pages)) {
					return fmt.Errorf("dialogue %q choice %q has out-of-range success page", dialogue.ID, choice.ChoiceID)
				}
			}
			if choice.Navigation != nil {
				if err := validateIdentifier("dialogue navigation quest ID", choice.Navigation.QuestID); err != nil {
					return fmt.Errorf("dialogue %q choice %q: %w", dialogue.ID, choice.ChoiceID, err)
				}
				if choice.Navigation.NextPageIndex < 0 || choice.Navigation.NextPageIndex >= len(dialogue.Pages) {
					return fmt.Errorf("dialogue %q choice %q has out-of-range navigation", dialogue.ID, choice.ChoiceID)
				}
			}
		}
	}
	return nil
}

func (registry *DialogueRegistry) validateGroupStructure() error {
	for _, set := range registry.Sets() {
		for _, dialogueID := range []string{set.OfferDialogueID, set.ActiveDialogueID, set.ReadyDialogueID, set.CompletedDialogueID} {
			if _, ok := registry.Get(dialogueID); !ok {
				return fmt.Errorf("dialogue set %q references missing dialogue %q", set.ID, dialogueID)
			}
		}
	}
	for _, group := range registry.Groups() {
		offer, ok := registry.Get(group.OfferDialogueID)
		if !ok {
			return fmt.Errorf("dialogue group %q references missing offer dialogue %q", group.ID, group.OfferDialogueID)
		}
		if _, ok := registry.Get(group.AllCompletedDialogueID); !ok {
			return fmt.Errorf("dialogue group %q references missing completed dialogue %q", group.ID, group.AllCompletedDialogueID)
		}
		sets := make([]DialogueSetDefinition, len(group.LessonSetIDs))
		for index, setID := range group.LessonSetIDs {
			set, ok := registry.Set(setID)
			if !ok {
				return fmt.Errorf("dialogue group %q references missing set %q", group.ID, setID)
			}
			if set.OfferDialogueID != group.OfferDialogueID {
				return fmt.Errorf("dialogue group %q set %q does not share its offer dialogue", group.ID, setID)
			}
			sets[index] = set
		}
		if len(sets) == 1 {
			if group.OfferDialogueID != sets[0].OfferDialogueID || group.AllCompletedDialogueID != sets[0].CompletedDialogueID {
				return fmt.Errorf("one-lesson dialogue group %q must reuse its set offer and completed dialogues", group.ID)
			}
			continue
		}
		if len(offer.Pages) != len(sets)+2 {
			return fmt.Errorf("dialogue group %q offer must contain selection, one page per lesson, and confirmation", group.ID)
		}
		if len(offer.Pages[0].Choices) != len(sets) {
			return fmt.Errorf("dialogue group %q selection must contain one choice per lesson", group.ID)
		}
		finalIndex := len(offer.Pages) - 1
		if offer.Pages[finalIndex].AllowBack == nil || *offer.Pages[finalIndex].AllowBack {
			return fmt.Errorf("dialogue group %q confirmation must disable Back", group.ID)
		}
		for index, set := range sets {
			selection := offer.Pages[0].Choices[index]
			if selection.Navigation == nil || selection.Navigation.QuestID != set.QuestID || selection.Navigation.NextPageIndex != index+1 {
				return fmt.Errorf("dialogue group %q selection %d does not target lesson %q", group.ID, index, set.QuestID)
			}
			detail := offer.Pages[index+1]
			if detail.AllowBack == nil || *detail.AllowBack {
				return fmt.Errorf("dialogue group %q lesson %q detail must disable sequential Back", group.ID, set.QuestID)
			}
			accepts, backs := 0, 0
			for _, choice := range detail.Choices {
				if choice.Action != nil && choice.Action.Type == DialogueActionTypeAcceptQuest &&
					choice.Action.QuestID == set.QuestID && choice.Action.SuccessPageIndex != nil &&
					*choice.Action.SuccessPageIndex == finalIndex {
					accepts++
				}
				if choice.Navigation != nil && choice.Navigation.QuestID == set.QuestID && choice.Navigation.NextPageIndex == 0 {
					backs++
				}
			}
			if accepts != 1 || backs != 1 {
				return fmt.Errorf("dialogue group %q lesson %q detail needs one acceptance and one Back navigation", group.ID, set.QuestID)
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
		"offer dialogue ID": set.OfferDialogueID, "active dialogue ID": set.ActiveDialogueID,
		"ready dialogue ID": set.ReadyDialogueID, "completed dialogue ID": set.CompletedDialogueID,
	} {
		if err := validateIdentifier(fieldName, dialogueID); err != nil {
			return fmt.Errorf("dialogue set %q: %w", set.ID, err)
		}
	}
	return nil
}

func validateQuestDialogueGroupDefinition(group QuestDialogueGroupDefinition) error {
	if err := validateIdentifier("dialogue group ID", group.ID); err != nil {
		return err
	}
	if err := validateIdentifier("dialogue group quest giver ID", group.QuestGiverID); err != nil {
		return fmt.Errorf("dialogue group %q: %w", group.ID, err)
	}
	if len(group.LessonSetIDs) == 0 {
		return fmt.Errorf("dialogue group %q has no lessons", group.ID)
	}
	seen := map[string]struct{}{}
	for _, setID := range group.LessonSetIDs {
		if err := validateIdentifier("dialogue group lesson set ID", setID); err != nil {
			return fmt.Errorf("dialogue group %q: %w", group.ID, err)
		}
		if _, exists := seen[setID]; exists {
			return fmt.Errorf("dialogue group %q repeats set %q", group.ID, setID)
		}
		seen[setID] = struct{}{}
	}
	if err := validateIdentifier("dialogue group offer dialogue ID", group.OfferDialogueID); err != nil {
		return fmt.Errorf("dialogue group %q: %w", group.ID, err)
	}
	if err := validateIdentifier("dialogue group all-completed dialogue ID", group.AllCompletedDialogueID); err != nil {
		return fmt.Errorf("dialogue group %q: %w", group.ID, err)
	}
	return nil
}

func copyDialogueDefinition(dialogue DialogueDefinition) DialogueDefinition {
	pages := make([]DialoguePageDefinition, len(dialogue.Pages))
	for pageIndex, page := range dialogue.Pages {
		pages[pageIndex] = page
		if page.AllowBack != nil {
			value := *page.AllowBack
			pages[pageIndex].AllowBack = &value
		}
		if page.TaskStatus != nil {
			value := *page.TaskStatus
			pages[pageIndex].TaskStatus = &value
		}
		pages[pageIndex].Choices = make([]DialogueChoiceDefinition, len(page.Choices))
		for choiceIndex, choice := range page.Choices {
			pages[pageIndex].Choices[choiceIndex] = choice
			if choice.Action != nil {
				action := *choice.Action
				if choice.Action.SuccessPageIndex != nil {
					index := *choice.Action.SuccessPageIndex
					action.SuccessPageIndex = &index
				}
				pages[pageIndex].Choices[choiceIndex].Action = &action
			}
			if choice.Navigation != nil {
				navigation := *choice.Navigation
				pages[pageIndex].Choices[choiceIndex].Navigation = &navigation
			}
		}
	}
	dialogue.Pages = pages
	return dialogue
}

func copyQuestDialogueGroupDefinition(group QuestDialogueGroupDefinition) QuestDialogueGroupDefinition {
	group.LessonSetIDs = append([]string(nil), group.LessonSetIDs...)
	return group
}
