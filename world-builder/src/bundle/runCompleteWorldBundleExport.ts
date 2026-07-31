import {
  createCompleteWorldBundle,
  type CompleteWorldBundleArtifact
} from "./completeWorldBundle";
import {
  downloadCompleteWorldBundle
} from "./downloadCompleteWorldBundle";
import type { WorldContentSource } from "./savedWorldContent";

export type CompleteWorldBundleExportDependencies = {
  createCompleteWorldBundle: typeof createCompleteWorldBundle;
  downloadCompleteWorldBundle: typeof downloadCompleteWorldBundle;
};

const defaultDependencies: CompleteWorldBundleExportDependencies = {
  createCompleteWorldBundle,
  downloadCompleteWorldBundle
};

export async function runCompleteWorldBundleExport(
  source: WorldContentSource,
  dependencies: CompleteWorldBundleExportDependencies = defaultDependencies
): Promise<CompleteWorldBundleArtifact> {
  const content = await source.loadAllContent();
  const artifact = await dependencies.createCompleteWorldBundle(content);
  dependencies.downloadCompleteWorldBundle(artifact);
  return artifact;
}
