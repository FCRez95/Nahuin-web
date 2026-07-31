import {
  changeProvisionalRegistryItemKind,
  createRegistryItem,
  createRegistryMonster,
  deleteRegistryMembership,
  isRegistrySelectionDirty,
  isPersistedRegistrySelection,
  moveDialoguePage,
  pendingRegistryDeletions,
  registryDeletionReferences,
  renameProvisionalRegistryItem,
  renameProvisionalRegistryMonster,
  removeDialoguePage,
  resetRegistrySelection,
  restoreRegistryMembership,
  selectionValidationIssues,
  suggestNestedId,
  touchRegistryDraft,
  type RegistryDraft
} from "./draft";
import {
  createDefaultItem,
  createDefaultMonster,
  type ItemCreationInput,
  type ItemKindChangeInput,
  type RegistryContentReference
} from "./membership";
import {
  DIALOGUE_ACTION_TYPES,
  ELEMENT_IDS,
  EQUIPMENT_SLOTS,
  EQUIPMENT_TYPES,
  ITEM_KINDS,
  NPC_ACTION_IDS,
  NPC_INTERACTION_TYPES,
  QUEST_REQUIREMENT_TYPES,
  SKILL_IDS,
  TRAINABLE_WEAPON_SKILL_IDS,
  WEAPON_SKILL_TYPES,
  type ActionDialogueChoiceDefinition,
  type ActionDialogueDefinition,
  type ContentRegistryV1,
  type DialogueChoiceDefinition,
  type DialogueDefinition,
  type ItemDefinition,
  type ItemKind,
  type MonsterDefinition,
  type NPCDefinition,
  type QuestDefinition,
  type RegistryCategory,
  type RegistrySelection
} from "./types";
import type { MonsterLairSnapshotV1 } from "../world/types";

export type RegistryEditorCallbacks = {
  onChange(): void;
  onMessage(message: string, error?: boolean): void;
  onNavigateReference(reference: RegistryContentReference): void;
};

type ItemComposer = {
  open: boolean;
  itemId: string;
  itemKind: "" | ItemDefinition["itemKind"];
  equipmentType: "" | NonNullable<ItemDefinition["equipment"]>["equipmentType"];
  weaponSkillType: "" | (typeof TRAINABLE_WEAPON_SKILL_IDS)[number];
};

type MonsterComposer = {
  open: boolean;
  monsterId: string;
};

type ItemRetypeComposer = {
  itemKind: "" | ItemDefinition["itemKind"];
  equipmentType: "" | NonNullable<ItemDefinition["equipment"]>["equipmentType"];
  weaponSkillType: "" | (typeof TRAINABLE_WEAPON_SKILL_IDS)[number];
};

export class RegistryEditorView {
  private draft?: RegistryDraft;
  private category?: RegistryCategory;
  private selection?: RegistrySelection;
  private locked = false;
  private monsterLairs?: MonsterLairSnapshotV1;
  private monsterDependenciesReady = false;
  private itemComposer: ItemComposer = {
    open: false,
    itemId: "",
    itemKind: "",
    equipmentType: "",
    weaponSkillType: ""
  };
  private monsterComposer: MonsterComposer = {
    open: false,
    monsterId: ""
  };
  private readonly itemRetypeComposers = new Map<
    string,
    ItemRetypeComposer
  >();

  constructor(
    private readonly listHost: HTMLElement,
    private readonly inspectorHost: HTMLElement,
    private readonly authoring: boolean,
    private readonly callbacks: RegistryEditorCallbacks
  ) {
    this.listHost.addEventListener("click", this.handleListClick);
    this.listHost.addEventListener("input", this.handleListInput);
    this.listHost.addEventListener("change", this.handleListChange);
    this.listHost.addEventListener("submit", this.handleListSubmit);
    this.inspectorHost.addEventListener("input", this.handleInput);
    this.inspectorHost.addEventListener("change", this.handleChange);
    this.inspectorHost.addEventListener("click", this.handleInspectorClick);
  }

  setDraft(draft: RegistryDraft) {
    this.draft = draft;
    this.render();
  }

  setMembershipContext(
    monsterLairs: MonsterLairSnapshotV1 | undefined,
    monsterDependenciesReady: boolean
  ) {
    this.monsterLairs = monsterLairs;
    this.monsterDependenciesReady = monsterDependenciesReady;
    if (this.category === "monsters") {
      this.render();
    }
  }

  openSelection(selection: RegistrySelection) {
    this.category = selection.category;
    this.selection = { ...selection };
    this.render();
  }

  showLoading(category: RegistryCategory) {
    this.category = category;
    this.selection = undefined;
    this.listHost.innerHTML = `
      <div class="registry-empty">
        <div class="loading-ring" aria-hidden="true"></div>
        <p class="eyebrow">Loading saved registry</p>
        <h2>Loading ${categoryTitle(category)}</h2>
        <p>Reading and validating the repository snapshot.</p>
      </div>
    `;
    this.inspectorHost.innerHTML = inspectorEmptyMarkup(
      "Registry details will appear after the saved snapshot is ready."
    );
  }

  showError(category: RegistryCategory, message: string) {
    this.category = category;
    this.selection = undefined;
    this.listHost.innerHTML = `
      <div class="registry-empty error-state">
        <div class="error-mark" aria-hidden="true">!</div>
        <p class="eyebrow">Registry unavailable</p>
        <h2>Could not load ${categoryTitle(category)}</h2>
        <p>${escapeHtml(message)}</p>
        <p>Choose the category again to retry, or return to a map.</p>
      </div>
    `;
    this.inspectorHost.innerHTML = inspectorEmptyMarkup(
      "The registry list remains recoverable from the catalog."
    );
  }

  selectCategory(category: RegistryCategory) {
    this.category = category;
    this.selection = undefined;
    this.render();
  }

  selectedCategory() {
    return this.category;
  }

  selectedEntry() {
    return this.selection;
  }

  setLocked(locked: boolean) {
    this.locked = locked;
    this.updateDisabledState();
  }

  refresh() {
    this.render();
  }

  private render() {
    if (!this.draft || !this.category) {
      this.listHost.innerHTML = registryEmptyMarkup(
        "Choose NPCs, Items, or Monsters from the Registry section."
      );
      this.inspectorHost.innerHTML = inspectorEmptyMarkup(
        "Select a registry category and entry to inspect its saved content."
      );
      return;
    }
    this.renderList();
    this.renderInspector();
    this.updateDisabledState();
  }

  private renderList() {
    const draft = this.draft!;
    const registry = draft.working;
    const category = this.category!;
    const groups =
      category === "npcs"
        ? groupNpcs(registry.npcs)
        : category === "items"
          ? groupItems(registry.items)
          : [{ label: "All monsters", entries: [...registry.monsters].sort(byMonster) }];
    const entryCount = groups.reduce(
      (count, group) => count + group.entries.length,
      0
    );
    const pending =
      category === "items" || category === "monsters"
        ? pendingRegistryDeletions(draft, category)
        : [];
    this.listHost.innerHTML = `
      <div class="registry-list-heading">
        <div>
          <p class="eyebrow">Saved content registry</p>
          <h2>${categoryTitle(category)}</h2>
        </div>
        <div class="registry-list-actions">
          <span>${entryCount.toLocaleString()} ${entryCount === 1 ? "entry" : "entries"}</span>
          ${
            category === "items" || category === "monsters"
              ? `<button type="button" class="compact-action" data-open-membership-composer ${
                  !this.authoring ? "disabled" : ""
                }>New ${category === "items" ? "item" : "monster"}</button>`
              : ""
          }
        </div>
      </div>
      ${this.renderMembershipComposer(category)}
      <div class="registry-groups">
        ${groups
          .map(
            (group) => `
              <section class="registry-group">
                <div class="registry-group-heading">
                  <h3>${escapeHtml(group.label)}</h3>
                  <span>${group.entries.length}</span>
                </div>
                <div class="registry-entry-list">
                  ${group.entries
                    .map((entry) => {
                      const id = entryId(category, entry);
                      const selection = { category, id } as RegistrySelection;
                      const dirty = isRegistrySelectionDirty(draft, selection);
                      const invalid =
                        selectionValidationIssues(draft, selection).length > 0;
                      const persisted = isPersistedRegistrySelection(
                        draft,
                        selection
                      );
                      const selected =
                        this.selection?.category === category &&
                        this.selection.id === id;
                      return `
                        <button
                          class="registry-entry${selected ? " is-selected" : ""}${dirty ? " is-dirty" : ""}${invalid ? " is-invalid" : ""}"
                          type="button"
                          data-registry-entry="${escapeAttribute(id)}"
                          aria-pressed="${selected}"
                        >
                          <span>
                            <strong>${escapeHtml(entryName(category, entry))}</strong>
                            <small>${escapeHtml(id)}</small>
                          </span>
                          <span class="registry-entry-state">
                            ${invalid ? '<i aria-label="Invalid draft">!</i>' : ""}
                            ${!persisted ? '<i class="new-pill">New</i>' : ""}
                            ${dirty ? '<i class="dirty-dot" aria-label="Unsaved changes"></i>' : ""}
                            <b aria-hidden="true">→</b>
                          </span>
                        </button>
                      `;
                    })
                    .join("")}
                </div>
              </section>
            `
          )
          .join("")}
        ${
          pending.length > 0
            ? `
              <section class="registry-group registry-pending-group">
                <div class="registry-group-heading">
                  <h3>Pending deletions</h3>
                  <span>${pending.length}</span>
                </div>
                <div class="registry-entry-list">
                  ${pending
                    .map(
                      ({ selection, displayName }) => `
                        <div class="registry-entry registry-pending-entry">
                          <span>
                            <strong>${escapeHtml(displayName)}</strong>
                            <small>${escapeHtml(selection.id)}</small>
                          </span>
                          <button
                            type="button"
                            class="compact-action"
                            data-restore-membership="${escapeAttribute(selection.id)}"
                          >Restore</button>
                        </div>
                      `
                    )
                    .join("")}
                </div>
              </section>
            `
            : ""
        }
      </div>
    `;
  }

