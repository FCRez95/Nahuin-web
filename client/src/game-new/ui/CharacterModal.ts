import type {
  CharacterMagicSummary,
  CharacterSummaryResponse,
  EquipmentSlot,
  FinalBattleStats,
  InventoryItemSummary,
  ItemDefinition,
  MagicLearnedMarkSummary,
  MagicMarkSummary,
  MagicPathSummary,
  Progress,
  QuestRewardSummary,
  Skills
} from "../../shared/types";
import {
  aimsForPath,
  extraEffectsForPath,
  MAGIC_TIER_AIM,
  MAGIC_TIER_EXTRA_EFFECT,
  specializationsForElement
} from "../magic/magicCatalog";
import { formatCoinAmount } from "./coinFormatting";
import {
  appendMetadata,
  formatItemType,
  formatNumber,
  formatPercent,
  itemDetailRows,
  itemImageUrl
} from "./itemDetails";

export type CharacterModalTab = "overview" | "items" | "magic-marks" | "quests";

export type CharacterModalState = {
  open: boolean;
  activeTab: CharacterModalTab;
  loading?: boolean;
  error?: string;
  pendingMagicAction?: boolean;
  itemActionPending?: boolean;
  itemActionStatus?: string;
  itemActionStatusTone?: "default" | "error";
  summary?: CharacterSummaryResponse;
  selectedEquipmentSlot?: EquipmentSlot;
  selectedInventoryItemId?: string;
  selectedMagicCrystalMarkId?: string;
  selectedMagicSpecializationMarkId?: string;
  selectedMagicAimMarkId?: string;
  selectedMagicExtraEffectMarkId?: string;
  magicActionError?: string;
};

export type CharacterModalActions = {
  onOpen: () => void;
  onClose: () => void;
  onExit: () => void | Promise<void>;
  onSelectTab: (tab: CharacterModalTab) => void;
  onSelectEquipmentSlot: (slot: EquipmentSlot) => void;
  onSelectInventoryItem: (instanceId: string) => void;
  onSelectMagicCrystalMark: (markId: string) => void;
  onSelectMagicSpecializationMark: (markId: string) => void;
  onSelectMagicAimMark: (markId: string) => void;
  onSelectMagicExtraEffectMark: (markId: string) => void;
  onSpendMagicSpecializationPoint: () => void;
  onEquipSelected: (slot: EquipmentSlot) => void;
  onUnequipSelected: () => void;
  onUseSelected: () => void;
};

const equipmentSlots: Array<{
  slot: EquipmentSlot;
  label: string;
  area: string;
}> = [
  { slot: "head", label: "Head", area: "head" },
  { slot: "chest", label: "Chest", area: "chest" },
  { slot: "legs", label: "Legs", area: "legs" },
  { slot: "feet", label: "Feet", area: "feet" },
  { slot: "main_hand", label: "Main Hand", area: "main" },
  { slot: "off_hand", label: "Off Hand", area: "off" }
];

const skillRows: Array<{ key: keyof Skills; label: string }> = [
  { key: "running", label: "Running" },
  { key: "dodging", label: "Dodging" },
  { key: "blocking", label: "Blocking" },
  { key: "unarmedCombat", label: "Unarmed" },
  { key: "axeFighting", label: "Axe" },
  { key: "swordFighting", label: "Sword" },
  { key: "clubFighting", label: "Club" },
  { key: "distanceFighting", label: "Distance" },
  { key: "shield", label: "Shield" },
  { key: "magic", label: "Magic" },
  { key: "dualWielding", label: "Dual Wielding" }
];

export class CharacterModal {
  private openButton?: HTMLButtonElement;
  private backdropEl?: HTMLElement;
  private titleEl?: HTMLElement;
  private contentEl?: HTMLElement;
  private tabButtons: HTMLButtonElement[] = [];
  private exitButton?: HTMLButtonElement;
  private closeButton?: HTMLButtonElement;
  private removeActionHandlers?: () => void;
  private state: CharacterModalState = {
    open: false,
    activeTab: "overview"
  };

  constructor(private readonly root: HTMLElement) {}

  mount() {
    this.root.insertAdjacentHTML("beforeend", `
      <div class="game-client-character-backdrop" data-game-ui data-character-panel hidden>
        <section class="game-client-character-modal" data-game-ui role="dialog" aria-modal="true" aria-label="Menu">
          <header class="game-client-character-header">
            <div class="game-client-character-topbar">
              <h2 data-character-title>Menu</h2>
              <nav class="game-client-character-tabs" aria-label="Menu sections">
                <button type="button" data-character-tab="overview">Overview</button>
                <button type="button" data-character-tab="items">Items</button>
                <button type="button" data-character-tab="magic-marks">Magic Marks</button>
				<button type="button" data-character-tab="quests">Quests</button>
              </nav>
              <button type="button" class="game-client-character-exit" data-exit-character>Exit</button>
              <button type="button" class="game-client-character-close" data-close-character aria-label="Close">X</button>
            </div>
            <div class="game-client-character-rule" aria-hidden="true">
              <span class="game-client-character-rule-mark"></span>
            </div>
          </header>
          <div class="game-client-character-content" data-character-content></div>
        </section>
      </div>
    `);

    this.openButton = this.root.querySelector<HTMLButtonElement>("[data-open-character]") ?? undefined;
    this.backdropEl = this.root.querySelector<HTMLElement>("[data-character-panel]") ?? undefined;
    this.titleEl = this.root.querySelector<HTMLElement>("[data-character-title]") ?? undefined;
    this.contentEl = this.root.querySelector<HTMLElement>("[data-character-content]") ?? undefined;
    this.tabButtons = Array.from(
      this.root.querySelectorAll<HTMLButtonElement>("[data-character-tab]")
    );
    this.exitButton = this.root.querySelector<HTMLButtonElement>("[data-exit-character]") ?? undefined;
    this.closeButton = this.root.querySelector<HTMLButtonElement>("[data-close-character]") ?? undefined;
    this.render();
  }

