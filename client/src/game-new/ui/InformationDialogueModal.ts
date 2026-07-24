import type { InformationDialogue } from "../../shared/types";
import { InformationDialogueState } from "./InformationDialogueState";

export class InformationDialogueModal {
  private backdrop?: HTMLElement;
  private information?: InformationDialogue;
  private readonly selection = new InformationDialogueState();
  private open = false;
  private previouslyFocused?: HTMLElement;

  constructor(private readonly root: HTMLElement) {}

  mount() {
    const backdrop = document.createElement("div");
    backdrop.className = "game-client-information-backdrop";
    backdrop.hidden = true;
    backdrop.dataset.gameUi = "true";
    backdrop.innerHTML = `
      <section class="game-client-information-modal" data-game-ui role="dialog" aria-modal="true" aria-labelledby="game-client-information-title">
        <header class="game-client-information-header">
          <div>
            <span class="game-client-information-eyebrow">Speaking with</span>
            <h2 id="game-client-information-title" data-information-title></h2>
          </div>
          <button type="button" class="game-client-information-close" data-close-information aria-label="Close information dialogue">Close</button>
        </header>
        <p class="game-client-information-introduction" data-information-introduction></p>
        <div class="game-client-information-content">
          <nav class="game-client-information-topics" data-information-topics aria-label="Conversation topics"></nav>
          <article class="game-client-information-detail" data-information-detail tabindex="-1">
            <h3 data-information-topic-title></h3>
            <p data-information-topic-text></p>
          </article>
        </div>
      </section>
    `;
    backdrop.addEventListener("click", (event) => {
      event.stopPropagation();
    });
    backdrop.querySelector("[data-close-information]")?.addEventListener("click", () => {
      this.close();
    });
    this.backdrop = backdrop;
    this.root.append(backdrop);
  }

  show(information: InformationDialogue, previouslyFocused?: HTMLElement) {
    if (!this.backdrop || information.topics.length === 0) {
      return;
    }
    if (!this.selection.reset(information)) {
      return;
    }
    this.information = information;
    this.previouslyFocused = previouslyFocused ?? (
      document.activeElement instanceof HTMLElement ? document.activeElement : undefined
    );
    this.open = true;
    this.backdrop.hidden = false;
    this.render();
  }

  isOpen() {
    return this.open;
  }

  close(restoreFocus = true) {
    if (!this.open && !this.information) {
      return undefined;
    }
    const focusTarget = this.previouslyFocused;
    this.information = undefined;
    this.selection.clear();
    this.previouslyFocused = undefined;
    this.open = false;
    if (this.backdrop) {
      this.backdrop.hidden = true;
    }
    if (restoreFocus) {
      focusTarget?.focus();
    }
    return focusTarget;
  }

  destroy() {
    this.close(false);
    this.backdrop?.remove();
    this.backdrop = undefined;
  }

  private render() {
    if (!this.backdrop || !this.information) {
      return;
    }
    requireEl(this.backdrop, "[data-information-title]").textContent = this.information.title;
    requireEl(this.backdrop, "[data-information-introduction]").textContent = this.information.introduction;
    const topicsEl = requireEl(this.backdrop, "[data-information-topics]");
    topicsEl.replaceChildren();
    let selectedButton: HTMLButtonElement | undefined;
    if (this.selection.activeParentTopicId()) {
      const back = document.createElement("button");
      back.type = "button";
      back.className = "game-client-information-topic game-client-information-topic-back";
      back.textContent = "Back to Skills";
      back.addEventListener("click", () => {
        this.selection.backToRoots();
        this.render();
      });
      topicsEl.append(back);
    }
    for (const topic of this.selection.visibleTopics()) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "game-client-information-topic";
      button.textContent = topic.label;
      const selected = topic.topicId === this.selection.selectedTopic()?.topicId;
      button.setAttribute("aria-pressed", String(selected));
      button.classList.toggle("is-active", selected);
      button.addEventListener("click", () => {
        this.selection.select(topic.topicId);
        this.render();
      });
      topicsEl.append(button);
      if (selected) {
        selectedButton = button;
      }
    }

    const selectedTopic = this.selection.selectedTopic() ?? this.information.topics[0];
    requireEl(this.backdrop, "[data-information-topic-title]").textContent = selectedTopic.label;
    requireEl(this.backdrop, "[data-information-topic-text]").textContent = selectedTopic.text;
    selectedButton?.focus();
  }
}

function requireEl(root: ParentNode, selector: string) {
  const element = root.querySelector<HTMLElement>(selector);
  if (!element) {
    throw new Error(`Missing information dialogue element: ${selector}`);
  }
  return element;
}