  private renderMembershipComposer(category: RegistryCategory) {
    if (category === "items" && this.itemComposer.open) {
      const composer = this.itemComposer;
      const equipment = composer.itemKind === "equipment";
      const weapon =
        equipment && composer.equipmentType === "weapon";
      const valid = this.itemComposerInput() !== undefined;
      return `
        <form class="registry-membership-composer" data-item-composer>
          <div class="section-heading">
            <div>
              <p class="eyebrow">Transient composer</p>
              <h3>New item</h3>
            </div>
            <button type="button" data-cancel-membership-composer>Cancel</button>
          </div>
          <label class="registry-field">
            <span>Stable item ID</span>
            <input type="text" value="${escapeAttribute(composer.itemId)}" data-item-composer-id>
          </label>
          ${selectMarkup(
            "Item kind",
            composer.itemKind,
            ["", ...ITEM_KINDS],
            "data-item-composer-kind",
            "Choose a kind"
          )}
          ${
            equipment
              ? selectMarkup(
                  "Equipment type",
                  composer.equipmentType,
                  ["", ...EQUIPMENT_TYPES],
                  "data-item-composer-equipment",
                  "Choose a type"
                )
              : ""
          }
          ${
            weapon
              ? selectMarkup(
                  "Weapon skill",
                  composer.weaponSkillType,
                  ["", ...TRAINABLE_WEAPON_SKILL_IDS],
                  "data-item-composer-skill",
                  "Choose a skill"
                )
              : ""
          }
          <p class="registry-help">
            The composer stays outside the repository draft until its stable structure is complete.
          </p>
          <button type="submit" class="primary-lair-action" ${
            valid ? "" : 'disabled data-structural-disabled="true"'
          }>
            Create item draft
          </button>
        </form>
      `;
    }
    if (category === "monsters" && this.monsterComposer.open) {
      const valid = this.monsterComposerInput() !== undefined;
      return `
        <form class="registry-membership-composer" data-monster-composer>
          <div class="section-heading">
            <div>
              <p class="eyebrow">Transient composer</p>
              <h3>New monster</h3>
            </div>
            <button type="button" data-cancel-membership-composer>Cancel</button>
          </div>
          <label class="registry-field">
            <span>Stable monster ID</span>
            <input type="text" value="${escapeAttribute(this.monsterComposer.monsterId)}" data-monster-composer-id>
          </label>
          <p class="registry-help">
            The monster starts with conservative statistics and an empty owned loot table.
          </p>
          <button type="submit" class="primary-lair-action" ${
            valid ? "" : 'disabled data-structural-disabled="true"'
          }>
            Create monster draft
          </button>
        </form>
      `;
    }
    return "";
  }

  private renderInspector() {
    const draft = this.draft!;
    const selection = this.selection;
    if (!selection) {
      this.inspectorHost.innerHTML = inspectorEmptyMarkup(
        `Choose ${categoryEntryPrompt(this.category!)} to view and edit its details.`
      );
      return;
    }
    const dirty = isRegistrySelectionDirty(draft, selection);
    const issues = selectionValidationIssues(draft, selection);
    const membership =
      selection.category === "items" || selection.category === "monsters";
    const persisted = isPersistedRegistrySelection(draft, selection);
    const references = membership
      ? registryDeletionReferences(
          draft,
          selection,
          this.monsterLairs
        )
      : [];
    const dependenciesUnavailable =
      selection.category === "monsters" &&
      !this.monsterDependenciesReady;
    const content =
      selection.category === "npcs"
        ? this.renderNpc(selection.id)
        : selection.category === "items"
          ? this.renderItem(selection.id)
          : this.renderMonster(selection.id);
    this.inspectorHost.innerHTML = `
      <div class="registry-inspector-header">
        <p class="eyebrow">${this.authoring ? "Repository draft" : "Read-only snapshot"}</p>
        <h2>${escapeHtml(selectedDisplayName(draft.working, selection))}</h2>
        <code>${escapeHtml(selection.id)}</code>
        <span class="registry-record-status${dirty ? " is-dirty" : ""}">
          ${
            this.authoring
              ? !persisted
                ? "New repository entry"
                : dirty
                ? "Unsaved repository changes"
                : "Matches saved repository"
              : "Read-only build snapshot"
          }
        </span>
      </div>
      <div class="registry-validation-summary" data-registry-issues ${
        issues.length === 0 ? "hidden" : ""
      }>
        <strong>${issues.length} validation ${pluralize(issues.length, "issue")}</strong>
        <ul>${issues
          .slice(0, 8)
          .map(
            (entry) =>
              `<li><code>${escapeHtml(entry.path)}</code> ${escapeHtml(entry.message)}</li>`
          )
          .join("")}</ul>
        ${issues.length > 8 ? `<p>And ${issues.length - 8} more.</p>` : ""}
      </div>
      <div class="registry-form">${content}</div>
      ${membership ? this.renderMembershipReferences(references, dependenciesUnavailable) : ""}
      <button
        class="reset-button"
        type="button"
        data-reset-registry-entry
        ${!this.authoring || !dirty ? "disabled" : ""}
      >${persisted ? "Reset selected entry" : `Discard new ${selection.category === "items" ? "item" : "monster"}`}</button>
      ${
        membership && persisted
          ? `
            <button
              class="reset-button danger"
              type="button"
              data-delete-membership
              ${
                !this.authoring ||
                dependenciesUnavailable ||
                references.length > 0
                  ? 'disabled data-structural-disabled="true"'
                  : ""
              }
            >Delete ${selection.category === "items" ? "item" : "monster"}</button>
          `
          : ""
      }
      <div class="session-note">
        <span aria-hidden="true">◇</span>
        <p>${
          this.authoring
            ? "<strong>Repository backed.</strong> Invalid drafts stay in this session, but Save all changes remains unavailable until they are fixed."
            : "<strong>Read-only preview.</strong> Run pnpm dev to edit saved registry content."
        }</p>
      </div>
    `;
  }

  private renderMembershipReferences(
    references: readonly RegistryContentReference[],
    dependenciesUnavailable: boolean
  ) {
    if (dependenciesUnavailable) {
      return `
        <section class="registry-reference-summary is-loading">
          <strong>Checking monster-lair references…</strong>
          <p>Monster deletion becomes available after saved world content loads.</p>
        </section>
      `;
    }
    if (references.length === 0) {
      return `
        <section class="registry-reference-summary is-clear">
          <strong>No blocking references</strong>
          <p>This definition can be deleted without cascading into other authored content.</p>
        </section>
      `;
    }
    return `
      <section class="registry-reference-summary is-blocked">
        <strong>${references.length} blocking ${pluralize(references.length, "reference")}</strong>
        <p>Redirect or remove every reference before deleting this definition.</p>
        <div class="registry-reference-list">
          ${references
            .map(
              (reference, index) => `
                <div class="registry-reference-row">
                  <span>
                    <b>${escapeHtml(reference.ownerLabel)}</b>
                    <code>${escapeHtml(reference.path)}</code>
                  </span>
                  ${
                    reference.navigation
                      ? `<button type="button" data-open-registry-reference="${index}">Open</button>`
                      : ""
                  }
                </div>
              `
            )
            .join("")}
        </div>
      </section>
    `;
  }

  private renderNpc(npcId: string) {
    const registry = this.draft!.working;
    const index = registry.npcs.findIndex((entry) => entry.npcId === npcId);
    const npc = registry.npcs[index];
    if (!npc) return missingMarkup("NPC");
    const base = `npcs.${index}`;
    let ownedContent = "";
    if (npc.interactionType === "quest_dialogue") {
      ownedContent = this.renderQuestGiver(npc);
    } else if (npc.interactionType === "information_dialogue") {
      ownedContent = this.renderInformationNpc(npc);
    } else if (npc.interactionType === "action_dialogue") {
      ownedContent = this.renderActionNpc(npc);
    } else if (npc.interactionType === "merchant") {
      ownedContent = this.renderMerchantNpc(npc);
    }
    return `
      ${section(
        "NPC definition",
        `
          ${readonlyField("NPC ID", npc.npcId)}
          ${textField("Name", `${base}.name`, npc.name)}
          <div class="registry-field-row">
            ${numberField("Body radius", `${base}.bodyRadius`, npc.bodyRadius, 0.01)}
            ${numberField(
              "Interaction distance",
              `${base}.interactionDistance`,
              npc.interactionDistance,
              0.01
            )}
          </div>
          ${textField("Visual ID", `${base}.visualId`, npc.visualId)}
          ${readonlyField(
            "Interaction type",
            displayEnum(npc.interactionType)
          )}
          ${readonlyField("Owned content ID", npc.interactionContentId)}
        `
      )}
      ${ownedContent}
    `;
  }

  private renderQuestGiver(npc: NPCDefinition) {
    const registry = this.draft!.working;
    const groupIndex = registry.questDialogueGroups.findIndex(
      (entry) => entry.id === npc.interactionContentId
    );
    const group = registry.questDialogueGroups[groupIndex];
    if (!group) return missingMarkup("Quest dialogue group");
    const setById = new Map(
      registry.dialogueSets.map((entry, index) => [
        entry.id,
        { entry, index }
      ])
    );
    const dialogueIds = new Set<string>([
      group.offerDialogueId,
      group.allCompletedDialogueId
    ]);
    if (group.unavailableDialogueId) {
      dialogueIds.add(group.unavailableDialogueId);
    }
    const lessons = group.lessonSetIds
      .map((setId, lessonIndex) => {
        const found = setById.get(setId);
        if (!found) return missingMarkup(`Dialogue set ${setId}`);
        const questIndex = registry.quests.findIndex(
          (quest) => quest.questId === found.entry.questId
        );
        const quest = registry.quests[questIndex];
        for (const id of [
          found.entry.offerDialogueId,
          found.entry.activeDialogueId,
          found.entry.readyDialogueId,
          found.entry.completedDialogueId
        ]) {
          dialogueIds.add(id);
        }
        return `
          <details class="registry-card" open>
            <summary>
              <span><strong>${escapeHtml(quest?.title ?? found.entry.questId)}</strong><small>${escapeHtml(found.entry.id)}</small></span>
              ${moveButtons(
                `questDialogueGroups.${groupIndex}.lessonSetIds`,
                lessonIndex,
                group.lessonSetIds.length,
                false
              )}
            </summary>
            ${
              quest
                ? this.renderQuest(quest, questIndex)
                : missingMarkup("Quest definition")
            }
            ${section(
              "Dialogue set bindings",
              `
                ${readonlyField("Set ID", found.entry.id)}
                ${readonlyField("Quest ID", found.entry.questId)}
                ${readonlyField("Offer dialogue", found.entry.offerDialogueId)}
                ${readonlyField("Active dialogue", found.entry.activeDialogueId)}
                ${readonlyField("Ready dialogue", found.entry.readyDialogueId)}
                ${readonlyField(
                  "Completed dialogue",
                  found.entry.completedDialogueId
                )}
              `,
              "subsection"
            )}
          </details>
        `;
      })
      .join("");
    const dialogues = [...dialogueIds]
      .map((id) => {
        const dialogueIndex = registry.dialogues.findIndex(
          (entry) => entry.id === id
        );
        const dialogue = registry.dialogues[dialogueIndex];
        return dialogue
          ? this.renderDialogue(dialogue, dialogueIndex)
          : missingMarkup(`Dialogue ${id}`);
      })
      .join("");
    return `
      ${section(
        "Quest giver graph",
        `
          ${readonlyField("Dialogue group ID", group.id)}
          ${readonlyField("Quest giver ID", group.questGiverId)}
          ${readonlyField("Offer dialogue", group.offerDialogueId)}
          ${readonlyField("All-completed dialogue", group.allCompletedDialogueId)}
          ${readonlyField(
            "Unavailable dialogue",
            group.unavailableDialogueId || "None"
          )}
          <p class="registry-help">Lesson order is semantic. Use the arrow controls on each lesson.</p>
        `
      )}
      ${section("Owned quests", lessons)}
      ${section("Owned dialogue content", dialogues)}
    `;
  }

