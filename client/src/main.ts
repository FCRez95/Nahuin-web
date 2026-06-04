import "./styles.css";
import { NahuinWebClient } from "./game/NahuinWebClient";

const client = new NahuinWebClient();

client.start().catch((error: unknown) => {
  const message = error instanceof Error ? error.message : String(error);
  document.body.innerHTML = `<pre style="color:#fca5a5;padding:24px;white-space:pre-wrap">${message}</pre>`;
  console.error(error);
});
