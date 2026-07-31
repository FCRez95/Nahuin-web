import { describe, expect, it } from "vitest";
import { bundleExportAvailability } from "./exportAvailability";

describe("bundle export availability", () => {
  it("allows both exports for a clean idle repository", () => {
    expect(
      bundleExportAvailability(
        {
          maps: false,
          registry: false,
          npcPlacements: false,
          monsterLairs: false
        },
        false
      )
    ).toEqual({ complete: true, legacy: true });
  });

  it.each([
    "registry",
    "npcPlacements",
    "monsterLairs"
  ] as const)(
    "blocks complete export but preserves legacy export for dirty %s content",
    (key) => {
      const dirty = {
        maps: false,
        registry: false,
        npcPlacements: false,
        monsterLairs: false
      };
      dirty[key] = true;

      expect(bundleExportAvailability(dirty, false)).toEqual({
        complete: false,
        legacy: true
      });
    }
  );

  it("blocks both exports for dirty maps or any busy operation", () => {
    expect(
      bundleExportAvailability(
        {
          maps: true,
          registry: false,
          npcPlacements: false,
          monsterLairs: false
        },
        false
      )
    ).toEqual({ complete: false, legacy: false });
    expect(
      bundleExportAvailability(
        {
          maps: false,
          registry: false,
          npcPlacements: false,
          monsterLairs: false
        },
        true
      )
    ).toEqual({ complete: false, legacy: false });
  });
});