  setState(state: CharacterModalState) {
    this.state = state;
    this.render();
  }

  bindActions(actions: CharacterModalActions) {
    this.removeActionHandlers?.();

    const onOpen = () => {
      actions.onOpen();
    };
    const onClose = () => {
      actions.onClose();
    };
    const onExit = () => {
      void actions.onExit();
    };
    const onTabClick = (event: Event) => {
      const target = event.currentTarget as HTMLButtonElement;
      const tab = target.dataset.characterTab;
      if (isCharacterModalTab(tab)) {
        actions.onSelectTab(tab);
      }
    };
    const onContentClick = (event: Event) => {
      const target = event.target instanceof Element ? event.target : undefined;
      const equipmentSlot = target?.closest<HTMLElement>("[data-equipment-slot]")?.dataset
        .equipmentSlot;
      const inventoryItemId = target?.closest<HTMLElement>("[data-inventory-item-id]")?.dataset
        .inventoryItemId;
      const equipSlot = target?.closest<HTMLButtonElement>("[data-equip-slot]")?.dataset
        .equipSlot;
      const crystalMarkId = target?.closest<HTMLButtonElement>("[data-magic-crystal-mark-id]")
        ?.dataset.magicCrystalMarkId;
      const specializationMarkId = target
        ?.closest<HTMLButtonElement>("[data-magic-specialization-mark-id]")
        ?.dataset.magicSpecializationMarkId;
      const aimMarkId = target?.closest<HTMLButtonElement>("[data-magic-aim-mark-id]")?.dataset
        .magicAimMarkId;
      const extraEffectMarkId = target
        ?.closest<HTMLButtonElement>("[data-magic-extra-effect-mark-id]")
        ?.dataset.magicExtraEffectMarkId;

      if (equipmentSlot) {
        actions.onSelectEquipmentSlot(equipmentSlot as EquipmentSlot);
        return;
      }

      if (inventoryItemId) {
        actions.onSelectInventoryItem(inventoryItemId);
        return;
      }

      if (crystalMarkId) {
        actions.onSelectMagicCrystalMark(crystalMarkId);
        return;
      }

      if (specializationMarkId) {
        actions.onSelectMagicSpecializationMark(specializationMarkId);
        return;
      }

      if (aimMarkId) {
        actions.onSelectMagicAimMark(aimMarkId);
        return;
      }

      if (extraEffectMarkId) {
        actions.onSelectMagicExtraEffectMark(extraEffectMarkId);
        return;
      }

      if (target?.closest("[data-spend-magic-specialization-point]")) {
        actions.onSpendMagicSpecializationPoint();
        return;
      }

      if (equipSlot) {
        actions.onEquipSelected(equipSlot as EquipmentSlot);
        return;
      }

      if (target?.closest("[data-unequip-selected]")) {
        actions.onUnequipSelected();
        return;
      }

      if (target?.closest("[data-use-selected]")) {
        actions.onUseSelected();
      }
    };

    this.openButton?.addEventListener("click", onOpen);
    this.closeButton?.addEventListener("click", onClose);
    this.exitButton?.addEventListener("click", onExit);
    for (const tabButton of this.tabButtons) {
      tabButton.addEventListener("click", onTabClick);
    }
    this.contentEl?.addEventListener("click", onContentClick);

    this.removeActionHandlers = () => {
      this.openButton?.removeEventListener("click", onOpen);
      this.closeButton?.removeEventListener("click", onClose);
      this.exitButton?.removeEventListener("click", onExit);
      for (const tabButton of this.tabButtons) {
        tabButton.removeEventListener("click", onTabClick);
      }
      this.contentEl?.removeEventListener("click", onContentClick);
    };
  }

  destroy() {
    this.removeActionHandlers?.();
    this.removeActionHandlers = undefined;
    this.backdropEl?.remove();
    this.openButton = undefined;
    this.backdropEl = undefined;
    this.titleEl = undefined;
    this.contentEl = undefined;
    this.tabButtons = [];
    this.exitButton = undefined;
    this.closeButton = undefined;
  }

  private render() {
    if (!this.backdropEl || !this.contentEl) {
      return;
    }

    this.backdropEl.hidden = !this.state.open;
    for (const tabButton of this.tabButtons) {
      tabButton.classList.toggle(
        "is-active",
        tabButton.dataset.characterTab === this.state.activeTab
      );
    }

    this.renderHeader();
    this.contentEl.replaceChildren();

    if (!this.state.open) {
      return;
    }

    if (this.state.loading && !this.state.summary) {
      this.contentEl.append(this.renderMessage("Loading character..."));
      return;
    }

    if (this.state.error && !this.state.summary) {
      this.contentEl.append(this.renderMessage(this.state.error, "error"));
      return;
    }

    if (!this.state.summary) {
      this.contentEl.append(this.renderMessage("Character data is not available yet."));
      return;
    }

    if (this.state.activeTab === "overview") {
      this.contentEl.append(this.renderOverview(this.state.summary));
      return;
    }

    if (this.state.activeTab === "magic-marks") {
      this.contentEl.append(this.renderMagicMarks(this.state.summary));
      return;
    }
		if (this.state.activeTab === "quests") { this.contentEl.append(this.renderQuests(this.state.summary)); return; }

    this.contentEl.append(this.renderItems(this.state.summary));
  }

