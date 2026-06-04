import type { Session, SupabaseClient } from "@supabase/supabase-js";
import { bindInstallPrompt } from "../pwa/installPrompt";

type AuthMode = "login" | "signup";

export type AuthPageOptions = {
  supabase?: SupabaseClient;
  onAuthenticated: (session: Session) => void | Promise<void>;
};

export function createAuthPage(root: HTMLDivElement, options: AuthPageOptions) {
  root.className = "auth-shell";
  root.innerHTML = `
    <main class="auth-view">
      <section class="auth-panel" aria-labelledby="auth-title">
        <div class="auth-brand">
          <p class="auth-kicker">Nahuin</p>
          <h1 id="auth-title">Enter the world</h1>
        </div>
        <div class="auth-tabs" role="tablist" aria-label="Auth mode">
          <button type="button" class="is-active" data-auth-mode="login">Log in</button>
          <button type="button" data-auth-mode="signup">Create account</button>
        </div>
        <form class="auth-form" data-auth-form>
          <label>
            <span>Email</span>
            <input type="email" name="email" autocomplete="email" required />
          </label>
          <label>
            <span>Password</span>
            <input type="password" name="password" autocomplete="current-password" minlength="6" required />
          </label>
          <button type="submit" data-auth-submit>Log in</button>
          <p class="auth-message" data-auth-message role="status"></p>
        </form>
        <div class="install-card" data-install-card hidden>
          <div>
            <p>Install Nahuin</p>
            <span data-install-status>Install Nahuin for a full-screen mobile experience.</span>
          </div>
          <button type="button" data-install-button>Install</button>
        </div>
      </section>
    </main>
  `;

  const form = requireEl<HTMLFormElement>(root, "[data-auth-form]");
  const submitButton = requireEl<HTMLButtonElement>(root, "[data-auth-submit]");
  const messageEl = requireEl<HTMLParagraphElement>(root, "[data-auth-message]");
  const modeButtons = [...root.querySelectorAll<HTMLButtonElement>("[data-auth-mode]")];
  const passwordInput = requireEl<HTMLInputElement>(root, "input[name='password']");

  let mode: AuthMode = "login";

  if (!options.supabase) {
    submitButton.disabled = true;
    setMessage(
      messageEl,
      "Set VITE_SUPABASE_URL and VITE_SUPABASE_ANON_KEY in client/.env.local.",
      "error"
    );
  }

  for (const button of modeButtons) {
    button.addEventListener("click", () => {
      const nextMode = button.dataset.authMode === "signup" ? "signup" : "login";
      mode = nextMode;
      updateMode(modeButtons, submitButton, passwordInput, mode);
      setMessage(messageEl, "", "neutral");
    });
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();

    if (!options.supabase) {
      return;
    }

    const formData = new FormData(form);
    const email = String(formData.get("email") ?? "").trim();
    const password = String(formData.get("password") ?? "");

    setLoading(form, submitButton, true, mode);
    setMessage(messageEl, "", "neutral");

    try {
      const result = mode === "login"
        ? await options.supabase.auth.signInWithPassword({ email, password })
        : await options.supabase.auth.signUp({ email, password });

      if (result.error) {
        throw result.error;
      }

      if (result.data.session) {
        await options.onAuthenticated(result.data.session);
        return;
      }

      setMessage(messageEl, "Check your email to confirm the account.", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Authentication failed";
      setMessage(messageEl, message, "error");
    } finally {
      setLoading(form, submitButton, false, mode);
    }
  });

  bindInstallPrompt(root);
}

function updateMode(
  buttons: HTMLButtonElement[],
  submitButton: HTMLButtonElement,
  passwordInput: HTMLInputElement,
  mode: AuthMode
) {
  for (const button of buttons) {
    button.classList.toggle("is-active", button.dataset.authMode === mode);
  }

  submitButton.textContent = mode === "login" ? "Log in" : "Create account";
  passwordInput.autocomplete = mode === "login" ? "current-password" : "new-password";
}

function setLoading(
  form: HTMLFormElement,
  submitButton: HTMLButtonElement,
  loading: boolean,
  mode: AuthMode
) {
  for (const element of form.elements) {
    if (element instanceof HTMLInputElement || element instanceof HTMLButtonElement) {
      element.disabled = loading;
    }
  }

  if (loading) {
    submitButton.textContent = mode === "login" ? "Logging in" : "Creating";
    return;
  }

  submitButton.textContent = mode === "login" ? "Log in" : "Create account";
}

function setMessage(
  element: HTMLElement,
  message: string,
  tone: "neutral" | "success" | "error"
) {
  element.textContent = message;
  element.dataset.tone = tone;
}

function requireEl<T extends HTMLElement>(root: HTMLElement, selector: string): T {
  const element = root.querySelector<T>(selector);
  if (!element) {
    throw new Error(`Missing element ${selector}`);
  }
  return element;
}
