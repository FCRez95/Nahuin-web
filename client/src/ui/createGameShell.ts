export type GameShellElements = {
  playerHpFill: HTMLDivElement;
  playerManaFill: HTMLDivElement;
  playerNameEl: HTMLDivElement;
  hpValueEl: HTMLDivElement;
  manaValueEl: HTMLDivElement;
  connectionEl: HTMLSpanElement;
  connectionDotEl: HTMLSpanElement;
  selectedTargetEl: HTMLButtonElement;
  prepareSpellButton: HTMLButtonElement;
  spellCastButton: HTMLButtonElement;
  lootPanel: HTMLDivElement;
  lootList: HTMLDivElement;
  pickAllButton: HTMLButtonElement;
  closeLootButton: HTMLButtonElement;
  toastStack: HTMLDivElement;
  joystickEl: HTMLDivElement;
  joystickKnobEl: HTMLDivElement;
  perfPanel: HTMLDivElement;
  perfModeEl: HTMLElement;
  perfFpsEl: HTMLElement;
  perfFrameEl: HTMLElement;
};

export function createGameShell(root: HTMLDivElement, loadTestActive: boolean): GameShellElements {
  root.className = "app-shell";
  root.innerHTML = `
    <div class="hud">
      <div class="hud-panel">
        <div class="hud-heading">
          <div class="player-name" data-player-name>Loading</div>
          <span class="connection">
            <span class="connection-dot" data-connection-dot></span>
            <span data-connection>Booting</span>
          </span>
        </div>
        <div class="bar-group">
          <div class="resource-row">
            <span>HP</span>
            <span class="resource-track"><span class="resource-fill" data-hp-fill></span></span>
            <span data-hp-value>0/0</span>
          </div>
          <div class="resource-row">
            <span>Mana</span>
            <span class="resource-track"><span class="resource-fill mana" data-mana-fill></span></span>
            <span data-mana-value>0/0</span>
          </div>
        </div>
      </div>
      <div class="hud-actions">
        <button type="button" data-selected-target disabled>No target</button>
        <button type="button" data-prepare-spell>Prepare Fire</button>
        <button type="button" data-cast-spell disabled>Cast</button>
      </div>
    </div>
    <div class="loot-panel is-hidden" data-loot-panel>
      <p class="loot-title">Loot</p>
      <div class="loot-list" data-loot-list></div>
      <div class="loot-actions">
        <button type="button" data-close-loot>Close</button>
        <button type="button" data-pick-all>Pick All</button>
      </div>
    </div>
    <div class="perf-panel" data-perf-panel>
      <span data-perf-mode>Live</span>
      <span data-perf-fps>0 FPS</span>
      <span data-perf-frame>0 ms</span>
    </div>
    <div class="touch-joystick" data-touch-joystick aria-label="Movement joystick">
      <div class="touch-joystick-knob" data-touch-joystick-knob></div>
    </div>
    <div class="toast-stack" data-toast-stack></div>
  `;

  const elements: GameShellElements = {
    playerHpFill: requireEl(root, "[data-hp-fill]"),
    playerManaFill: requireEl(root, "[data-mana-fill]"),
    playerNameEl: requireEl(root, "[data-player-name]"),
    hpValueEl: requireEl(root, "[data-hp-value]"),
    manaValueEl: requireEl(root, "[data-mana-value]"),
    connectionEl: requireEl(root, "[data-connection]"),
    connectionDotEl: requireEl(root, "[data-connection-dot]"),
    selectedTargetEl: requireEl(root, "[data-selected-target]"),
    prepareSpellButton: requireEl(root, "[data-prepare-spell]"),
    spellCastButton: requireEl(root, "[data-cast-spell]"),
    lootPanel: requireEl(root, "[data-loot-panel]"),
    lootList: requireEl(root, "[data-loot-list]"),
    pickAllButton: requireEl(root, "[data-pick-all]"),
    closeLootButton: requireEl(root, "[data-close-loot]"),
    toastStack: requireEl(root, "[data-toast-stack]"),
    joystickEl: requireEl(root, "[data-touch-joystick]"),
    joystickKnobEl: requireEl(root, "[data-touch-joystick-knob]"),
    perfPanel: requireEl(root, "[data-perf-panel]"),
    perfModeEl: requireEl(root, "[data-perf-mode]"),
    perfFpsEl: requireEl(root, "[data-perf-fps]"),
    perfFrameEl: requireEl(root, "[data-perf-frame]")
  };

  elements.perfPanel.classList.toggle("is-load-test", loadTestActive);
  return elements;
}

function requireEl<T extends HTMLElement>(root: HTMLElement, selector: string): T {
  const el = root.querySelector<T>(selector);
  if (!el) {
    throw new Error(`Missing element ${selector}`);
  }
  return el;
}