  private renderHeader() {
    const summary = this.state.summary;
    if (this.titleEl) {
      this.titleEl.textContent = summary
        ? `${summary.name} - Level ${summary.characterLevel.level}`
		: "Menu";
    }
  }

  private renderOverview(summary: CharacterSummaryResponse) {
    const view = document.createElement("div");
    view.className = "game-client-character-overview";

    const bars = document.createElement("section");
    bars.className = "game-client-character-bars";
    bars.append(
      createResourceBar("Life", summary.currentHp, summary.maxHp, "hp"),
      createResourceBar("Mana", summary.currentMana, summary.maxMana, "mana"),
      createResourceBar(
        "Experience",
        summary.characterLevel.currentExperience,
        summary.characterLevel.experienceToNext,
        "xp"
      )
    );

    const columns = document.createElement("div");
    columns.className = "game-client-character-overview-columns";

    const stats = document.createElement("section");
    stats.className = "game-client-character-card";
    stats.append(sectionTitle("Battle Stats"), this.renderBattleStats(summary));

    const skills = document.createElement("section");
    skills.className = "game-client-character-card";
    skills.append(sectionTitle("Skills"), this.renderSkills(summary.skills));

    columns.append(stats, skills);
    view.append(bars, columns);
    return view;
  }

	private renderQuests(summary: CharacterSummaryResponse) {
		const view=document.createElement("div"); view.className="game-client-quests-view";
		for (const [title, quests, empty] of [["Active Quests",summary.quests.activeQuests,"No active quests."],["Quest History",summary.quests.questHistory,"No completed quests yet."]] as const) {
			const section=document.createElement("section"); section.className="game-client-quest-section"; const heading=document.createElement("h3"); heading.textContent=title; section.append(heading);
			if (!quests.length) { const message=document.createElement("p"); message.className="game-client-quest-empty"; message.textContent=empty; section.append(message); }
			for (const quest of quests) { const card=document.createElement("article"); card.className="game-client-quest-card"; const h=document.createElement("h4"); h.textContent=quest.title; const description=document.createElement("p"); description.textContent=quest.description; const status=document.createElement("small"); status.textContent=quest.status.replaceAll("_"," "); const list=document.createElement("ul"); for(const objective of quest.requirements){const item=document.createElement("li");item.textContent=`${objective.currentCount}/${objective.requiredCount} ${objective.text}`;list.append(item)} const reward=document.createElement("strong"); reward.textContent=formatQuestReward(quest.rewards); card.append(h,status,description,list,reward); section.append(card); }
			view.append(section);
		}
		return view;
	}

  private renderBattleStats(summary: CharacterSummaryResponse) {
    const list = document.createElement("dl");
    list.className = "game-client-character-stat-list";

    for (const [label, value] of battleStatRows(summary.finalBattleStats)) {
      appendMetadata(list, label, value);
    }

    return list;
  }

  private renderSkills(skills: Skills) {
    const list = document.createElement("div");
    list.className = "game-client-character-skill-list";

    for (const row of skillRows) {
      const progress = skills[row.key];
      if (!progress || progress.level <= 0) {
        continue;
      }

      list.append(createSkillRow(row.label, progress));
    }

    if (list.childElementCount === 0) {
      const empty = document.createElement("p");
      empty.className = "game-client-character-empty";
      empty.textContent = "No learned skills";
      list.append(empty);
    }

    return list;
  }

  private renderItems(summary: CharacterSummaryResponse) {
    const view = document.createElement("div");
    view.className = "game-client-character-equipment-view";

    const equipment = document.createElement("section");
    equipment.className = "game-client-character-equipment-column";
    equipment.append(sectionTitle("Equipment"), this.renderEquippedSlots(summary));

    const details = document.createElement("section");
    details.className = "game-client-character-details-column";
    details.append(sectionTitle("Details"), this.renderSelectedDetails(summary));

    const inventory = document.createElement("section");
    inventory.className = "game-client-character-inventory-column";
    const inventoryHeader = document.createElement("div");
    inventoryHeader.className = "game-client-character-inventory-header";
    const coins = document.createElement("span");
    const formattedCoins = formatCoinAmount(summary.coins);
    coins.className = "game-client-character-coins";
    coins.textContent = `Coins: ${formattedCoins}`;
    coins.setAttribute("aria-label", `Total coins: ${formattedCoins}`);
    inventoryHeader.append(sectionTitle("Inventory"), coins);
    inventory.append(inventoryHeader, this.renderInventory(summary));

    view.append(equipment, details, inventory);
    return view;
  }

