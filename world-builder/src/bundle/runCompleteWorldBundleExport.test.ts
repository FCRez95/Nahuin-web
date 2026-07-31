import { describe, expect, it, vi } from "vitest";
import type { WorldContentSource } from "./savedWorldContent";
import {
  runCompleteWorldBundleExport
} from "./runCompleteWorldBundleExport";

describe("runCompleteWorldBundleExport", () => {
  it("loads saved content before any workspace selection and then downloads", async () => {
    const content = { marker: "saved repository" };
    const source: WorldContentSource = {
      loadAllContent: vi.fn(async () => content as never)
    };
    const artifact = { filename: "nahuin-world-test.json" };
    const create = vi.fn(async (loaded: unknown) => {
      expect(loaded).toBe(content);
      return artifact as never;
    });
    const download = vi.fn();

    const result = await runCompleteWorldBundleExport(source, {
      createCompleteWorldBundle: create,
      downloadCompleteWorldBundle: download
    });

    expect(source.loadAllContent).toHaveBeenCalledOnce();
    expect(create).toHaveBeenCalledOnce();
    expect(download).toHaveBeenCalledOnce();
    expect(download).toHaveBeenCalledWith(artifact);
    expect(result).toBe(artifact);
  });

  it("never downloads after loading or construction fails", async () => {
    const download = vi.fn();
    const loadingSource: WorldContentSource = {
      loadAllContent: vi.fn(async () => {
        throw new Error("repository failed");
      })
    };

    await expect(
      runCompleteWorldBundleExport(loadingSource, {
        createCompleteWorldBundle: vi.fn(),
        downloadCompleteWorldBundle: download
      })
    ).rejects.toThrow("repository failed");
    expect(download).not.toHaveBeenCalled();

    const source: WorldContentSource = {
      loadAllContent: vi.fn(async () => ({}) as never)
    };
    await expect(
      runCompleteWorldBundleExport(source, {
        createCompleteWorldBundle: vi.fn(async () => {
          throw new Error("hashing failed");
        }),
        downloadCompleteWorldBundle: download
      })
    ).rejects.toThrow("hashing failed");
    expect(download).not.toHaveBeenCalled();
  });
});
