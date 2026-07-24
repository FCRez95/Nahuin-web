package content

import (
	"fmt"
	"sort"
)

type ActionDialogueActionDefinition struct {
	ActionID         NPCActionID
	SuccessPageIndex *int
}

type ActionDialogueNavigationDefinition struct {
	NextPageIndex int
}

type ActionDialogueChoiceDefinition struct {
	ChoiceID           string
	Label              string
	Action             *ActionDialogueActionDefinition
	Navigation         *ActionDialogueNavigationDefinition
	ClosesConversation bool
}

type ActionDialoguePageDefinition struct {
	Text      string
	AllowBack *bool
	Choices   []ActionDialogueChoiceDefinition
}

type ActionDialogueDefinition struct {
	ID          string
	SpeakerName string
	Pages       []ActionDialoguePageDefinition
}

type ActionDialogueRegistry struct {
	actionDialogues   map[string]ActionDialogueDefinition
	actionDialogueIDs []string
}

func NewActionDialogueRegistry(definitions []ActionDialogueDefinition) (*ActionDialogueRegistry, error) {
	registry := &ActionDialogueRegistry{
		actionDialogues:   make(map[string]ActionDialogueDefinition, len(definitions)),
		actionDialogueIDs: make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := validateActionDialogueDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.actionDialogues[definition.ID]; exists {
			return nil, fmt.Errorf("duplicate action dialogue ID %q", definition.ID)
		}
		copied := copyActionDialogueDefinition(definition)
		registry.actionDialogues[copied.ID] = copied
		registry.actionDialogueIDs = append(registry.actionDialogueIDs, copied.ID)
	}
	sort.Strings(registry.actionDialogueIDs)
	return registry, nil
}

func (registry *ActionDialogueRegistry) Get(id string) (ActionDialogueDefinition, bool) {
	if registry == nil {
		return ActionDialogueDefinition{}, false
	}
	definition, ok := registry.actionDialogues[id]
	if !ok {
		return ActionDialogueDefinition{}, false
	}
	return copyActionDialogueDefinition(definition), true
}

func (registry *ActionDialogueRegistry) All() []ActionDialogueDefinition {
	if registry == nil {
		return []ActionDialogueDefinition{}
	}
	definitions := make([]ActionDialogueDefinition, 0, len(registry.actionDialogueIDs))
	for _, id := range registry.actionDialogueIDs {
		definition, _ := registry.Get(id)
		definitions = append(definitions, definition)
	}
	return definitions
}

func validateActionDialogueDefinition(definition ActionDialogueDefinition) error {
	if err := validateIdentifier("action dialogue ID", definition.ID); err != nil {
		return err
	}
	if err := validateRequiredText("action dialogue speaker name", definition.SpeakerName, maxShortContentBytes); err != nil {
		return fmt.Errorf("action dialogue %q: %w", definition.ID, err)
	}
	if hasDialoguePlaceholder(definition.SpeakerName) {
		return fmt.Errorf("action dialogue %q speaker name contains an unresolved placeholder", definition.ID)
	}
	if len(definition.Pages) == 0 || len(definition.Pages) > maxDialoguePages {
		return fmt.Errorf("action dialogue %q must contain between 1 and %d pages", definition.ID, maxDialoguePages)
	}
	for pageIndex, page := range definition.Pages {
		if err := validateRequiredText("action dialogue page text", page.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("action dialogue %q page %d: %w", definition.ID, pageIndex, err)
		}
		if hasDialoguePlaceholder(page.Text) {
			return fmt.Errorf("action dialogue %q page %d contains an unresolved placeholder", definition.ID, pageIndex)
		}
		if len(page.Choices) > maxDialogueChoices {
			return fmt.Errorf("action dialogue %q page %d exceeds %d choices", definition.ID, pageIndex, maxDialogueChoices)
		}
		choiceIDs := map[string]struct{}{}
		for _, choice := range page.Choices {
			if err := validateIdentifier("action dialogue choice ID", choice.ChoiceID); err != nil {
				return fmt.Errorf("action dialogue %q page %d: %w", definition.ID, pageIndex, err)
			}
			if _, exists := choiceIDs[choice.ChoiceID]; exists {
				return fmt.Errorf("action dialogue %q page %d has duplicate choice ID %q", definition.ID, pageIndex, choice.ChoiceID)
			}
			choiceIDs[choice.ChoiceID] = struct{}{}
			if err := validateRequiredText("action dialogue choice label", choice.Label, maxShortContentBytes); err != nil {
				return fmt.Errorf("action dialogue %q choice %q: %w", definition.ID, choice.ChoiceID, err)
			}
			if hasDialoguePlaceholder(choice.Label) {
				return fmt.Errorf("action dialogue %q choice %q label contains an unresolved placeholder", definition.ID, choice.ChoiceID)
			}
			semanticKinds := 0
			if choice.Action != nil {
				semanticKinds++
			}
			if choice.Navigation != nil {
				semanticKinds++
			}
			if choice.ClosesConversation {
				semanticKinds++
			}
			if semanticKinds != 1 {
				return fmt.Errorf("action dialogue %q choice %q must contain exactly one action, navigation, or close semantic", definition.ID, choice.ChoiceID)
			}
			if choice.Action != nil {
				if !choice.Action.ActionID.Valid() {
					return fmt.Errorf("action dialogue %q choice %q has invalid action ID %q", definition.ID, choice.ChoiceID, choice.Action.ActionID)
				}
				if choice.Action.SuccessPageIndex != nil &&
					(*choice.Action.SuccessPageIndex < 0 || *choice.Action.SuccessPageIndex >= len(definition.Pages)) {
					return fmt.Errorf("action dialogue %q choice %q has out-of-range success page", definition.ID, choice.ChoiceID)
				}
			}
			if choice.Navigation != nil &&
				(choice.Navigation.NextPageIndex < 0 || choice.Navigation.NextPageIndex >= len(definition.Pages)) {
				return fmt.Errorf("action dialogue %q choice %q has out-of-range navigation", definition.ID, choice.ChoiceID)
			}
		}
	}
	return nil
}

func copyActionDialogueDefinition(definition ActionDialogueDefinition) ActionDialogueDefinition {
	copied := definition
	copied.Pages = make([]ActionDialoguePageDefinition, len(definition.Pages))
	for pageIndex, page := range definition.Pages {
		copied.Pages[pageIndex] = page
		if page.AllowBack != nil {
			value := *page.AllowBack
			copied.Pages[pageIndex].AllowBack = &value
		}
		copied.Pages[pageIndex].Choices = make([]ActionDialogueChoiceDefinition, len(page.Choices))
		for choiceIndex, choice := range page.Choices {
			copied.Pages[pageIndex].Choices[choiceIndex] = choice
			if choice.Action != nil {
				action := *choice.Action
				if action.SuccessPageIndex != nil {
					value := *action.SuccessPageIndex
					action.SuccessPageIndex = &value
				}
				copied.Pages[pageIndex].Choices[choiceIndex].Action = &action
			}
			if choice.Navigation != nil {
				navigation := *choice.Navigation
				copied.Pages[pageIndex].Choices[choiceIndex].Navigation = &navigation
			}
		}
	}
	return copied
}