  private renderMagicMarks(summary: CharacterSummaryResponse) {
    const magic = summary.magic;
    const view = document.createElement("div");
    view.className = "game-client-character-magic-view";

    const selectedCrystal = selectedMagicCrystal(magic, this.state.selectedMagicCrystalMarkId);
    const selectedCrystalMarkId = selectedCrystal?.markId;
    const selectedSpecialization = selectedCrystalMarkId
      ? selectedMagicSpecialization(
        selectedCrystalMarkId,
        this.state.selectedMagicSpecializationMarkId
      )
      : undefined;
    const selectedPath = selectedCrystalMarkId
      ? selectedMagicPath(
        magic,
        selectedCrystalMarkId,
        this.state.selectedMagicSpecializationMarkId
      )
      : undefined;
    const selectedAim = selectedPath
      ? selectedKnownMagicMark(
        magic,
        "aim",
        this.state.selectedMagicAimMarkId,
        aimsForPath(selectedPath.element.markId, selectedPath.specialization.markId)
      )
      : undefined;

    const columns = document.createElement("div");
    columns.className = "game-client-character-magic-columns";
    columns.append(
      this.renderMagicCrystalColumn(magic, selectedCrystalMarkId),
      this.renderMagicSpecializationColumn(
        magic,
        selectedCrystalMarkId,
        selectedSpecialization,
        selectedPath
      ),
      this.renderMagicAimColumn(magic, selectedSpecialization, selectedPath),
      this.renderMagicExtraEffectColumn(magic, selectedSpecialization, selectedPath, selectedAim)
    );
    view.append(
      this.renderMagicSelectedInfo(magic, selectedCrystal, selectedSpecialization, selectedPath),
      columns
    );
    return view;
  }

  private renderMagicCrystalColumn(
    magic: CharacterMagicSummary,
    selectedCrystalMarkId: string | undefined
  ) {
    const column = this.renderMagicColumn("Crystal Marks");
    const list = this.renderMagicMarkList();

    for (const mark of magic.ownedElements) {
      list.append(this.renderMagicMarkButton({
        mark,
        selected: mark.markId === selectedCrystalMarkId,
        dataset: "magicCrystalMarkId",
        status: "Earned"
      }));
    }

    if (list.childElementCount === 0) {
      list.append(this.renderMagicEmpty("None"));
    }

    column.append(list);
    return column;
  }

  private renderMagicSpecializationColumn(
    magic: CharacterMagicSummary,
    selectedCrystalMarkId: string | undefined,
    selectedSpecialization: MagicMarkSummary | undefined,
    selectedPath: MagicPathSummary | undefined
  ) {
    const column = this.renderMagicColumn("Specializations");

    if (!selectedCrystalMarkId) {
      column.append(this.renderMagicEmpty("Select a crystal"));
      return column;
    }

    const list = this.renderMagicMarkList();
    const possibleSpecializations = specializationsForElement(selectedCrystalMarkId);
    for (const mark of possibleSpecializations) {
      const path = magicPathFor(magic, selectedCrystalMarkId, mark.markId);
      list.append(this.renderMagicMarkButton({
        mark,
        selected: mark.markId === selectedSpecialization?.markId,
        dataset: "magicSpecializationMarkId",
        status: path ? `Depth ${path.depth}` : "Unbound"
      }));
    }

    if (list.childElementCount === 0) {
      list.append(this.renderMagicEmpty("None"));
    }

    column.append(list, this.renderMagicSpecializationAction(
      magic,
      selectedCrystalMarkId,
      selectedSpecialization,
      selectedPath
    ));
    return column;
  }

  private renderMagicSelectedInfo(
    magic: CharacterMagicSummary,
    selectedCrystal: MagicMarkSummary | undefined,
    selectedSpecialization: MagicMarkSummary | undefined,
    selectedPath: MagicPathSummary | undefined
  ) {
    const panel = document.createElement("section");
    panel.className = "game-client-character-magic-info";

    const points = document.createElement("div");
    points.className = "game-client-character-magic-points";
    points.append(
      elementWithText("span", "Specialization Points"),
      elementWithText("strong", String(magic.specializationPoints ?? 0))
    );

    const details = document.createElement("div");
    details.className = "game-client-character-magic-selected";
    const title = document.createElement("strong");
    title.textContent = selectedMagicTitle(selectedCrystal, selectedSpecialization);
    const status = document.createElement("span");
    status.textContent = selectedMagicStatus(selectedSpecialization, selectedPath);
    details.append(title, status);

    panel.append(points, details);
    if (this.state.magicActionError) {
      const error = document.createElement("p");
      error.className = "game-client-character-magic-action-error";
      error.textContent = this.state.magicActionError;
      panel.append(error);
    }

    return panel;
  }

  private renderMagicSpecializationAction(
    magic: CharacterMagicSummary,
    selectedCrystalMarkId: string | undefined,
    selectedSpecialization: MagicMarkSummary | undefined,
    selectedPath: MagicPathSummary | undefined
  ) {
    const action = document.createElement("div");
    action.className = "game-client-character-magic-action";

    const button = document.createElement("button");
    button.type = "button";
    button.className = "game-client-character-action-button";
    button.dataset.spendMagicSpecializationPoint = "true";
    button.disabled = !canSpendMagicSpecializationPoint(
      magic,
      selectedCrystalMarkId,
      selectedSpecialization,
      selectedPath,
      Boolean(this.state.pendingMagicAction)
    );
    button.textContent = magicSpecializationActionLabel(
      magic,
      selectedSpecialization,
      selectedPath,
      Boolean(this.state.pendingMagicAction)
    );

    action.append(button);
    return action;
  }

  private renderMagicAimColumn(
    magic: CharacterMagicSummary,
    selectedSpecialization: MagicMarkSummary | undefined,
    selectedPath: MagicPathSummary | undefined
  ) {
    const column = this.renderMagicColumn("Aim Marks");

    if (!selectedPath) {
      column.append(this.renderMagicEmpty(
        selectedSpecialization ? "Unlock specialization" : "Select a specialization"
      ));
      return column;
    }

    if (selectedPath.depth < MAGIC_TIER_AIM) {
      column.append(this.renderMagicLocked(MAGIC_TIER_AIM));
      return column;
    }

    const list = this.renderMagicMarkList();
    const possibleAims = aimsForPath(selectedPath.element.markId, selectedPath.specialization.markId);
    for (const mark of possibleAims) {
      const learnedMark = learnedMagicMarkFor(magic, "aim", mark.markId);
      const learned = Boolean(learnedMark?.unlocked);
      list.append(this.renderMagicMarkButton({
        mark,
        disabled: !learned,
        selected: learned && mark.markId === this.state.selectedMagicAimMarkId,
        dataset: "magicAimMarkId",
        status: learnedMagicMarkStatus(learnedMark)
      }));
    }

    if (list.childElementCount === 0) {
      list.append(this.renderMagicEmpty("None"));
    }

    column.append(list);
    return column;
  }

