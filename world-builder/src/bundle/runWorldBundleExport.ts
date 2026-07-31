import type { MapSource } from "../maps/mapSource";
import { collectWorldMaps } from "./collectWorldMaps";
import { downloadWorldBundle } from "./downloadWorldBundle";
import {
  createWorldBundle,
  type WorldBundleArtifact
} from "./worldBundle";

export type WorldBundleExportDependencies = {
  collectWorldMaps: typeof collectWorldMaps;
  createWorldBundle: typeof createWorldBundle;
  downloadWorldBundle: typeof downloadWorldBundle;
};

const defaultDependencies: WorldBundleExportDependencies = {
  collectWorldMaps,
  createWorldBundle,
  downloadWorldBundle
};

export async function runWorldBundleExport(
  source: MapSource,
  dependencies: WorldBundleExportDependencies = defaultDependencies
): Promise<WorldBundleArtifact> {
  const maps = await dependencies.collectWorldMaps(source);
  const artifact = await dependencies.createWorldBundle(maps);
  dependencies.downloadWorldBundle(artifact);
  return artifact;
}

export const runLegacyWorldBundleExport = runWorldBundleExport;
