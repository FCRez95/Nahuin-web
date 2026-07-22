export type ConversationChoice = {
  id: string;
  label: string;
  nextPageIndex?: number;
  closesConversation?: boolean;
};

export type ConversationTaskStatus = {
  title: string;
  description: string;
  tone?: "pending" | "complete";
};

export type ConversationPage = {
  speakerName?: string;
  text: string;
  continueLabel?: string;
  taskStatus?: ConversationTaskStatus;
  choices?: ConversationChoice[];
  allowBack?: boolean;
};

export type Conversation = {
  speakerName: string;
  pages: ConversationPage[];
  closable?: boolean;
  onChoice?: (choiceId: string, pageIndex: number) => void | boolean | Promise<void | boolean>;
  onComplete?: () => void | Promise<void>;
};

export class ConversationModal {
  private backdrop?: HTMLElement;
  private conversation?: Conversation;
  private pageIndex = 0;
  private open = false;
  private pendingChoice = false;
  private errorMessage = "";
  private conversationGeneration = 0;
  private previouslyFocused?: HTMLElement;

  constructor(private readonly root: HTMLElement) {}

  mount() {
    const backdrop = document.createElement("div");
    backdrop.className = "game-client-conversation-backdrop";
    backdrop.hidden = true;
    backdrop.dataset.gameUi = "true";
    backdrop.innerHTML = `
      <section class="game-client-conversation-modal" data-game-ui role="dialog" aria-modal="true" aria-live="polite" aria-labelledby="game-client-conversation-speaker">
        <header class="game-client-conversation-header">
          <div>
            <span class="game-client-conversation-eyebrow">Speaking with</span>
            <h2 id="game-client-conversation-speaker" data-conversation-speaker></h2>
          </div>
          <span class="game-client-conversation-progress" data-conversation-progress></span>
          <button type="button" class="game-client-conversation-close" data-close-conversation aria-label="Close conversation">Close</button>
        </header>
        <div class="game-client-conversation-body">
          <p data-conversation-text></p>
          <aside class="game-client-conversation-task" data-conversation-task hidden>
            <strong data-conversation-task-title></strong>
            <span data-conversation-task-description></span>
          </aside>
        </div>
        <footer class="game-client-conversation-actions" data-conversation-actions></footer>
        <p class="game-client-conversation-error" data-conversation-error aria-live="polite"></p>
      </section>
    `;

    backdrop.addEventListener("click", (event) => {
      event.stopPropagation();
    });
    backdrop.querySelector("[data-close-conversation]")?.addEventListener("click", () => {
      this.close();
    });
    this.backdrop = backdrop;
    this.root.append(backdrop);
  }

  destroy() {
    this.close(false);
    this.backdrop?.remove();
    this.backdrop = undefined;
  }

  show(conversation: Conversation, previouslyFocused?: HTMLElement) {
    if (!this.backdrop) {
      return;
    }

    this.conversationGeneration++;
    this.conversation = conversation;
    this.pageIndex = 0;
    this.pendingChoice = false;
    this.errorMessage = "";
    this.open = true;
    this.previouslyFocused = previouslyFocused ?? (
      document.activeElement instanceof HTMLElement ? document.activeElement : undefined
    );
    this.backdrop.hidden = false;
    this.render();
  }

  isOpen() {
    return this.open;
  }

  close(restoreFocus = true) {
    if (!this.open && !this.conversation) {
      return undefined;
    }
    const focusTarget = this.previouslyFocused;
    this.conversationGeneration++;
    this.conversation = undefined;
    this.pageIndex = 0;
    this.pendingChoice = false;
    this.errorMessage = "";
    this.open = false;
    this.previouslyFocused = undefined;
    if (this.backdrop) {
      this.backdrop.hidden = true;
    }
    if (restoreFocus) {
      focusTarget?.focus();
    }
    return focusTarget;
  }