  private renderMagicExtraEffectColumn(
    magic: CharacterMagicSummary,
    selectedSpecialization: MagicMarkSummary | undefined,
    selectedPath: MagicPathSummary | undefined,
    selectedAim: MagicMarkSummary | undefined
  ) {
    const column = this.renderMagicColumn("Extra Effects");

    if (!selectedPath) {
      column.append(this.renderMagicEmpty(
        selectedSpecialization ? "Unlock specialization" : "Select a specialization"
      ));
      return column;
    }

    if (selectedPath.depth < MAGIC_TIER_EXTRA_EFFECT) {
      column.append(this.renderMagicLocked(MAGIC_TIER_EXTRA_EFFECT));
      return column;
    }

    if (!selectedAim) {
      column.append(this.renderMagicEmpty("Select an aim mark"));
      return column;
    }

    const list = this.renderMagicMarkList();
    const possibleExtraEffects = extraEffectsForPath(
      selectedPath.element.markId,
      selectedPath.specialization.markId,
      selectedAim.markId
    );
    for (const mark of possibleExtraEffects) {
      const learnedMark = learnedMagicMarkFor(magic, "extra_effect", mark.markId);
      const learned = Boolean(learnedMark?.unlocked);
      list.append(this.renderMagicMarkButton({
        mark,
        disabled: !learned,
        selected: learned && mark.markId === this.state.selectedMagicExtraEffectMarkId,
        dataset: "magicExtraEffectMarkId",
        status: learnedMagicMarkStatus(learnedMark)
      }));
    }

    if (list.childElementCount === 0) {
      list.append(this.renderMagicEmpty("None"));
    }

    column.append(list);
    return column;
  }

  private renderMagicColumn(title: string) {
    const column = document.createElement("section");
    column.className = "game-client-character-magic-column";
    column.append(sectionTitle(title));
    return column;
  }

  private renderMagicMarkList() {
    const list = document.createElement("div");
    list.className = "game-client-character-magic-mark-list";
    return list;
  }

  private renderMagicMarkButton(options: {
    mark: MagicMarkSummary;
    dataset:
      | "magicCrystalMarkId"
      | "magicSpecializationMarkId"
      | "magicAimMarkId"
      | "magicExtraEffectMarkId";
    selected?: boolean;
    disabled?: boolean;
    status?: string;
  }) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `game-client-character-magic-mark${options.selected ? " is-selected" : ""}`;
    button.disabled = Boolean(options.disabled);
    button.dataset[options.dataset] = options.mark.markId;
    button.dataset.markCategory = options.mark.category;
    button.ariaLabel = options.status
      ? `${options.mark.name}: ${options.status}`
      : options.mark.name;

    const symbol = document.createElement("span");
    symbol.className = "game-client-character-magic-mark-symbol";
    symbol.textContent = magicMarkInitials(options.mark.name);

    const label = document.createElement("span");
    label.className = "game-client-character-magic-mark-label";
    label.textContent = options.mark.name;

    const status = document.createElement("span");
    status.className = "game-client-character-magic-mark-status";
    status.textContent = options.status ?? "";