  private renderQuest(quest: QuestDefinition, questIndex: number) {
    const registry = this.draft!.working;
    const base = `quests.${questIndex}`;
    return `
      ${section(
        "Quest definition",
        `
          ${readonlyField("Quest ID", quest.questId)}
          ${textField("Title", `${base}.title`, quest.title)}
          ${textareaField("Description", `${base}.description`, quest.description)}
          ${readonlyField("Quest giver", quest.questGiverId)}
          <div class="registry-field-row">
            ${numberField(
              "Experience reward",
              `${base}.rewardExperience`,
              quest.rewardExperience,
              1
            )}
            ${selectField(
              "Learned skill",
              `${base}.rewardLearnedSkill`,
              quest.rewardLearnedSkill,
              ["", ...SKILL_IDS],
              "None"
            )}
          </div>
        `,
        "subsection"
      )}
      ${arraySection(
        "Requirements",
        `${base}.requirements`,
        "quest-requirement",
        quest.questId,
        quest.requirements
          .map((requirement, index) =>
            this.renderQuestRequirement(requirement, base, index, quest)
          )
          .join("")
      )}
      ${arraySection(
        "Reveal items",
        `${base}.revealItemRequirements`,
        "reveal-item",
        quest.questId,
        quest.revealItemRequirements
          .map(
            (requirement, index) => `
              <div class="array-card">
                ${moveButtons(
                  `${base}.revealItemRequirements`,
                  index,
                  quest.revealItemRequirements.length
                )}
                ${selectField(
                  "Item",
                  `${base}.revealItemRequirements.${index}.itemId`,
                  requirement.itemId,
                  registry.items.map((entry) => entry.itemId)
                )}
                ${numberField(
                  "Required quantity",
                  `${base}.revealItemRequirements.${index}.requiredQuantity`,
                  requirement.requiredQuantity,
                  1
                )}
                ${checkboxField(
                  "Consume on acceptance",
                  `${base}.revealItemRequirements.${index}.consumeOnAcceptance`,
                  requirement.consumeOnAcceptance
                )}
              </div>
            `
          )
          .join("")
      )}
      ${stringReferenceArray(
        "Acceptance items",
        `${base}.acceptanceItemIds`,
        quest.acceptanceItemIds,
        registry.items.map((entry) => entry.itemId),
        "acceptance-item",
        quest.questId
      )}
      ${arraySection(
        "Item rewards",
        `${base}.rewardItems`,
        "reward-item",
        quest.questId,
        quest.rewardItems
          .map(
            (reward, index) => `
              <div class="array-card">
                ${moveButtons(
                  `${base}.rewardItems`,
                  index,
                  quest.rewardItems.length
                )}
                ${selectField(
                  "Item",
                  `${base}.rewardItems.${index}.itemId`,
                  reward.itemId,
                  registry.items.map((entry) => entry.itemId)
                )}
                ${numberField(
                  "Quantity",
                  `${base}.rewardItems.${index}.quantity`,
                  reward.quantity,
                  1
                )}
              </div>
            `
          )
          .join("")
      )}
    `;
  }

  private renderQuestRequirement(
    requirement: QuestDefinition["requirements"][number],
    questBase: string,
    index: number,
    quest: QuestDefinition
  ) {
    const base = `${questBase}.requirements.${index}`;
    const targetType =
      requirement.type === "talk_to_npc" ||
      requirement.type === "return_to_quest_giver";
    const skillType =
      requirement.type === "weapon_hits" ||
      requirement.type === "monster_kills";
    const editableId = !this.draft!.baseline.quests
      .find((entry) => entry.questId === quest.questId)
      ?.requirements.some(
        (entry) => entry.requirementId === requirement.requirementId
      );
    return `
      <div class="array-card">
        ${moveButtons(
          `${questBase}.requirements`,
          index,
          quest.requirements.length
        )}
        ${
          editableId
            ? textField(
                "Requirement ID",
                `${base}.requirementId`,
                requirement.requirementId
              )
            : readonlyField("Requirement ID", requirement.requirementId)
        }
        ${selectField(
          "Requirement type",
          `${base}.type`,
          requirement.type,
          QUEST_REQUIREMENT_TYPES,
          undefined,
          true
        )}
        ${
          targetType
            ? selectField(
                "Target NPC",
                `${base}.targetId`,
                requirement.targetId,
                this.draft!.working.npcs.map((entry) => entry.npcId)
              )
            : ""
        }
        ${
          skillType
            ? selectField(
                "Required skill",
                `${base}.requiredSkillId`,
                requirement.requiredSkillId,
                TRAINABLE_WEAPON_SKILL_IDS
              )
            : ""
        }
        ${numberField(
          "Required count",
          `${base}.requiredCount`,
          requirement.requiredCount,
          1
        )}
        ${textareaField("Objective text", `${base}.text`, requirement.text)}
      </div>
    `;
  }

  private renderDialogue(dialogue: DialogueDefinition, dialogueIndex: number) {
    const base = `dialogues.${dialogueIndex}`;
    return `
      <details class="registry-card">
        <summary><span><strong>${escapeHtml(dialogue.speakerName)}</strong><small>${escapeHtml(dialogue.id)}</small></span></summary>
        ${readonlyField("Dialogue ID", dialogue.id)}
        ${textField("Speaker name", `${base}.speakerName`, dialogue.speakerName)}
        <div class="nested-array-heading">
          <h4>Pages</h4>
          ${addButton(`${base}.pages`, "dialogue-page", dialogue.id, "Add page")}
        </div>
        ${dialogue.pages
          .map((page, pageIndex) => {
            const pageBase = `${base}.pages.${pageIndex}`;
            return `
              <div class="dialogue-page">
                <div class="dialogue-page-heading">
                  <strong>Page ${pageIndex + 1}</strong>
                  ${pageButtons("dialogues", dialogue.id, pageIndex, dialogue.pages.length)}
                </div>
                ${textareaField("Text", `${pageBase}.text`, page.text)}
                ${triStateField(
                  "Allow Back",
                  `${pageBase}.allowBack`,
                  page.allowBack
                )}
                ${optionalTaskStatus(pageBase, page.taskStatus)}
                <div class="nested-array-heading">
                  <h5>Choices</h5>
                  ${addButton(
                    `${pageBase}.choices`,
                    "dialogue-choice",
                    dialogue.id,
                    "Add choice"
                  )}
                </div>
                ${page.choices
                  .map((choice, choiceIndex) =>
                    this.renderDialogueChoice(
                      choice,
                      dialogue,
                      pageBase,
                      choiceIndex
                    )
                  )
                  .join("")}
              </div>
            `;
          })
          .join("")}
      </details>
    `;
  }

  private renderDialogueChoice(
    choice: DialogueChoiceDefinition,
    dialogue: DialogueDefinition,
    pageBase: string,
    choiceIndex: number
  ) {
    const base = `${pageBase}.choices.${choiceIndex}`;
    const editableId = !this.draft!.baseline.dialogues
      .find((entry) => entry.id === dialogue.id)
      ?.pages.flatMap((page) => page.choices)
      .some((entry) => entry.choiceId === choice.choiceId);
    const semantic = choice.action ? "action" : "navigation";
    return `
      <div class="choice-card">
        ${moveButtons(
          `${pageBase}.choices`,
          choiceIndex,
          readPath(this.draft!.working, `${pageBase}.choices`).length
        )}
        ${
          editableId
            ? textField("Choice ID", `${base}.choiceId`, choice.choiceId)
            : readonlyField("Choice ID", choice.choiceId)
        }
        ${textField("Label", `${base}.label`, choice.label)}
        ${selectField(
          "Semantic",
          `${base}.__semantic`,
          semantic,
          ["action", "navigation"],
          undefined,
          true,
          `data-choice-semantic="${base}" data-choice-kind="quest"`
        )}
        ${
          choice.action
            ? `
                ${selectField(
                  "Action",
                  `${base}.action.type`,
                  choice.action.type,
                  DIALOGUE_ACTION_TYPES
                )}
                ${selectField(
                  "Quest",
                  `${base}.action.questId`,
                  choice.action.questId,
                  this.draft!.working.quests.map((entry) => entry.questId)
                )}
                ${pageIndexField(
                  "Success page",
                  `${base}.action.successPageIndex`,
                  choice.action.successPageIndex,
                  dialogue.pages.length,
                  true
                )}
              `
            : choice.navigation
              ? `
                  ${selectField(
                    "Quest",
                    `${base}.navigation.questId`,
                    choice.navigation.questId,
                    this.draft!.working.quests.map((entry) => entry.questId)
                  )}
                  ${pageIndexField(
                    "Next page",
                    `${base}.navigation.nextPageIndex`,
                    choice.navigation.nextPageIndex,
                    dialogue.pages.length
                  )}
                `
              : ""
        }
      </div>
    `;
  }

  private renderInformationNpc(npc: NPCDefinition) {
    const registry = this.draft!.working;
    const index = registry.informationDialogues.findIndex(
      (entry) => entry.id === npc.interactionContentId
    );
    const dialogue = registry.informationDialogues[index];
    if (!dialogue) return missingMarkup("Information dialogue");
    const base = `informationDialogues.${index}`;
    return section(
      "Information dialogue",
      `
        ${readonlyField("Dialogue ID", dialogue.id)}
        ${textField("Title", `${base}.title`, dialogue.title)}
        ${textareaField(
          "Introduction",
          `${base}.introduction`,
          dialogue.introduction
        )}
        <div class="nested-array-heading">
          <h4>Topics</h4>
          ${addButton(`${base}.topics`, "information-topic", dialogue.id, "Add topic")}
        </div>
        ${dialogue.topics
          .map((topic, topicIndex) => {
            const topicBase = `${base}.topics.${topicIndex}`;
            const editableId = !this.draft!.baseline.informationDialogues
              .find((entry) => entry.id === dialogue.id)
              ?.topics.some((entry) => entry.topicId === topic.topicId);
            return `
              <div class="array-card">
                ${moveButtons(`${base}.topics`, topicIndex, dialogue.topics.length)}
                ${
                  editableId
                    ? textField("Topic ID", `${topicBase}.topicId`, topic.topicId)
                    : readonlyField("Topic ID", topic.topicId)
                }
                ${selectField(
                  "Parent topic",
                  `${topicBase}.parentTopicId`,
                  topic.parentTopicId,
                  [
                    "",
                    ...dialogue.topics
                      .slice(0, topicIndex)
                      .map((entry) => entry.topicId)
                  ],
                  "None"
                )}
                ${textField("Label", `${topicBase}.label`, topic.label)}
                ${textareaField("Text", `${topicBase}.text`, topic.text)}
              </div>
            `;
          })
          .join("")}
      `
    );
  }

