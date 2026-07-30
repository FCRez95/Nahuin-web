import embeddedRegistry from "./data/registry.json";
import type { ContentRegistryV1 } from "./types";
import { validateAndCanonicalizeContentRegistry } from "./validateRegistry";

const REGISTRY_ENDPOINT = "/__world-builder/registry";

export type RegistrySource = {
  loadRegistry(): Promise<ContentRegistryV1>;
};

export class DevelopmentRegistrySource implements RegistrySource {
  async loadRegistry() {
    const response = await requestJson<{ registry: unknown }>(
      REGISTRY_ENDPOINT
    );
    return validateAndCanonicalizeContentRegistry(response.registry);
  }
}

export class EmbeddedRegistrySource implements RegistrySource {
  async loadRegistry() {
    return validateAndCanonicalizeContentRegistry(embeddedRegistry);
  }
}

async function requestJson<T>(input: string): Promise<T> {
  const response = await fetch(input, { cache: "no-store" });
  const body = (await response.json().catch(() => undefined)) as
    | { error?: unknown }
    | undefined;
  if (!response.ok) {
    const detail =
      typeof body?.error === "string"
        ? body.error
        : `${response.status} ${response.statusText}`;
    throw new Error(`Registry repository request failed: ${detail}`);
  }
  return body as T;
}