    button.append(symbol, label, status);
    return button;
  }

  private renderMagicLocked(requiredDepth: number) {
    const locked = document.createElement("div");
    locked.className = "game-client-character-magic-locked";
    locked.append(
      elementWithText("strong", "Locked"),
      elementWithText("span", `Depth ${requiredDepth}`)
    );
    return locked;
  }

  private renderMagicEmpty(message: string) {
    const empty = document.createElement("p");
    empty.className = "game-client-character-empty";
    empty.textContent = message;
    return empty;
  }

  private renderEquippedSlots(summary: CharacterSummaryResponse) {
    const layout = document.createElement("div");
    layout.className = "game-client-character-equipment-body";

    for (const slot of equipmentSlots) {
      const item = equippedItemForSlot(summary, slot.slot);
      const button = document.createElement("button");
      button.type = "button";
      button.className = `game-client-character-gear-slot${this.state.selectedEquipmentSlot === slot.slot ? " is-selected" : ""}`;
      button.dataset.equipmentSlot = slot.slot;
      button.style.gridArea = slot.area;
      button.ariaLabel = item ? `${slot.label}: ${item.name}` : `${slot.label}: empty`;

      const label = document.createElement("span");
      label.className = "game-client-character-slot-label";
      label.textContent = slot.label;

      if (item) {
        const image = document.createElement("img");
        image.src = itemImageUrl(item.itemId);
        image.alt = "";
        image.draggable = false;
        button.append(image, label);
      } else {
        button.classList.add("is-empty");
        button.append(label);
      }

      layout.append(button);
    }

    return layout;
  }

  private renderSelectedDetails(summary: CharacterSummaryResponse) {
    const content = document.createElement("div");
    content.className = "game-client-character-details";

    const inventoryItem = this.state.selectedInventoryItemId
      ? inventoryItemForInstance(summary, this.state.selectedInventoryItemId)
      : undefined;

    if (inventoryItem) {
      content.append(
        this.renderItemDetails(inventoryItem.definition, inventoryItem.quantity),
        this.renderContextualItemActions(contextualItemActions({
          definition: inventoryItem.definition,
          origin: "inventory",
          pending: this.state.itemActionPending
        }))
      );
      this.appendItemActionStatus(content);
      return content;
    }

    const selectedSlot = this.state.selectedEquipmentSlot;
    const equippedItem = selectedSlot ? equippedItemForSlot(summary, selectedSlot) : undefined;

    if (selectedSlot && equippedItem) {
      content.append(
        this.renderItemDetails(equippedItem),
        this.renderContextualItemActions(contextualItemActions({
          definition: equippedItem,
          origin: "equipped",
          equipmentSlot: selectedSlot,
          pending: this.state.itemActionPending
        }))
      );
      this.appendItemActionStatus(content);
      return content;
    }

    if (selectedSlot) {
      const empty = document.createElement("div");
      empty.className = "game-client-character-detail-empty";
      empty.append(
        elementWithText("h4", `${equipmentSlotLabel(selectedSlot)} Slot`),
        elementWithText("p", "Empty")
      );
      content.append(empty);
      this.appendItemActionStatus(content);
      return content;
    }

    const empty = document.createElement("div");
    empty.className = "game-client-character-detail-empty";
    empty.append(
      elementWithText("h4", "Select an item"),
      elementWithText("p", "Tap equipment or inventory to view details.")
    );
    content.append(empty);
    this.appendItemActionStatus(content);
    return content;
  }

  private renderItemDetails(definition: ItemDefinition, quantity?: number) {
    const wrapper = document.createElement("div");
    wrapper.className = "game-client-character-item-details";

    const title = document.createElement("h4");
    title.textContent = definition.name;

    const metadata = document.createElement("dl");
    metadata.className = "game-client-character-detail-meta";
    for (const row of itemDetailRows(definition, quantity)) {
      appendMetadata(metadata, row.label, row.value);
    }

    wrapper.append(title, metadata);
    return wrapper;
  }

  private renderContextualItemActions(actions: ContextualItemAction[]) {
    const container = document.createElement("div");
    container.className = "game-client-character-action-list";

    for (const action of actions) {
      container.append(this.renderContextualItemAction(action));
    }
    return container;
  }

  private renderContextualItemAction(action: ContextualItemAction) {
    if (action.kind === "none") {
      const message = document.createElement("p");
      message.className = "game-client-character-item-no-action";
      message.textContent = action.message;
      return message;
    }

    const button = document.createElement("button");
    button.type = "button";
    button.className = "game-client-character-action-button";
    button.disabled = action.disabled;
    button.textContent = action.label;
    if (action.kind === "equip") {
      button.dataset.equipSlot = action.slot;
    } else if (action.kind === "unequip") {
      button.dataset.unequipSelected = "true";
    } else {
      button.dataset.useSelected = "true";
    }
    return button;
  }

  private appendItemActionStatus(content: HTMLElement) {
    if (!this.state.itemActionStatus) {
      return;
    }
    const status = document.createElement("p");
    status.className = "game-client-character-item-action-status";
    status.setAttribute("role", "status");
    status.dataset.tone = this.state.itemActionStatusTone ?? "default";
    status.textContent = this.state.itemActionStatus;
    content.append(status);
  }

  private renderInventory(summary: CharacterSummaryResponse) {
    const grid = document.createElement("div");
    grid.className = "game-client-character-inventory-grid game-client-loot-slot-grid";

    if (summary.inventory.length === 0) {
      const empty = document.createElement("p");
      empty.className = "game-client-character-empty";
      empty.textContent = "Empty";
      return empty;
    }

    for (const item of summary.inventory) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = `game-client-loot-slot game-client-character-inventory-slot${this.state.selectedInventoryItemId === item.instanceId ? " is-selected" : ""}`;
      button.dataset.inventoryItemId = item.instanceId;
      button.ariaLabel = item.definition.name;

      const image = document.createElement("img");
      image.src = itemImageUrl(item.definition.itemId);
      image.alt = "";
      image.draggable = false;

      const quantity = document.createElement("span");
      quantity.className = "game-client-loot-quantity";
      quantity.textContent = String(item.quantity);

      button.append(image, quantity);
      grid.append(button);
    }

    return grid;
  }

  private renderMessage(message: string, tone: "default" | "error" = "default") {
    const element = document.createElement("p");
    element.className = "game-client-character-message";
    element.dataset.tone = tone;
    element.textContent = message;
    return element;
  }
}

export function formatQuestReward(rewards: QuestRewardSummary): string {
  const parts = [`${rewards.experience} XP`];
  for (const item of rewards.items) {
    parts.push(`${item.quantity} ${pluralizeItemName(item.name, item.quantity)}`);
  }
  return `Reward: ${parts.join(", ")}`;
}

function pluralizeItemName(name: string, quantity: number): string {
  return quantity === 1 || name.endsWith("s") ? name : `${name}s`;
}

function createResourceBar(
  label: string,
  current: number,
  max: number,
  tone: "hp" | "mana" | "xp"
) {
  const wrapper = document.createElement("div");
  wrapper.className = "game-client-character-bar";

  const row = document.createElement("div");
  row.className = "game-client-character-bar-row";
  row.append(elementWithText("span", label), elementWithText("strong", `${current}/${max}`));

  const track = document.createElement("span");
  track.className = "game-client-character-bar-track";

  const fill = document.createElement("span");
  fill.className = `game-client-character-bar-fill game-client-character-bar-fill-${tone}`;
  fill.style.width = `${Math.round(progressRatio(current, max) * 100)}%`;

  track.append(fill);
  wrapper.append(row, track);
  return wrapper;
}

