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
};

export type Conversation = {
  speakerName: string;
  pages: ConversationPage[];
  onChoice?: (choiceId: string, pageIndex: number) => void | Promise<void>;
  onComplete?: () => void | Promise<void>;
};

export class ConversationModal {
  private backdrop?: HTMLElement;
  private conversation?: Conversation;
  private pageIndex = 0;
  private open = false;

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
        </header>
        <div class="game-client-conversation-body">
          <p data-conversation-text></p>
          <aside class="game-client-conversation-task" data-conversation-task hidden>
            <strong data-conversation-task-title></strong>
            <span data-conversation-task-description></span>
          </aside>
        </div>
        <footer class="game-client-conversation-actions" data-conversation-actions></footer>
      </section>
    `;

    backdrop.addEventListener("click", (event) => {
      event.stopPropagation();
    });
    this.backdrop = backdrop;
    this.root.append(backdrop);
  }

  destroy() {
    this.conversation = undefined;
    this.open = false;
    this.backdrop?.remove();
    this.backdrop = undefined;
  }

  show(conversation: Conversation) {
    if (!this.backdrop) {
      return;
    }

    this.conversation = conversation;
    this.pageIndex = 0;
    this.open = true;
    this.backdrop.hidden = false;
    this.render();
  }

  isOpen() {
    return this.open;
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
    const backButton = this.createBackButton();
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
    back.addEventListener("click", () => {
      this.back();
    });
    return back;
  }

  private async choose(choice: ConversationChoice) {
    if (!this.conversation) {
      return;
    }

    await this.conversation.onChoice?.(choice.id, this.pageIndex);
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
    if (!this.conversation || this.pageIndex <= 0) {
      return;
    }

    this.pageIndex--;
    this.render();
  }

  private async complete() {
    const conversation = this.conversation;
    this.conversation = undefined;
    this.pageIndex = 0;
    this.open = false;
    if (this.backdrop) {
      this.backdrop.hidden = true;
    }
    await conversation?.onComplete?.();
  }
}

function requireEl(root: ParentNode, selector: string) {
  const element = root.querySelector<HTMLElement>(selector);
  if (!element) {
    throw new Error(`Missing conversation element: ${selector}`);
  }
  return element;
}
