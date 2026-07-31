import type { WorldBundleArtifact } from "./worldBundle";

export function downloadWorldBundle(artifact: WorldBundleArtifact) {
  const objectUrl = URL.createObjectURL(
    new Blob([artifact.json], { type: "application/json;charset=utf-8" })
  );
  const link = document.createElement("a");
  link.href = objectUrl;
  link.download = artifact.filename;
  link.hidden = true;

  try {
    document.body.append(link);
    link.click();
  } finally {
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 0);
  }
}

export const downloadLegacyWorldBundle = downloadWorldBundle;