  private renderActionNpc(npc: NPCDefinition) {
    const registry = this.draft!.working;
    const index = registry.actionDialogues.findIndex(
      (entry) => entry.id === npc.interactionContentId
    );
    const dialogue = registry.actionDialogues[index];
    if (!dialogue) return missingMarkup("Action dialogue");
    const base = `actionDialogues.${index}`;
    return section(
      "Action dialogue",
      `
        ${readonlyField("Dialogue ID", dialogue.id)}
        ${textField("Speaker name", `${base}.speakerName`, dialogue.speakerName)}
        <div class="nested-array-heading">
          <h4>Pages</h4>
          ${addButton(`${base}.pages`, "action-page", dialogue.id, "Add page")}
        </div>
        ${dialogue.pages
          .map((page, pageIndex) => {
            const pageBase = `${base}.pages.${pageIndex}`;
            return `
              <div class="dialogue-page">
                <div class="dialogue-page-heading">
                  <strong>Page ${pageIndex + 1}</strong>
                  ${pageButtons(
                    "actionDialogues",
                    dialogue.id,
                    pageIndex,
                    dialogue.pages.length
                  )}
                </div>
                ${textareaField("Text", `${pageBase}.text`, page.text)}
                ${triStateField(
                  "Allow Back",
                  `${pageBase}.allowBack`,
                  page.allowBack
                )}
                <div class="nested-array-heading">
                  <h5>Choices</h5>
                  ${addButton(
                    `${pageBase}.choices`,
                    "action-choice",
                    dialogue.id,
                    "Add choice"
                  )}
                </div>
                ${page.choices
                  .map((choice, choiceIndex) =>
                    this.renderActionChoice(
                      choice,
                      dialogue,
                      pageBase,
                      choiceIndex
                    )
                  )
                  .join("")}
              </div>
            `;
          })
          .join("")}
      `
    );
  }

  private renderActionChoice(
    choice: ActionDialogueChoiceDefinition,
    dialogue: ActionDialogueDefinition,
    pageBase: string,
    choiceIndex: number
  ) {
    const base = `${pageBase}.choices.${choiceIndex}`;
    const editableId = !this.draft!.baseline.actionDialogues
      .find((entry) => entry.id === dialogue.id)
      ?.pages.flatMap((page) => page.choices)
      .some((entry) => entry.choiceId === choice.choiceId);
    const semantic = choice.action
      ? "action"
      : choice.navigation
        ? "navigation"
        : "close";
    return `
      <div class="choice-card">
        ${moveButtons(
          `${pageBase}.choices`,
          choiceIndex,
          readPath(this.draft!.working, `${pageBase}.choices`).length
        )}
        ${
          editableId
            ? textField("Choice ID", `${base}.choiceId`, choice.choiceId)
            : readonlyField("Choice ID", choice.choiceId)
        }
        ${textField("Label", `${base}.label`, choice.label)}
        ${selectField(
          "Semantic",
          `${base}.__semantic`,
          semantic,
          ["action", "navigation", "close"],
          undefined,
          true,
          `data-choice-semantic="${base}" data-choice-kind="action"`
        )}
        ${
          choice.action
            ? `
                ${selectField(
                  "NPC action",
                  `${base}.action.actionId`,
                  choice.action.actionId,
                  NPC_ACTION_IDS
                )}
                ${pageIndexField(
                  "Success page",
                  `${base}.action.successPageIndex`,
                  choice.action.successPageIndex,
                  dialogue.pages.length,
                  true
                )}
              `
            : choice.navigation
              ? pageIndexField(
                  "Next page",
                  `${base}.navigation.nextPageIndex`,
                  choice.navigation.nextPageIndex,
                  dialogue.pages.length
                )
              : ""
        }
      </div>
    `;
  }

  private renderMerchantNpc(npc: NPCDefinition) {
    const registry = this.draft!.working;
    const index = registry.merchants.findIndex(
      (entry) => entry.id === npc.interactionContentId
    );
    const merchant = registry.merchants[index];
    if (!merchant) return missingMarkup("Merchant");
    const base = `merchants.${index}`;
    return section(
      "Merchant inventory",
      `
        ${readonlyField("Merchant ID", merchant.id)}
        ${textareaField("Greeting", `${base}.greeting`, merchant.greeting)}
        <div class="nested-array-heading">
          <h4>Inventory rows</h4>
          ${addButton(`${base}.items`, "merchant-item", merchant.id, "Add row")}
        </div>
        ${merchant.items
          .map(
            (item, itemIndex) => `
              <div class="array-card">
                ${moveButtons(`${base}.items`, itemIndex, merchant.items.length)}
                ${selectField(
                  "Item",
                  `${base}.items.${itemIndex}.itemId`,
                  item.itemId,
                  registry.items.map((entry) => entry.itemId)
                )}
                ${nullableNumberField(
                  "Player buy price",
                  `${base}.items.${itemIndex}.playerBuyPrice`,
                  item.playerBuyPrice
                )}
                ${nullableNumberField(
                  "Player sell price",
                  `${base}.items.${itemIndex}.playerSellPrice`,
                  item.playerSellPrice
                )}
              </div>
            `
          )
          .join("")}
      `
    );
  }

  private renderItem(itemId: string) {
    const registry = this.draft!.working;
    const index = registry.items.findIndex((entry) => entry.itemId === itemId);
    const item = registry.items[index];
    if (!item) return missingMarkup("Item");
    const base = `items.${index}`;
    const persisted = isPersistedRegistrySelection(this.draft!, {
      category: "items",
      id: itemId
    });
    let specific = "";
    if (item.itemKind === "equipment" && item.equipment) {
      const equipment = item.equipment;
      specific = section(
        "Equipment details",
        `
          ${selectField(
            "Equipment type",
            `${base}.equipment.equipmentType`,
            equipment.equipmentType,
            EQUIPMENT_TYPES,
            undefined,
            true
          )}
          ${numberField(
            "Required level",
            `${base}.equipment.requiredLevel`,
            equipment.requiredLevel,
            1
          )}
          ${checkboxArray(
            "Allowed slots",
            `${base}.equipment.allowedSlots`,
            equipment.allowedSlots,
            EQUIPMENT_SLOTS
          )}
          <div class="registry-field-row">
            ${numberField(
              "Attack bonus",
              `${base}.equipment.attackPowerBonus`,
              equipment.attackPowerBonus,
              1
            )}
            ${numberField(
              "Defense bonus",
              `${base}.equipment.defenseBonus`,
              equipment.defenseBonus,
              1
            )}
          </div>
          <div class="registry-field-row">
            ${numberField(
              "Attack interval",
              `${base}.equipment.attackInterval`,
              equipment.attackInterval,
              0.01
            )}
            ${numberField(
              "Attack range",
              `${base}.equipment.attackRange`,
              equipment.attackRange,
              0.01
            )}
          </div>
          ${selectField(
            "Weapon skill",
            `${base}.equipment.weaponSkillType`,
            equipment.weaponSkillType,
            ["", ...WEAPON_SKILL_TYPES],
            "None"
          )}
          <h4>Skill bonuses</h4>
          <div class="skill-bonus-grid">
            ${Object.entries(equipment.skillBonuses)
              .map(([key, value]) =>
                numberField(
                  displayEnum(key),
                  `${base}.equipment.skillBonuses.${key}`,
                  value,
                  1
                )
              )
              .join("")}
          </div>
        `
      );
    } else if (item.itemKind === "consumable" && item.consumable) {
      specific = section(
        "Consumable details",
        numberField(
          "Health restored",
          `${base}.consumable.healthRestoreAmount`,
          item.consumable.healthRestoreAmount,
          1
        )
      );
    } else {
      specific = section(
        "Ingredient details",
        '<p class="registry-help">Ingredients currently have no kind-specific fields.</p>'
      );
    }
    return `
      ${section(
        "Item definition",
        `
          ${
            persisted
              ? readonlyField("Item ID", item.itemId)
              : membershipIdField(
                  "Item ID",
                  item.itemId,
                  "data-provisional-item-id"
                )
          }
          ${textField("Name", `${base}.name`, item.name)}
          ${textareaField("Description", `${base}.description`, item.description)}
          ${
            persisted
              ? readonlyField("Item kind", displayEnum(item.itemKind))
              : `
                ${readonlyField("Item kind", displayEnum(item.itemKind))}
                <button type="button" class="compact-action" data-open-item-retype>
                  Change provisional kind
                </button>
              `
          }
        `
      )}
      ${!persisted ? this.renderItemRetype(item) : ""}
      ${specific}
    `;
  }

  private renderItemRetype(item: ItemDefinition) {
    const composer = this.itemRetypeComposers.get(item.itemId);
    if (!composer) return "";
    const equipment = composer.itemKind === "equipment";
    const weapon =
      equipment && composer.equipmentType === "weapon";
    const input = itemRetypeInput(composer);
    return section(
      "Change provisional item kind",
      `
        <p class="registry-help">
          Applying this change replaces the current kind-specific fields with canonical defaults.
        </p>
        ${selectMarkup(
          "New item kind",
          composer.itemKind,
          ["", ...ITEM_KINDS],
          "data-item-retype-kind",
          "Choose a kind"
        )}
        ${
          equipment
            ? selectMarkup(
                "Equipment type",
                composer.equipmentType,
                ["", ...EQUIPMENT_TYPES],
                "data-item-retype-equipment",
                "Choose a type"
              )
            : ""
        }
        ${
          weapon
            ? selectMarkup(
                "Weapon skill",
                composer.weaponSkillType,
                ["", ...TRAINABLE_WEAPON_SKILL_IDS],
                "data-item-retype-skill",
                "Choose a skill"
              )
            : ""
        }
        <div class="registry-membership-actions">
          <button type="button" data-cancel-item-retype>Cancel</button>
          <button type="button" data-apply-item-retype ${
            input ? "" : 'disabled data-structural-disabled="true"'
          }>Apply kind change</button>
        </div>
      `,
      "registry-retype-section"
    );
  }

