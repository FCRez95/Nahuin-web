import { Container, Texture } from "pixi.js";
import { describe, expect, it } from "vitest";
import type { GameplayMap, NPCSnapshot } from "../../shared/types";
import { NPCSceneController } from "./NPCSceneController";

describe("NPCSceneController placement identity", () => {
  it("renders and looks up multiple placements of one NPC definition independently", () => {
    const objectLayer = new Container();
    const controller = new NPCSceneController({
      objectLayer,
      gatewayCrystalTexture: Texture.WHITE,
      map: testMap
    });
    const first = npc("gateway_1", { x: 1, y: 1 });
    const second = npc("gateway_2", { x: 4, y: 4 });

    controller.replace([first, second]);

    expect([...controller.views().keys()]).toEqual(["gateway_1", "gateway_2"]);
    expect(controller.npc("gateway_1")?.snapshot).toEqual(first);
    expect(controller.npc("gateway_2")?.snapshot).toEqual(second);
    expect(controller.nearestByDefinition("gateway", { x: 3.9, y: 4 })?.snapshot)
      .toEqual(second);
    expect(objectLayer.children).toHaveLength(2);

    controller.destroy();
  });
});

const testMap: GameplayMap = {
  zoneId: "zone_1",
  width: 8,
  height: 8,
  originX: 0,
  originY: 0,
  tiles: []
};

function npc(placementId: string, position: { x: number; y: number }): NPCSnapshot {
  return {
    placementId,
    npcId: "gateway",
    name: "Gateway",
    zoneId: "zone_1",
    position,
    bodyRadius: 0.35,
    interactionDistance: 6,
    visualId: "rookguard_gateway_crystal"
  };
}
