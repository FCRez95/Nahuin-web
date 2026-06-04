type InstallPromptChoice = {
  outcome: "accepted" | "dismissed";
  platform: string;
};

type BeforeInstallPromptEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<InstallPromptChoice>;
};

export function bindInstallPrompt(root: HTMLElement) {
  const card = root.querySelector<HTMLElement>("[data-install-card]");
  const button = root.querySelector<HTMLButtonElement>("[data-install-button]");
  const status = root.querySelector<HTMLElement>("[data-install-status]");

  if (!card || !button || !status) {
    return;
  }

  let pendingPrompt: BeforeInstallPromptEvent | undefined;

  const hide = () => {
    card.hidden = true;
    button.disabled = true;
  };

  const show = () => {
    if (isStandalone()) {
      hide();
      return;
    }

    card.hidden = false;
    button.disabled = false;
  };

  if (isStandalone()) {
    hide();
    return;
  }

  if (isAppleTouchDevice()) {
    card.hidden = false;
    button.hidden = true;
    status.textContent = "Use Safari share menu to add Nahuin to Home Screen.";
  }

  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    pendingPrompt = event as BeforeInstallPromptEvent;
    button.hidden = false;
    status.textContent = "Install Nahuin for a full-screen mobile experience.";
    show();
  });

  window.addEventListener("appinstalled", () => {
    status.textContent = "Installed.";
    hide();
  });

  button.addEventListener("click", async () => {
    if (!pendingPrompt) {
      return;
    }

    button.disabled = true;
    await pendingPrompt.prompt();
    const choice = await pendingPrompt.userChoice;
    pendingPrompt = undefined;

    if (choice.outcome === "accepted") {
      status.textContent = "Installed.";
      hide();
      return;
    }

    status.textContent = "Install dismissed.";
    hide();
  });
}

function isStandalone() {
  return window.matchMedia("(display-mode: standalone)").matches ||
    Boolean((navigator as Navigator & { standalone?: boolean }).standalone);
}

function isAppleTouchDevice() {
  return /iphone|ipad|ipod/i.test(navigator.userAgent) ||
    (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
}