  private renderMonster(monsterId: string) {
    const registry = this.draft!.working;
    const index = registry.monsters.findIndex(
      (entry) => entry.monsterId === monsterId
    );
    const monster = registry.monsters[index];
    if (!monster) return missingMarkup("Monster");
    const base = `monsters.${index}`;
    const tableIndex = registry.monsterLootTables.findIndex(
      (entry) => entry.monsterId === monsterId
    );
    const table = registry.monsterLootTables[tableIndex];
    const persisted = isPersistedRegistrySelection(this.draft!, {
      category: "monsters",
      id: monsterId
    });
    const numericFields: Array<[string, keyof MonsterDefinition, number]> = [
      ["Maximum HP", "maxHp", 1],
      ["Experience reward", "experienceReward", 1],
      ["Attack power", "attackPower", 1],
      ["Attack interval", "attackInterval", 0.01],
      ["Attack range", "attackRange", 0.01],
      ["Movement speed", "movementSpeed", 0.01],
      ["Aggro range", "aggroRange", 0.01],
      ["Chase range", "chaseRange", 0.01],
      ["Dodge chance", "dodgeChance", 0.01],
      ["Block chance", "blockChance", 0.01],
      ["Defense", "defense", 1],
      ["HP regeneration", "hpRegen", 0.01],
      ["Mana regeneration", "manaRegen", 0.01]
    ];
    return `
      ${section(
        "Monster definition",
        `
          ${
            persisted
              ? readonlyField("Monster ID", monster.monsterId)
              : membershipIdField(
                  "Monster ID",
                  monster.monsterId,
                  "data-provisional-monster-id"
                )
          }
          <div class="monster-stat-grid">
            ${numericFields
              .map(([label, key, step]) =>
                numberField(label, `${base}.${key}`, monster[key] as number, step)
              )
              .join("")}
          </div>
          ${checkboxArray(
            "Elemental resistances",
            `${base}.elementalResistances`,
            monster.elementalResistances,
            ELEMENT_IDS
          )}
          ${checkboxArray(
            "Elemental weaknesses",
            `${base}.elementalWeaknesses`,
            monster.elementalWeaknesses,
            ELEMENT_IDS
          )}
        `
      )}
      ${
        table
          ? arraySection(
              "Loot table",
              `monsterLootTables.${tableIndex}.entries`,
              "loot-entry",
              monster.monsterId,
              table.entries
                .map(
                  (entry, entryIndex) => `
                    <div class="array-card">
                      ${moveButtons(
                        `monsterLootTables.${tableIndex}.entries`,
                        entryIndex,
                        table.entries.length
                      )}
                      ${selectField(
                        "Item",
                        `monsterLootTables.${tableIndex}.entries.${entryIndex}.itemId`,
                        entry.itemId,
                        registry.items.map((item) => item.itemId)
                      )}
                      ${numberField(
                        "Drop chance",
                        `monsterLootTables.${tableIndex}.entries.${entryIndex}.dropChance`,
                        entry.dropChance,
                        0.01
                      )}
                      <div class="registry-field-row">
                        ${numberField(
                          "Minimum quantity",
                          `monsterLootTables.${tableIndex}.entries.${entryIndex}.minQuantity`,
                          entry.minQuantity,
                          1
                        )}
                        ${numberField(
                          "Maximum quantity",
                          `monsterLootTables.${tableIndex}.entries.${entryIndex}.maxQuantity`,
                          entry.maxQuantity,
                          1
                        )}
                      </div>
                    </div>
                  `
                )
                .join("")
            )
          : missingMarkup("Loot table")
      }
    `;
  }

  private readonly handleListClick = (event: Event) => {
    if (this.locked) return;
    const target = event.target as Element;
    const open = target.closest<HTMLButtonElement>(
      "[data-open-membership-composer]"
    );
    if (open && this.authoring && this.category) {
      if (this.category === "items") this.itemComposer.open = true;
      if (this.category === "monsters") this.monsterComposer.open = true;
      this.renderList();
      this.updateDisabledState();
      return;
    }
    if (target.closest("[data-cancel-membership-composer]")) {
      this.resetMembershipComposer();
      this.renderList();
      this.updateDisabledState();
      return;
    }
    const restore = target.closest<HTMLButtonElement>(
      "[data-restore-membership]"
    );
    if (
      restore &&
      this.draft &&
      (this.category === "items" || this.category === "monsters")
    ) {
      try {
        const selection = {
          category: this.category,
          id: restore.dataset.restoreMembership!
        } as Extract<
          RegistrySelection,
          { category: "items" | "monsters" }
        >;
        restoreRegistryMembership(this.draft, selection);
        this.selection = selection;
        this.callbacks.onChange();
        this.callbacks.onMessage(
          `${selection.id} was restored to the working registry.`
        );
        this.render();
      } catch (error) {
        this.callbacks.onMessage(errorMessage(error), true);
      }
      return;
    }
    const button = (event.target as Element).closest<HTMLButtonElement>(
      "[data-registry-entry]"
    );
    if (!button || !this.category) return;
    this.selection = {
      category: this.category,
      id: button.dataset.registryEntry!
    } as RegistrySelection;
    this.render();
  };

  private readonly handleListInput = (event: Event) => {
    const element = event.target as HTMLInputElement;
    if (element.matches("[data-item-composer-id]")) {
      this.itemComposer.itemId = element.value;
    } else if (element.matches("[data-monster-composer-id]")) {
      this.monsterComposer.monsterId = element.value;
    }
    const submit = this.listHost.querySelector<HTMLButtonElement>(
      ".registry-membership-composer button[type='submit']"
    );
    if (submit) {
      const unavailable =
        !this.authoring ||
        this.locked ||
        (this.category === "items"
          ? this.itemComposerInput() === undefined
          : this.monsterComposerInput() === undefined);
      submit.disabled = unavailable;
      submit.dataset.structuralDisabled = String(
        this.category === "items"
          ? this.itemComposerInput() === undefined
          : this.monsterComposerInput() === undefined
      );
    }
  };

  private readonly handleListChange = (event: Event) => {
    const element = event.target as HTMLInputElement | HTMLSelectElement;
    if (element.matches("[data-item-composer-id]")) {
      this.itemComposer.itemId = element.value;
    } else if (element.matches("[data-monster-composer-id]")) {
      this.monsterComposer.monsterId = element.value;
    } else if (element.matches("[data-item-composer-kind]")) {
      this.itemComposer.itemKind =
        element.value as ItemComposer["itemKind"];
      this.itemComposer.equipmentType = "";
      this.itemComposer.weaponSkillType = "";
    } else if (element.matches("[data-item-composer-equipment]")) {
      this.itemComposer.equipmentType =
        element.value as ItemComposer["equipmentType"];
      this.itemComposer.weaponSkillType = "";
    } else if (element.matches("[data-item-composer-skill]")) {
      this.itemComposer.weaponSkillType =
        element.value as ItemComposer["weaponSkillType"];
    }
    this.renderList();
    this.updateDisabledState();
  };

  private readonly handleListSubmit = (event: Event) => {
    const form = event.target as HTMLFormElement;
    if (
      !form.matches("[data-item-composer],[data-monster-composer]")
    ) {
      return;
    }
    event.preventDefault();
    if (!this.draft || !this.authoring || this.locked) return;
    try {
      if (form.matches("[data-item-composer]")) {
        const input = this.itemComposerInput();
        if (!input) throw new Error("Complete the item identity first.");
        const item = createRegistryItem(this.draft, input);
        this.selection = { category: "items", id: item.itemId };
        this.itemComposer = emptyItemComposer();
        this.callbacks.onMessage(
          `Created provisional item ${item.itemId}. Complete its required fields before saving.`
        );
      } else {
        const monsterId = this.monsterComposerInput();
        if (!monsterId) {
          throw new Error("Choose a valid unique monster ID first.");
        }
        const monster = createRegistryMonster(this.draft, monsterId);
        this.selection = {
          category: "monsters",
          id: monster.monsterId
        };
        this.monsterComposer = { open: false, monsterId: "" };
        this.callbacks.onMessage(
          `Created provisional monster ${monster.monsterId}.`
        );
      }
      this.callbacks.onChange();
      this.render();
    } catch (error) {
      this.callbacks.onMessage(errorMessage(error), true);
    }
  };

  private readonly handleInput = (event: Event) => {
    const element = event.target as HTMLInputElement | HTMLTextAreaElement;
    if (!element.dataset.valuePath || element instanceof HTMLSelectElement) {
      return;
    }
    this.applyValueInput(element);
  };

  private readonly handleChange = (event: Event) => {
    const element = event.target as HTMLInputElement | HTMLSelectElement;
    if (element.matches("[data-provisional-item-id]")) {
      this.renameProvisionalItem(element.value);
      return;
    }
    if (element.matches("[data-provisional-monster-id]")) {
      this.renameProvisionalMonster(element.value);
      return;
    }
    if (element.matches("[data-item-retype-kind]")) {
      this.updateItemRetype({ itemKind: element.value as ItemKind });
      return;
    }
    if (element.matches("[data-item-retype-equipment]")) {
      this.updateItemRetype({
        equipmentType:
          element.value as ItemRetypeComposer["equipmentType"]
      });
      return;
    }
    if (element.matches("[data-item-retype-skill]")) {
      this.updateItemRetype({
        weaponSkillType:
          element.value as ItemRetypeComposer["weaponSkillType"]
      });
      return;
    }
    if (element.dataset.toggleArrayPath) {
      this.toggleArrayValue(
        element.dataset.toggleArrayPath,
        element.dataset.toggleValue!,
        (element as HTMLInputElement).checked
      );
      return;
    }
    if (element.dataset.optionalObjectPath) {
      this.toggleOptionalObject(
        element.dataset.optionalObjectPath,
        (element as HTMLInputElement).checked,
        element.dataset.optionalTemplate!
      );
      return;
    }
    if (element.dataset.choiceSemantic) {
      this.changeChoiceSemantic(
        element.dataset.choiceSemantic,
        element.value,
        element.dataset.choiceKind!
      );
      return;
    }
    if (element.dataset.valuePath) {
      this.applyValueInput(element);
    }
  };

  private applyValueInput(
    element: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement
  ) {
    if (!this.draft || !this.authoring || this.locked) return;
    const path = element.dataset.valuePath!;
    const kind = element.dataset.valueKind ?? "string";
    let value: unknown = element.value;
    if (kind === "number") {
      value = Number(element.value);
    } else if (kind === "nullable-number") {
      value = element.value === "" ? null : Number(element.value);
    } else if (kind === "boolean") {
      value = (element as HTMLInputElement).checked;
    } else if (kind === "tri-state") {
      value =
        element.value === "" ? null : element.value === "true";
    } else if (kind === "page-index-nullable") {
      value = element.value === "" ? null : Number(element.value);
    } else if (kind === "page-index") {
      value = Number(element.value);
    }
    writePath(this.draft.working, path, value);
    this.afterMutation(element.dataset.rerender === "true");
  }