  private render() {
    if (!this.backdrop || !this.conversation) {
      return;
    }

    const pages = this.conversation.pages;
    const page = pages[this.pageIndex];
    if (!page) {
      void this.complete();
      return;
    }

    const speakerEl = requireEl(this.backdrop, "[data-conversation-speaker]");
    const progressEl = requireEl(this.backdrop, "[data-conversation-progress]");
    const textEl = requireEl(this.backdrop, "[data-conversation-text]");
    const taskEl = requireEl(this.backdrop, "[data-conversation-task]");
    const taskTitleEl = requireEl(this.backdrop, "[data-conversation-task-title]");
    const taskDescriptionEl = requireEl(this.backdrop, "[data-conversation-task-description]");
    const actionsEl = requireEl(this.backdrop, "[data-conversation-actions]");
    const errorEl = requireEl(this.backdrop, "[data-conversation-error]");
    const closeEl = this.backdrop.querySelector<HTMLButtonElement>("[data-close-conversation]");
    errorEl.textContent = this.errorMessage;
    this.backdrop
      .querySelector("[role=dialog]")
      ?.setAttribute("aria-busy", String(this.pendingChoice));
    if (closeEl) {
      closeEl.hidden = !this.conversation.closable;
      closeEl.disabled = this.pendingChoice;
    }

    speakerEl.textContent = page.speakerName ?? this.conversation.speakerName;
    progressEl.textContent = `${this.pageIndex + 1}/${pages.length}`;
    textEl.textContent = page.text;
    if (page.taskStatus) {
      taskEl.hidden = false;
      taskEl.dataset.tone = page.taskStatus.tone ?? "pending";
      taskTitleEl.textContent = page.taskStatus.title;
      taskDescriptionEl.textContent = page.taskStatus.description;
    } else {
      taskEl.hidden = true;
      taskEl.removeAttribute("data-tone");
      taskTitleEl.textContent = "";
      taskDescriptionEl.textContent = "";
    }

    actionsEl.replaceChildren();
    actionsEl.classList.toggle("has-back", this.pageIndex > 0);
    const backButton = page.allowBack === false ? undefined : this.createBackButton();
    if (backButton) {
      actionsEl.append(backButton);
    }

    const choices = page.choices ?? [];
    if (choices.length > 0) {
      let firstButton: HTMLButtonElement | undefined;
      for (const choice of choices) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = "game-client-conversation-primary-button";
        button.textContent = choice.label;
        button.disabled = this.pendingChoice;
        button.addEventListener("click", () => {
          void this.choose(choice);
        });
        actionsEl.append(button);
        firstButton ??= button;
      }
      firstButton?.focus();
      return;
    }

    const advance = document.createElement("button");
    advance.type = "button";
    advance.className = "game-client-conversation-primary-button";
    advance.textContent = page.continueLabel ?? (
      this.pageIndex >= pages.length - 1 ? "Continue" : "Next"
    );
    advance.addEventListener("click", () => {
      void this.advance();
    });
    actionsEl.append(advance);
    advance.focus();
  }

  private createBackButton() {
    if (this.pageIndex <= 0) {
      return undefined;
    }

    const back = document.createElement("button");
    back.type = "button";
    back.className = "game-client-conversation-back-button";
    back.textContent = "Back";
    back.disabled = this.pendingChoice;
    back.addEventListener("click", () => {
      this.back();
    });
    return back;
  }

  private async choose(choice: ConversationChoice) {
    if (!this.conversation || this.pendingChoice) {
      return;
    }
    const generation = this.conversationGeneration;
    const conversation = this.conversation;
    const pageIndex = this.pageIndex;
    this.pendingChoice = true;
    this.errorMessage = "";
    this.render();
    let shouldAdvance: void | boolean;
    try {
      shouldAdvance = await conversation.onChoice?.(choice.id, pageIndex);
    } catch (error) {
      if (!this.isCurrentConversation(conversation, generation)) return;
      this.pendingChoice = false;
      this.errorMessage = error instanceof Error ? error.message : "Unable to continue.";
      this.render();
      return;
    }
    if (!this.isCurrentConversation(conversation, generation)) return;
    this.pendingChoice = false;
    if (shouldAdvance === false) {
      this.render();
      return;
    }
    if (choice.closesConversation) {
      await this.complete();
      return;
    }

    if (choice.nextPageIndex !== undefined) {
      this.pageIndex = choice.nextPageIndex;
      this.render();
      return;
    }

    await this.advance();
  }

  private async advance() {
    if (!this.conversation) {
      return;
    }

    if (this.pageIndex >= this.conversation.pages.length - 1) {
      await this.complete();
      return;
    }

    this.pageIndex++;
    this.render();
  }

  private back() {
    if (!this.conversation || this.pendingChoice || this.pageIndex <= 0) {
      return;
    }

    this.pageIndex--;
    this.render();
  }

  private async complete() {
    const conversation = this.conversation;
    this.close();
    await conversation?.onComplete?.();
  }

  private isCurrentConversation(conversation: Conversation, generation: number) {
    return this.open &&
      this.conversation === conversation &&
      this.conversationGeneration === generation;
  }
}

function requireEl(root: ParentNode, selector: string) {
  const element = root.querySelector<HTMLElement>(selector);
  if (!element) {
    throw new Error(`Missing conversation element: ${selector}`);
  }
  return element;
}
