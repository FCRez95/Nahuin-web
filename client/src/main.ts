import "./styles.css";
import { createAuthPage } from "./auth/createAuthPage";
import {
  createNahuinSupabaseClient,
  loadCurrentSession,
  readSupabaseConfig
} from "./auth/supabaseClient";
import { NahuinWebClient } from "./game/NahuinWebClient";
import { registerServiceWorker } from "./registerServiceWorker";

const root = requireRoot();
registerServiceWorker();

startApp().catch((error: unknown) => {
  const message = error instanceof Error ? error.message : String(error);
  document.body.innerHTML = `<pre style="color:#fca5a5;padding:24px;white-space:pre-wrap">${message}</pre>`;
  console.error(error);
});

async function startApp() {
  const supabaseConfig = readSupabaseConfig();
  const supabase = supabaseConfig
    ? createNahuinSupabaseClient(supabaseConfig)
    : undefined;

  if (supabase) {
    const session = await loadCurrentSession(supabase);
    if (session) {
      await startGame();
      return;
    }
  }

  createAuthPage(root, {
    supabase,
    onAuthenticated: async () => {
      await startGame();
    }
  });
}

async function startGame() {
  root.replaceChildren();
  root.className = "";

  const client = new NahuinWebClient();
  await client.start();
}

function requireRoot() {
  const element = document.querySelector<HTMLDivElement>("#app");
  if (!element) {
    throw new Error("Missing #app root");
  }
  return element;
}