  private readonly handleInspectorClick = (event: Event) => {
    const button = (event.target as Element).closest<HTMLButtonElement>(
      "button"
    );
    if (!button || this.locked) return;
    if (button.matches("[data-open-item-retype]")) {
      this.openItemRetype();
      return;
    }
    if (button.matches("[data-cancel-item-retype]")) {
      if (this.selection) {
        this.itemRetypeComposers.delete(this.selection.id);
        this.render();
      }
      return;
    }
    if (button.matches("[data-apply-item-retype]")) {
      this.applyItemRetype();
      return;
    }
    if (button.matches("[data-delete-membership]")) {
      this.deleteSelectedMembership();
      return;
    }
    if (button.dataset.openRegistryReference !== undefined) {
      this.openRegistryReference(
        Number(button.dataset.openRegistryReference)
      );
      return;
    }
    if (button.matches("[data-reset-registry-entry]")) {
      this.resetSelected();
      return;
    }
    if (button.dataset.arrayAction) {
      this.applyArrayAction(button);
      return;
    }
    if (button.dataset.pageAction) {
      this.applyPageAction(button);
    }
  };

  private applyArrayAction(button: HTMLButtonElement) {
    if (!this.draft || !this.authoring) return;
    const path = button.dataset.arrayPath!;
    const array = readPath(this.draft.working, path) as unknown[];
    const action = button.dataset.arrayAction;
    const index = Number(button.dataset.index);
    if (action === "add") {
      array.push(
        this.createArrayEntry(
          button.dataset.template!,
          button.dataset.ownerId ?? "",
          array
        )
      );
    } else if (action === "remove") {
      array.splice(index, 1);
    } else if (action === "up" && index > 0) {
      [array[index - 1], array[index]] = [array[index], array[index - 1]];
    } else if (action === "down" && index < array.length - 1) {
      [array[index + 1], array[index]] = [array[index], array[index + 1]];
    }
    this.afterMutation(true);
  }

  private applyPageAction(button: HTMLButtonElement) {
    if (!this.draft || !this.authoring) return;
    const collection =
      button.dataset.dialogueKind === "dialogues"
        ? this.draft.working.dialogues
        : this.draft.working.actionDialogues;
    const dialogue = collection.find(
      (entry) => entry.id === button.dataset.dialogueId
    );
    if (!dialogue) return;
    const index = Number(button.dataset.pageIndex);
    try {
      if (button.dataset.pageAction === "remove") {
        removeDialoguePage(dialogue, index);
      } else {
        moveDialoguePage(
          dialogue,
          index,
          button.dataset.pageAction === "up" ? index - 1 : index + 1
        );
      }
      this.afterMutation(true);
    } catch (error) {
      this.callbacks.onMessage(
        error instanceof Error ? error.message : String(error),
        true
      );
    }
  }

  private createArrayEntry(
    template: string,
    ownerId: string,
    entries: unknown[]
  ): unknown {
    const registry = this.draft!.working;
    if (template === "quest-requirement") {
      return {
        requirementId: suggestNestedId(
          ownerId,
          "requirement",
          entries.map((entry: any) => entry.requirementId)
        ),
        type: "distance_traveled",
        targetId: "",
        requiredSkillId: "",
        requiredCount: 1,
        text: "Describe the objective."
      };
    }
    if (template === "reveal-item") {
      return {
        itemId: firstUnused(
          registry.items.map((entry) => entry.itemId),
          entries.map((entry: any) => entry.itemId)
        ),
        requiredQuantity: 1,
        consumeOnAcceptance: false
      };
    }
    if (template === "acceptance-item") {
      return firstUnused(
        registry.items.map((entry) => entry.itemId),
        entries as string[]
      );
    }
    if (template === "reward-item") {
      return {
        itemId: firstUnused(
          registry.items.map((entry) => entry.itemId),
          entries.map((entry: any) => entry.itemId)
        ),
        quantity: 1
      };
    }
    if (template === "dialogue-page") {
      return {
        text: "New dialogue page.",
        allowBack: null,
        taskStatus: null,
        choices: []
      };
    }
    if (template === "dialogue-choice") {
      const dialogue = registry.dialogues.find((entry) => entry.id === ownerId);
      const ids =
        dialogue?.pages.flatMap((page) =>
          page.choices.map((choice) => choice.choiceId)
        ) ?? [];
      return {
        choiceId: suggestNestedId(ownerId, "choice", ids),
        label: "Continue",
        action: null,
        navigation: {
          questId: registry.quests[0]?.questId ?? "",
          nextPageIndex: 0
        }
      };
    }
    if (template === "information-topic") {
      const dialogue = registry.informationDialogues.find(
        (entry) => entry.id === ownerId
      );
      return {
        topicId: suggestNestedId(
          ownerId,
          "topic",
          dialogue?.topics.map((entry) => entry.topicId) ?? []
        ),
        parentTopicId: "",
        label: "New topic",
        text: "Describe this topic."
      };
    }
    if (template === "action-page") {
      return { text: "New action dialogue page.", allowBack: null, choices: [] };
    }
    if (template === "action-choice") {
      const dialogue = registry.actionDialogues.find(
        (entry) => entry.id === ownerId
      );
      return {
        choiceId: suggestNestedId(
          ownerId,
          "choice",
          dialogue?.pages.flatMap((page) =>
            page.choices.map((choice) => choice.choiceId)
          ) ?? []
        ),
        label: "Close",
        action: null,
        navigation: null,
        closesConversation: true
      };
    }
    if (template === "merchant-item") {
      return {
        itemId: firstUnused(
          registry.items.map((entry) => entry.itemId),
          entries.map((entry: any) => entry.itemId)
        ),
        playerBuyPrice: 1,
        playerSellPrice: null
      };
    }
    if (template === "loot-entry") {
      return {
        itemId: firstUnused(
          registry.items.map((entry) => entry.itemId),
          entries.map((entry: any) => entry.itemId)
        ),
        dropChance: 0.1,
        minQuantity: 1,
        maxQuantity: 1
      };
    }
    throw new Error(`Unknown registry array template "${template}".`);
  }

  private toggleArrayValue(path: string, value: string, checked: boolean) {
    if (!this.draft || !this.authoring || this.locked) return;
    const array = readPath(this.draft.working, path) as string[];
    const index = array.indexOf(value);
    if (checked && index < 0) array.push(value);
    if (!checked && index >= 0) array.splice(index, 1);
    this.afterMutation(false);
  }

  private toggleOptionalObject(
    path: string,
    checked: boolean,
    template: string
  ) {
    if (!this.draft || !this.authoring || this.locked) return;
    writePath(
      this.draft.working,
      path,
      checked
        ? template === "task-status"
          ? { title: "Task", description: "Describe the task." }
          : {}
        : null
    );
    this.afterMutation(true);
  }

  private changeChoiceSemantic(path: string, semantic: string, kind: string) {
    if (!this.draft || !this.authoring || this.locked) return;
    const choice = readPath(this.draft.working, path) as any;
    if (kind === "quest") {
      choice.action =
        semantic === "action"
          ? {
              type: "accept_quest",
              questId: this.draft.working.quests[0]?.questId ?? "",
              successPageIndex: null
            }
          : null;
      choice.navigation =
        semantic === "navigation"
          ? {
              questId: this.draft.working.quests[0]?.questId ?? "",
              nextPageIndex: 0
            }
          : null;
    } else {
      choice.action =
        semantic === "action"
          ? { actionId: "heal", successPageIndex: null }
          : null;
      choice.navigation =
        semantic === "navigation" ? { nextPageIndex: 0 } : null;
      choice.closesConversation = semantic === "close";
    }
    this.afterMutation(true);
  }

  private renameProvisionalItem(nextItemId: string) {
    if (
      !this.draft ||
      this.selection?.category !== "items" ||
      !this.authoring
    ) {
      return;
    }
    const previousId = this.selection.id;
    if (nextItemId === previousId) return;
    const references = registryDeletionReferences(
      this.draft,
      this.selection
    );
    if (
      references.length > 0 &&
      !window.confirm(
        `Rename ${previousId} to ${nextItemId} and rewrite ${references.length} working ${pluralize(references.length, "reference")}?`
      )
    ) {
      this.render();
      return;
    }
    try {
      const rewritten = renameProvisionalRegistryItem(
        this.draft,
        previousId,
        nextItemId
      );
      const retype = this.itemRetypeComposers.get(previousId);
      if (retype) {
        this.itemRetypeComposers.delete(previousId);
        this.itemRetypeComposers.set(nextItemId, retype);
      }
      this.selection = { category: "items", id: nextItemId };
      this.callbacks.onChange();
      this.callbacks.onMessage(
        `Renamed provisional item to ${nextItemId}` +
          (rewritten > 0
            ? ` and rewrote ${rewritten} ${pluralize(rewritten, "reference")}.`
            : ".")
      );
      this.render();
    } catch (error) {
      this.callbacks.onMessage(errorMessage(error), true);
      this.render();
    }
  }

  private renameProvisionalMonster(nextMonsterId: string) {
    if (
      !this.draft ||
      this.selection?.category !== "monsters" ||
      !this.authoring
    ) {
      return;
    }
    const previousId = this.selection.id;
    if (nextMonsterId === previousId) return;
    const references = registryDeletionReferences(
      this.draft,
      this.selection,
      this.monsterLairs
    );
    if (
      references.length > 0 &&
      !window.confirm(
        `Rename ${previousId} to ${nextMonsterId} and rewrite ${references.length} monster-lair ${pluralize(references.length, "reference")}?`
      )
    ) {
      this.render();
      return;
    }
    try {
      const rewritten = renameProvisionalRegistryMonster(
        this.draft,
        this.monsterLairs,
        previousId,
        nextMonsterId
      );
      this.selection = {
        category: "monsters",
        id: nextMonsterId
      };
      this.callbacks.onChange();
      this.callbacks.onMessage(
        `Renamed provisional monster to ${nextMonsterId}` +
          (rewritten > 0
            ? ` and rewrote ${rewritten} lair ${pluralize(rewritten, "reference")}.`
            : ".")
      );
      this.render();
    } catch (error) {
      this.callbacks.onMessage(errorMessage(error), true);
      this.render();
    }
  }

  private openItemRetype() {
    if (
      this.selection?.category !== "items" ||
      !this.draft ||
      !this.authoring
    ) {
      return;
    }
    this.itemRetypeComposers.set(this.selection.id, {
      itemKind: "",
      equipmentType: "",
      weaponSkillType: ""
    });
    this.render();
  }

  private updateItemRetype(change: Partial<ItemRetypeComposer>) {
    if (this.selection?.category !== "items") return;
    const composer = this.itemRetypeComposers.get(this.selection.id);
    if (!composer) return;
    Object.assign(composer, change);
    if (change.itemKind !== undefined) {
      composer.equipmentType = "";
      composer.weaponSkillType = "";
    } else if (change.equipmentType !== undefined) {
      composer.weaponSkillType = "";
    }
    this.render();
  }