function createSkillRow(label: string, progress: Progress | undefined) {
  const current = progress?.currentExperience ?? 0;
  const max = progress?.experienceToNext ?? 0;

  const row = document.createElement("div");
  row.className = "game-client-character-skill";

  const header = document.createElement("div");
  header.className = "game-client-character-skill-header";
  header.append(
    elementWithText("span", `${label} - Level ${progress?.level ?? 0}`),
    elementWithText("strong", `${current}/${max}`)
  );

  const track = document.createElement("span");
  track.className = "game-client-character-skill-track";
  const fill = document.createElement("span");
  fill.style.width = `${Math.round(progressRatio(current, max) * 100)}%`;
  track.append(fill);

  row.append(header, track);
  return row;
}

function sectionTitle(text: string) {
  const title = document.createElement("h3");
  title.textContent = text;
  return title;
}

export function battleStatRows(stats: FinalBattleStats): Array<[string, string]> {
  if (!stats.offHandAttack) {
    return [
      ["Max Life", String(stats.maxHp)],
      ["Max Mana", String(stats.maxMana)],
      ["Attack", formatNumber(stats.attackPower)],
      ["Defense", formatNumber(stats.defense)],
      ["Dodge", formatPercent(stats.dodgeChance)],
      ["Block", formatPercent(stats.blockChance)],
      ["Attack Speed", `${formatNumber(stats.attackInterval)}s`],
      ["Range", formatNumber(stats.attackRange)],
      ["Move Speed", formatNumber(stats.movementSpeed)]
    ];
  }

  return [
    ["Max Life", String(stats.maxHp)],
    ["Max Mana", String(stats.maxMana)],
    ["Main Attack", formatNumber(stats.attackPower)],
    ["Off-hand Attack", formatNumber(stats.offHandAttack.attackPower)],
    ["Defense", formatNumber(stats.defense)],
    ["Dodge", formatPercent(stats.dodgeChance)],
    ["Block", formatPercent(stats.blockChance)],
    ["Main Attack Speed", `${formatNumber(stats.attackInterval)}s`],
    ["Off-hand Attack Speed", `${formatNumber(stats.offHandAttack.attackInterval)}s`],
    ["Main Range", formatNumber(stats.attackRange)],
    ["Off-hand Range", formatNumber(stats.offHandAttack.attackRange)],
    ["Per-hand Damage", formatPercent(stats.dualWieldDamageMultiplier ?? 0)],
    ["Move Speed", formatNumber(stats.movementSpeed)]
  ];
}

function equippedItemForSlot(summary: CharacterSummaryResponse, slot: EquipmentSlot) {
  const itemId = itemIdForSlot(summary, slot);
  if (!itemId) {
    return undefined;
  }

  return summary.equippedItems.find((item) => item.itemId === itemId);
}

function inventoryItemForInstance(summary: CharacterSummaryResponse, instanceId: string) {
  return summary.inventory.find((item) => item.instanceId === instanceId);
}

export function targetSlotForInventoryItem(
  item: InventoryItemSummary,
  preferredSlot?: EquipmentSlot
) {
  if (item.definition.itemKind !== "equipment" || !item.definition.equipment) {
    return undefined;
  }

  const allowedSlots = item.definition.equipment.allowedSlots;
  if (
    preferredSlot &&
    allowedSlots.includes(preferredSlot)
  ) {
    return preferredSlot;
  }

  return allowedSlots[0];
}

export type ContextualItemAction =
  | {
      kind: "equip";
      slot: EquipmentSlot;
      label: string;
      disabled: boolean;
    }
  | {
      kind: "unequip";
      slot: EquipmentSlot;
      label: string;
      disabled: boolean;
    }
  | {
      kind: "use";
      label: string;
      disabled: boolean;
    }
  | {
      kind: "none";
      message: string;
    };

export function contextualItemActions(options: {
  definition: ItemDefinition;
  origin: "inventory" | "equipped";
  equipmentSlot?: EquipmentSlot;
  pending?: boolean;
}): ContextualItemAction[] {
  if (options.origin === "equipped" && options.equipmentSlot) {
    return [{
      kind: "unequip",
      slot: options.equipmentSlot,
      label: `Unequip ${equipmentSlotLabel(options.equipmentSlot)}`,
      disabled: Boolean(options.pending)
    }];
  }

  if (options.definition.itemKind === "equipment") {
    const allowedSlots = options.definition.equipment?.allowedSlots ?? [];
    if (allowedSlots.length === 0) {
      return [{ kind: "none", message: "No action is available for this equipment." }];
    }

    return allowedSlots.map((slot) => ({
      kind: "equip",
      slot,
      label: `Equip to ${equipmentSlotLabel(slot)}`,
      disabled: Boolean(options.pending)
    }));
  }

  if (options.definition.itemKind === "consumable") {
    return [{
      kind: "use",
      label: `Use ${options.definition.name}`,
      disabled: Boolean(options.pending)
    }];
  }

  return [{
    kind: "none",
    message: "No action is available for this ingredient."
  }];
}

function itemIdForSlot(summary: CharacterSummaryResponse, slot: EquipmentSlot) {
  switch (slot) {
    case "head":
      return summary.equipment.head;
    case "chest":
      return summary.equipment.chest;
    case "legs":
      return summary.equipment.legs;
    case "feet":
      return summary.equipment.feet;
    case "main_hand":
      return summary.equipment.mainHand;
    case "off_hand":
      return summary.equipment.offHand;
  }
}

