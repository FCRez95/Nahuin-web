import "./world-builder.css";
import { WorldBuilderApp } from "./app/WorldBuilderApp";

const root = document.querySelector<HTMLDivElement>("#app");
if (!root) {
  throw new Error("Nahuin World Builder requires an #app root element.");
}

const worldBuilder = new WorldBuilderApp(root);

worldBuilder.start().catch((error: unknown) => {
  const message = error instanceof Error ? error.message : String(error);
  root.innerHTML = `
    <main class="fatal-error">
      <p class="eyebrow">World Builder failed to start</p>
      <h1>The map browser could not be initialized.</h1>
      <p>${escapeHtml(message)}</p>
    </main>
  `;
  console.error(error);
});

function escapeHtml(value: string) {
  return value.replace(
    /[&<>"']/g,
    (character) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#039;"
      })[character] ?? character
  );
}