  private applyItemRetype() {
    if (
      !this.draft ||
      this.selection?.category !== "items" ||
      !this.authoring
    ) {
      return;
    }
    const composer = this.itemRetypeComposers.get(this.selection.id);
    const input = composer ? itemRetypeInput(composer) : undefined;
    if (!input) return;
    if (
      !window.confirm(
        `Change ${this.selection.id} to ${displayEnum(input.itemKind)} and replace its current kind-specific fields with defaults?`
      )
    ) {
      return;
    }
    try {
      changeProvisionalRegistryItemKind(
        this.draft,
        this.selection.id,
        input
      );
      this.itemRetypeComposers.delete(this.selection.id);
      this.callbacks.onChange();
      this.callbacks.onMessage(
        `${this.selection.id} now uses the ${displayEnum(input.itemKind)} structure.`
      );
      this.render();
    } catch (error) {
      this.callbacks.onMessage(errorMessage(error), true);
    }
  }

  private deleteSelectedMembership() {
    if (
      !this.draft ||
      !this.selection ||
      (this.selection.category !== "items" &&
        this.selection.category !== "monsters") ||
      !this.authoring
    ) {
      return;
    }
    const selection = this.selection;
    const references = registryDeletionReferences(
      this.draft,
      selection,
      this.monsterLairs
    );
    if (references.length > 0) {
      this.callbacks.onMessage(
        `${selection.id} still has ${references.length} blocking ${pluralize(references.length, "reference")}.`,
        true
      );
      return;
    }
    if (
      isPersistedRegistrySelection(this.draft, selection) &&
      !window.confirm(
        `Delete saved ${selection.category === "items" ? "item" : "monster"} ${selection.id}? You can restore it until Save all changes succeeds.`
      )
    ) {
      return;
    }
    try {
      deleteRegistryMembership(
        this.draft,
        selection,
        this.monsterLairs
      );
      this.itemRetypeComposers.delete(selection.id);
      this.selection = undefined;
      this.callbacks.onChange();
      this.callbacks.onMessage(
        `${selection.id} is pending deletion.`
      );
      this.render();
    } catch (error) {
      this.callbacks.onMessage(errorMessage(error), true);
    }
  }

  private openRegistryReference(index: number) {
    if (
      !this.draft ||
      !this.selection ||
      (this.selection.category !== "items" &&
        this.selection.category !== "monsters")
    ) {
      return;
    }
    const reference = registryDeletionReferences(
      this.draft,
      this.selection,
      this.monsterLairs
    )[index];
    if (reference?.navigation) {
      this.callbacks.onNavigateReference(reference);
    }
  }

  private itemComposerInput(): ItemCreationInput | undefined {
    if (!this.draft || !this.itemComposer.itemId) return undefined;
    const composer = this.itemComposer;
    let input: ItemCreationInput | undefined;
    if (composer.itemKind === "ingredient") {
      input = { itemId: composer.itemId, itemKind: "ingredient" };
    } else if (composer.itemKind === "consumable") {
      input = { itemId: composer.itemId, itemKind: "consumable" };
    } else if (
      composer.itemKind === "equipment" &&
      composer.equipmentType
    ) {
      if (composer.equipmentType === "weapon") {
        if (!composer.weaponSkillType) return undefined;
        input = {
          itemId: composer.itemId,
          itemKind: "equipment",
          equipmentType: "weapon",
          weaponSkillType: composer.weaponSkillType
        };
      } else {
        input = {
          itemId: composer.itemId,
          itemKind: "equipment",
          equipmentType: composer.equipmentType
        };
      }
    }
    if (!input || !this.membershipIdAvailable("items", input.itemId)) {
      return undefined;
    }
    try {
      createDefaultItem(input);
      return input;
    } catch {
      return undefined;
    }
  }

  private monsterComposerInput() {
    if (
      !this.draft ||
      !this.monsterComposer.monsterId ||
      !this.membershipIdAvailable(
        "monsters",
        this.monsterComposer.monsterId
      )
    ) {
      return undefined;
    }
    try {
      createDefaultMonster(this.monsterComposer.monsterId);
      return this.monsterComposer.monsterId;
    } catch {
      return undefined;
    }
  }

  private membershipIdAvailable(
    category: "items" | "monsters",
    id: string
  ) {
    if (!this.draft) return false;
    const ids =
      category === "items"
        ? [
            ...this.draft.baseline.items.map(({ itemId }) => itemId),
            ...this.draft.working.items.map(({ itemId }) => itemId)
          ]
        : [
            ...this.draft.baseline.monsters.map(
              ({ monsterId }) => monsterId
            ),
            ...this.draft.working.monsters.map(
              ({ monsterId }) => monsterId
            )
          ];
    return !ids.includes(id);
  }

  private resetMembershipComposer() {
    if (this.category === "items") {
      this.itemComposer = emptyItemComposer();
    } else if (this.category === "monsters") {
      this.monsterComposer = { open: false, monsterId: "" };
    }
  }

  private resetSelected() {
    if (
      !this.draft ||
      !this.selection ||
      !this.authoring ||
      !isRegistrySelectionDirty(this.draft, this.selection)
    ) {
      return;
    }
    const selection = this.selection;
    const name = selectedDisplayName(this.draft.working, selection);
    const persisted = isPersistedRegistrySelection(this.draft, selection);
    if (
      persisted &&
      !window.confirm(
        `Reset ${name} and all content it owns to the last saved repository version?`
      )
    ) {
      return;
    }
    resetRegistrySelection(this.draft, selection);
    if (!persisted) {
      this.selection = undefined;
      this.itemRetypeComposers.delete(selection.id);
    }
    this.callbacks.onMessage(
      persisted
        ? `${name} was reset to its saved repository version.`
        : `${name} was discarded.`
    );
    this.callbacks.onChange();
    this.render();
  }

  private afterMutation(rerender: boolean) {
    touchRegistryDraft(this.draft!);
    this.callbacks.onChange();
    if (rerender) {
      this.render();
    } else {
      this.renderList();
      this.updateIssueSummary();
      this.updateDisabledState();
    }
  }

  private updateIssueSummary() {
    if (!this.draft || !this.selection) return;
    const issues = selectionValidationIssues(this.draft, this.selection);
    const summary = this.inspectorHost.querySelector<HTMLElement>(
      "[data-registry-issues]"
    );
    if (!summary) return;
    summary.hidden = issues.length === 0;
    summary.innerHTML =
      issues.length === 0
        ? ""
        : `
          <strong>${issues.length} validation ${pluralize(issues.length, "issue")}</strong>
          <ul>${issues
            .slice(0, 8)
            .map(
              (entry) =>
                `<li><code>${escapeHtml(entry.path)}</code> ${escapeHtml(entry.message)}</li>`
            )
            .join("")}</ul>
        `;
    const status = this.inspectorHost.querySelector<HTMLElement>(
      ".registry-record-status"
    );
    if (status) {
      const dirty = isRegistrySelectionDirty(this.draft, this.selection);
      status.textContent = dirty
        ? "Unsaved repository changes"
        : "Matches saved repository";
      status.classList.toggle("is-dirty", dirty);
    }
  }

  private updateDisabledState() {
    for (const host of [this.listHost, this.inspectorHost]) {
      for (const control of host.querySelectorAll<
        HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement | HTMLButtonElement
      >("input, textarea, select, button")) {
        if (
          control.matches(
            "[data-registry-entry], [data-open-registry-reference]"
          )
        ) {
          control.disabled = this.locked;
        } else if (
          control.matches("[data-reset-registry-entry]") &&
          this.draft &&
          this.selection
        ) {
          control.disabled =
            !this.authoring ||
            this.locked ||
            !isRegistrySelectionDirty(this.draft, this.selection);
        } else {
          control.disabled =
            !this.authoring ||
            this.locked ||
            control.dataset.structuralDisabled === "true";
        }
      }
    }
  }
}

function emptyItemComposer(): ItemComposer {
  return {
    open: false,
    itemId: "",
    itemKind: "",
    equipmentType: "",
    weaponSkillType: ""
  };
}

function itemRetypeInput(
  composer: ItemRetypeComposer
): ItemKindChangeInput | undefined {
  if (composer.itemKind === "ingredient") {
    return { itemKind: "ingredient" };
  }
  if (composer.itemKind === "consumable") {
    return { itemKind: "consumable" };
  }
  if (
    composer.itemKind !== "equipment" ||
    !composer.equipmentType
  ) {
    return undefined;
  }
  if (composer.equipmentType === "weapon") {
    return composer.weaponSkillType
      ? {
          itemKind: "equipment",
          equipmentType: "weapon",
          weaponSkillType: composer.weaponSkillType
        }
      : undefined;
  }
  return {
    itemKind: "equipment",
    equipmentType: composer.equipmentType
  };
}

function groupNpcs(npcs: readonly NPCDefinition[]) {
  const definitions: Array<{
    label: string;
    type: NPCDefinition["interactionType"];
  }> = [
    { label: "Quest Givers", type: "quest_dialogue" },
    { label: "Information", type: "information_dialogue" },
    { label: "Actions", type: "action_dialogue" },
    { label: "Merchants", type: "merchant" }
  ];
  return definitions.map(({ label, type }) => ({
    label,
    entries: npcs
      .filter((entry) => entry.interactionType === type)
      .sort((left, right) => left.name.localeCompare(right.name))
  }));
}

function groupItems(items: readonly ItemDefinition[]) {
  const definitions: Array<{ label: string; kind: ItemDefinition["itemKind"] }> =
    [
      { label: "Equipment", kind: "equipment" },
      { label: "Consumables", kind: "consumable" },
      { label: "Ingredients", kind: "ingredient" }
    ];
  return definitions.map(({ label, kind }) => ({
    label,
    entries: items
      .filter((entry) => entry.itemKind === kind)
      .sort((left, right) => left.name.localeCompare(right.name))
  }));
}

function categoryTitle(category: RegistryCategory) {
  return category === "npcs"
    ? "NPCs"
    : category === "items"
      ? "Items"
      : "Monsters";
}

function categoryEntryPrompt(category: RegistryCategory) {
  switch (category) {
    case "npcs":
      return "an NPC entry";
    case "items":
      return "an item entry";
    case "monsters":
      return "a monster entry";
  }
}

function entryId(
  category: RegistryCategory,
  entry: NPCDefinition | ItemDefinition | MonsterDefinition
) {
  return category === "npcs"
    ? (entry as NPCDefinition).npcId
    : category === "items"
      ? (entry as ItemDefinition).itemId
      : (entry as MonsterDefinition).monsterId;
}

function entryName(
  category: RegistryCategory,
  entry: NPCDefinition | ItemDefinition | MonsterDefinition
) {
  return category === "npcs"
    ? (entry as NPCDefinition).name
    : category === "items"
      ? (entry as ItemDefinition).name
      : displayEnum((entry as MonsterDefinition).monsterId);
}