function equipmentSlotLabel(slot: EquipmentSlot) {
  return equipmentSlots.find((entry) => entry.slot === slot)?.label ?? formatItemType(slot);
}

function isCharacterModalTab(tab: string | undefined): tab is CharacterModalTab {
	return tab === "overview" || tab === "items" || tab === "magic-marks" || tab === "quests";
}

function selectedMagicCrystal(
  magic: CharacterMagicSummary,
  selectedCrystalMarkId: string | undefined
) {
  return magic.ownedElements.find((mark) => mark.markId === selectedCrystalMarkId) ??
    magic.ownedElements[0];
}

function selectedMagicSpecialization(
  selectedCrystalMarkId: string,
  selectedSpecializationMarkId: string | undefined
) {
  if (!selectedSpecializationMarkId) {
    return undefined;
  }

  return specializationsForElement(selectedCrystalMarkId)
    .find((mark) => mark.markId === selectedSpecializationMarkId);
}

function selectedMagicPath(
  magic: CharacterMagicSummary,
  selectedCrystalMarkId: string,
  selectedSpecializationMarkId: string | undefined
) {
  if (!selectedSpecializationMarkId) {
    return undefined;
  }

  return magicPathFor(magic, selectedCrystalMarkId, selectedSpecializationMarkId);
}

function magicPathFor(
  magic: CharacterMagicSummary,
  elementMarkId: string,
  specializationMarkId: string
) {
  return magic.paths.find((path) =>
    path.element.markId === elementMarkId &&
    path.specialization.markId === specializationMarkId
  );
}

function learnedMagicMarkFor(
  magic: CharacterMagicSummary,
  category: string,
  markId: string
) {
  return magic.learnedMarks.find((learnedMark) =>
    learnedMark.mark.category === category &&
    learnedMark.mark.markId === markId
  );
}

function selectedKnownMagicMark(
  magic: CharacterMagicSummary,
  category: string,
  selectedMarkId: string | undefined,
  possibleMarks: MagicMarkSummary[]
) {
  if (!selectedMarkId) {
    return undefined;
  }

  const possibleMark = possibleMarks.find((mark) => mark.markId === selectedMarkId);
  const learnedMark = learnedMagicMarkFor(magic, category, selectedMarkId);
  return possibleMark && learnedMark?.unlocked ? possibleMark : undefined;
}

function learnedMagicMarkStatus(learnedMark: MagicLearnedMarkSummary | undefined) {
  if (!learnedMark) {
    return "Unlearned";
  }

  if (!learnedMark.unlocked) {
    return "Locked";
  }

  if (learnedMark.progressToNext > 0) {
    return `Lv ${learnedMark.level} ${learnedMark.currentProgress}/${learnedMark.progressToNext}`;
  }

  return `Lv ${learnedMark.level}`;
}

function selectedMagicTitle(
  selectedCrystal: MagicMarkSummary | undefined,
  selectedSpecialization: MagicMarkSummary | undefined
) {
  if (selectedCrystal && selectedSpecialization) {
    return `${selectedCrystal.name} > ${selectedSpecialization.name}`;
  }

  if (selectedCrystal) {
    return selectedCrystal.name;
  }

  return "No magic mark selected";
}

function selectedMagicStatus(
  selectedSpecialization: MagicMarkSummary | undefined,
  selectedPath: MagicPathSummary | undefined
) {
  if (!selectedSpecialization) {
    return "Select a specialization to inspect its path.";
  }

  if (!selectedPath) {
    return "Not learned yet. Spend 1 point to unlock this specialization.";
  }

  if (selectedPath.depth >= MAGIC_TIER_EXTRA_EFFECT) {
    return "Depth 3. This path is fully deepened.";
  }

  return `Depth ${selectedPath.depth}. Spend 1 point to deepen to Depth ${selectedPath.depth + 1}.`;
}

function canSpendMagicSpecializationPoint(
  magic: CharacterMagicSummary,
  selectedCrystalMarkId: string | undefined,
  selectedSpecialization: MagicMarkSummary | undefined,
  selectedPath: MagicPathSummary | undefined,
  pending: boolean
) {
  return Boolean(
    !pending &&
    selectedCrystalMarkId &&
    selectedSpecialization &&
    (magic.specializationPoints ?? 0) > 0 &&
    (!selectedPath || selectedPath.depth < MAGIC_TIER_EXTRA_EFFECT)
  );
}

function magicSpecializationActionLabel(
  magic: CharacterMagicSummary,
  selectedSpecialization: MagicMarkSummary | undefined,
  selectedPath: MagicPathSummary | undefined,
  pending: boolean
) {
  if (pending) {
    return "Spending";
  }

  if (!selectedSpecialization) {
    return "Select Specialization";
  }

  if (selectedPath && selectedPath.depth >= MAGIC_TIER_EXTRA_EFFECT) {
    return "Max Depth";
  }

  if ((magic.specializationPoints ?? 0) <= 0) {
    return "No Points";
  }

  if (!selectedPath) {
    return "Unlock Specialization";
  }

  return `Deepen to Depth ${selectedPath.depth + 1}`;
}

function magicMarkInitials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part.slice(0, 1).toUpperCase())
    .join("");
}

function progressRatio(current: number, max: number) {
  if (max <= 0) {
    return 0;
  }

  return Math.max(0, Math.min(current / max, 1));
}

function elementWithText<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  text: string
) {
  const element = document.createElement(tag);
  element.textContent = text;
  return element;
}
