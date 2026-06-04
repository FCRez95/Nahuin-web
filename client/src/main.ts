import "./styles.css";
import {
  createNahuinSupabaseClient,
  readSupabaseConfig
} from "./auth/supabaseClient";
import { registerServiceWorker } from "./registerServiceWorker";
import { createAppRouter } from "./router/createAppRouter";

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

  createAppRouter({
    root,
    supabase
  }).start();
}

function requireRoot() {
  const element = document.querySelector<HTMLDivElement>("#app");
  if (!element) {
    throw new Error("Missing #app root");
  }
  return element;
}