function selectedDisplayName(
  registry: ContentRegistryV1,
  selection: RegistrySelection
) {
  if (selection.category === "npcs") {
    return (
      registry.npcs.find((entry) => entry.npcId === selection.id)?.name ??
      selection.id
    );
  }
  if (selection.category === "items") {
    return (
      registry.items.find((entry) => entry.itemId === selection.id)?.name ??
      selection.id
    );
  }
  return displayEnum(selection.id);
}

function section(title: string, content: string, className = "") {
  return `
    <section class="registry-form-section ${className}">
      <h3>${escapeHtml(title)}</h3>
      ${content}
    </section>
  `;
}

function arraySection(
  title: string,
  path: string,
  template: string,
  ownerId: string,
  content: string
) {
  return section(
    title,
    `
      <div class="nested-array-heading">
        <span>Ordered content</span>
        ${addButton(path, template, ownerId, `Add ${title.toLowerCase().replace(/s$/, "")}`)}
      </div>
      ${content || '<p class="registry-help">No entries.</p>'}
    `,
    "subsection"
  );
}

function stringReferenceArray(
  title: string,
  path: string,
  values: readonly string[],
  options: readonly string[],
  template: string,
  ownerId: string
) {
  return arraySection(
    title,
    path,
    template,
    ownerId,
    values
      .map(
        (value, index) => `
          <div class="array-card compact">
            ${moveButtons(path, index, values.length)}
            ${selectField(title.replace(/s$/, ""), `${path}.${index}`, value, options)}
          </div>
        `
      )
      .join("")
  );
}

function textField(label: string, path: string, value: string) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <input type="text" data-value-path="${escapeAttribute(path)}" value="${escapeAttribute(value)}">
    </label>
  `;
}

function textareaField(label: string, path: string, value: string) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <textarea rows="3" data-value-path="${escapeAttribute(path)}">${escapeHtml(value)}</textarea>
    </label>
  `;
}

function numberField(
  label: string,
  path: string,
  value: number,
  step: number
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <input type="number" step="${step}" data-value-kind="number" data-value-path="${escapeAttribute(path)}" value="${escapeAttribute(String(value))}">
    </label>
  `;
}

function nullableNumberField(
  label: string,
  path: string,
  value: number | null
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <input type="number" step="1" data-value-kind="nullable-number" data-value-path="${escapeAttribute(path)}" value="${value === null ? "" : escapeAttribute(String(value))}" placeholder="Not offered">
    </label>
  `;
}

function checkboxField(label: string, path: string, checked: boolean) {
  return `
    <label class="registry-check">
      <input type="checkbox" data-value-kind="boolean" data-value-path="${escapeAttribute(path)}" ${checked ? "checked" : ""}>
      <span>${escapeHtml(label)}</span>
    </label>
  `;
}

function checkboxArray(
  label: string,
  path: string,
  selected: readonly string[],
  options: readonly string[]
) {
  return `
    <fieldset class="registry-checkbox-group">
      <legend>${escapeHtml(label)}</legend>
      ${options
        .map(
          (option) => `
            <label class="registry-check">
              <input
                type="checkbox"
                data-toggle-array-path="${escapeAttribute(path)}"
                data-toggle-value="${escapeAttribute(option)}"
                ${selected.includes(option) ? "checked" : ""}
              >
              <span>${escapeHtml(displayEnum(option))}</span>
            </label>
          `
        )
        .join("")}
    </fieldset>
  `;
}

function selectField(
  label: string,
  path: string,
  value: string,
  options: readonly string[],
  emptyLabel?: string,
  rerender = false,
  extraAttributes = ""
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <select
        data-value-path="${escapeAttribute(path)}"
        ${rerender ? 'data-rerender="true"' : ""}
        ${extraAttributes}
      >
        ${options
          .map(
            (option) => `
              <option value="${escapeAttribute(option)}" ${option === value ? "selected" : ""}>
                ${escapeHtml(option === "" && emptyLabel ? emptyLabel : displayEnum(option))}
              </option>
            `
          )
          .join("")}
      </select>
    </label>
  `;
}

function selectMarkup(
  label: string,
  value: string,
  options: readonly string[],
  attribute: string,
  emptyLabel?: string
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <select ${attribute}>
        ${options
          .map(
            (option) => `
              <option value="${escapeAttribute(option)}" ${option === value ? "selected" : ""}>
                ${escapeHtml(option === "" && emptyLabel ? emptyLabel : displayEnum(option))}
              </option>
            `
          )
          .join("")}
      </select>
    </label>
  `;
}

function membershipIdField(
  label: string,
  value: string,
  attribute: string
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <input type="text" value="${escapeAttribute(value)}" ${attribute}>
      <small class="registry-help">Editable until the first successful save.</small>
    </label>
  `;
}

function triStateField(
  label: string,
  path: string,
  value: boolean | null
) {
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <select data-value-path="${escapeAttribute(path)}" data-value-kind="tri-state">
        <option value="" ${value === null ? "selected" : ""}>Default</option>
        <option value="true" ${value === true ? "selected" : ""}>Yes</option>
        <option value="false" ${value === false ? "selected" : ""}>No</option>
      </select>
    </label>
  `;
}

function pageIndexField(
  label: string,
  path: string,
  value: number | null,
  pageCount: number,
  nullable = false
) {
  const options = Array.from({ length: pageCount }, (_, index) => index);
  return `
    <label class="registry-field">
      <span>${escapeHtml(label)}</span>
      <select
        data-value-path="${escapeAttribute(path)}"
        data-value-kind="${nullable ? "page-index-nullable" : "page-index"}"
      >
        ${nullable ? `<option value="" ${value === null ? "selected" : ""}>None</option>` : ""}
        ${options
          .map(
            (index) =>
              `<option value="${index}" ${value === index ? "selected" : ""}>Page ${index + 1}</option>`
          )
          .join("")}
      </select>
    </label>
  `;
}

function optionalTaskStatus(
  pageBase: string,
  taskStatus: DialogueDefinition["pages"][number]["taskStatus"]
) {
  return `
    <label class="registry-check">
      <input
        type="checkbox"
        data-optional-object-path="${escapeAttribute(`${pageBase}.taskStatus`)}"
        data-optional-template="task-status"
        ${taskStatus ? "checked" : ""}
      >
      <span>Show task status</span>
    </label>
    ${
      taskStatus
        ? `
            ${textField(
              "Task title",
              `${pageBase}.taskStatus.title`,
              taskStatus.title
            )}
            ${textareaField(
              "Task description",
              `${pageBase}.taskStatus.description`,
              taskStatus.description
            )}
          `
        : ""
    }
  `;
}

function readonlyField(label: string, value: string) {
  return `
    <div class="registry-readonly-field">
      <span>${escapeHtml(label)}</span>
      <code>${escapeHtml(value)}</code>
    </div>
  `;
}

function addButton(
  path: string,
  template: string,
  ownerId: string,
  label: string
) {
  return `
    <button
      type="button"
      class="small-action"
      data-array-action="add"
      data-array-path="${escapeAttribute(path)}"
      data-template="${escapeAttribute(template)}"
      data-owner-id="${escapeAttribute(ownerId)}"
    >+ ${escapeHtml(label)}</button>
  `;
}

function moveButtons(
  path: string,
  index: number,
  length: number,
  removable = true
) {
  return `
    <div class="array-actions">
      <button type="button" data-array-action="up" data-array-path="${escapeAttribute(path)}" data-index="${index}" ${index === 0 ? 'disabled data-structural-disabled="true"' : ""} aria-label="Move up">↑</button>
      <button type="button" data-array-action="down" data-array-path="${escapeAttribute(path)}" data-index="${index}" ${index === length - 1 ? 'disabled data-structural-disabled="true"' : ""} aria-label="Move down">↓</button>
      ${
        removable
          ? `<button type="button" class="danger" data-array-action="remove" data-array-path="${escapeAttribute(path)}" data-index="${index}" aria-label="Remove">×</button>`
          : ""
      }
    </div>
  `;
}

function pageButtons(
  kind: "dialogues" | "actionDialogues",
  dialogueId: string,
  index: number,
  length: number
) {
  const attributes = `data-dialogue-kind="${kind}" data-dialogue-id="${escapeAttribute(dialogueId)}" data-page-index="${index}"`;
  return `
    <div class="array-actions">
      <button type="button" data-page-action="up" ${attributes} ${index === 0 ? 'disabled data-structural-disabled="true"' : ""} aria-label="Move page up">↑</button>
      <button type="button" data-page-action="down" ${attributes} ${index === length - 1 ? 'disabled data-structural-disabled="true"' : ""} aria-label="Move page down">↓</button>
      <button type="button" class="danger" data-page-action="remove" ${attributes} aria-label="Remove page">×</button>
    </div>
  `;
}

function registryEmptyMarkup(message: string) {
  return `
    <div class="registry-empty">
      <div class="empty-glyph" aria-hidden="true"><span></span><span></span><span></span><span></span></div>
      <p class="eyebrow">Registry workspace</p>
      <h2>No category selected</h2>
      <p>${escapeHtml(message)}</p>
    </div>
  `;
}

function inspectorEmptyMarkup(message: string) {
  return `
    <div class="panel-heading">
      <p class="eyebrow">Content inspector</p>
      <h2>Registry details</h2>
    </div>
    <div class="inspector-empty">
      <div class="inspector-line"></div>
      <div class="inspector-line short"></div>
      <p>${escapeHtml(message)}</p>
    </div>
  `;
}

function missingMarkup(label: string) {
  return `<p class="form-error">${escapeHtml(label)} is missing from the registry draft.</p>`;
}

function displayEnum(value: string) {
  return value
    .replace(/([a-z])([A-Z])/g, "$1 $2")
    .replaceAll("_", " ")
    .replace(/\b\w/g, (character) => character.toUpperCase());
}

function byMonster(left: MonsterDefinition, right: MonsterDefinition) {
  return left.monsterId.localeCompare(right.monsterId);
}

function firstUnused(candidates: readonly string[], used: readonly string[]) {
  return candidates.find((candidate) => !used.includes(candidate)) ?? "";
}

function readPath(root: unknown, path: string): any {
  return path
    .split(".")
    .reduce((value, segment) => value[Number.isInteger(Number(segment)) ? Number(segment) : segment], root as any);
}

function writePath(root: unknown, path: string, value: unknown) {
  const segments = path.split(".");
  const last = segments.pop()!;
  const parent = segments.reduce(
    (current, segment) =>
      current[Number.isInteger(Number(segment)) ? Number(segment) : segment],
    root as any
  );
  parent[Number.isInteger(Number(last)) ? Number(last) : last] = value;
}

function pluralize(count: number, singular: string) {
  return count === 1 ? singular : `${singular}s`;
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : String(error);
}

function escapeHtml(value: string) {
  return value.replace(
    /[&<>"']/g,
    (character) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#039;"
      })[character] ?? character
  );
}

function escapeAttribute(value: string) {
  return escapeHtml(value);
}
