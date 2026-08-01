import { Container, Graphics, Sprite, Text, Texture } from "pixi.js";
import type { GameplayMap, NPCSnapshot, Vec2 } from "../../shared/types";
import { TILE_SIZE } from "../constants";
import { distance, setDisplayPosition } from "../map/coordinates";
import { actionNPCVisual } from "./actionNPCVisuals";
import { instructorVisual } from "./instructorVisuals";
import { merchantNPCVisual } from "./merchantNPCVisuals";
import { questGiverVisual } from "./questGiverVisuals";

const NPC_TAP_RADIUS = 0.65;
const GATEWAY_CRYSTAL_SCALE = 3;

export type NPCView = {
  container: Container;
  snapshot: NPCSnapshot;
};

export type NPCSceneControllerOptions = {
  objectLayer: Container;
  gatewayCrystalTexture: Texture;
  map: GameplayMap;
};

export class NPCSceneController {
  private readonly npcs = new Map<string, NPCView>();

  constructor(private readonly options: NPCSceneControllerOptions) {}

  replace(snapshots: NPCSnapshot[]) {
    this.destroyViews();
    for (const snapshot of snapshots) {
      const view = this.createView(snapshot);
      this.npcs.set(snapshot.placementId, view);
    }
  }

  findAt(position: Vec2) {
    let closest: NPCView | undefined;
    let closestDistance = Number.POSITIVE_INFINITY;
    for (const view of this.npcs.values()) {
      const candidateDistance = distance(position, view.snapshot.position);
      if (candidateDistance < NPC_TAP_RADIUS && candidateDistance < closestDistance) {
        closest = view;
        closestDistance = candidateDistance;
      }
    }
    return closest;
  }

  npc(placementId: string) {
    return this.npcs.get(placementId);
  }

  nearestByDefinition(npcId: string, position: Vec2) {
    let nearest: NPCView | undefined;
    let nearestDistance = Number.POSITIVE_INFINITY;
    for (const view of this.npcs.values()) {
      if (view.snapshot.npcId !== npcId) {
        continue;
      }
      const candidateDistance = distance(position, view.snapshot.position);
      if (
        candidateDistance < nearestDistance ||
        (candidateDistance === nearestDistance &&
          view.snapshot.placementId < (nearest?.snapshot.placementId ?? ""))
      ) {
        nearest = view;
        nearestDistance = candidateDistance;
      }
    }
    return nearest;
  }

  views() {
    return this.npcs;
  }

  destroy() {
    this.destroyViews();
  }

  private createView(snapshot: NPCSnapshot): NPCView {
    const container = new Container();
    if (snapshot.visualId === "rookguard_gateway_crystal") {
      const sprite = new Sprite(this.options.gatewayCrystalTexture);
      sprite.anchor.set(0.5, 0.62);
      sprite.width = TILE_SIZE * GATEWAY_CRYSTAL_SCALE;
      sprite.height = TILE_SIZE * GATEWAY_CRYSTAL_SCALE;
      container.addChild(sprite);
    } else if (snapshot.visualId === "rookguard_crys") {
      const radius = TILE_SIZE * snapshot.bodyRadius;
      const body = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: 0xd6a84b })
        .stroke({ color: 0x4a2c12, width: 3 });
      const label = new Text({
        text: "Crys",
        style: {
          fill: "#fde68a",
          fontSize: 13,
          fontWeight: "800",
          stroke: { color: "#4a2c12", width: 3 }
        }
      });
      label.anchor.set(0.5, 1);
      label.y = -radius - 5;
      container.addChild(body, label);
    } else if (actionNPCVisual(snapshot.visualId)) {
      const visual = actionNPCVisual(snapshot.visualId)!;
      const radius = TILE_SIZE * snapshot.bodyRadius;
      const body = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: visual.fill })
        .stroke({ color: visual.outline, width: 3 });
      const label = new Text({
        text: visual.label,
        style: {
          fill: visual.text,
          fontSize: 12,
          fontWeight: "800",
          stroke: { color: visual.outline, width: 3 }
        }
      });
      label.anchor.set(0.5, 1);
      label.y = -radius - 5;
      container.addChild(body, label);
    } else if (merchantNPCVisual(snapshot.visualId)) {
      const visual = merchantNPCVisual(snapshot.visualId)!;
      const radius = TILE_SIZE * snapshot.bodyRadius;
      const body = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: visual.fill })
        .stroke({ color: visual.outline, width: 3 });
      const label = new Text({
        text: visual.label,
        style: {
          fill: visual.text,
          fontSize: 12,
          fontWeight: "800",
          stroke: { color: visual.outline, width: 3 }
        }
      });
      label.anchor.set(0.5, 1);
      label.y = -radius - 5;
      container.addChild(body, label);
    } else if (instructorVisual(snapshot.visualId)) {
      const visual = instructorVisual(snapshot.visualId)!;
      const radius = TILE_SIZE * snapshot.bodyRadius;
      const body = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: visual.fill })
        .stroke({ color: visual.outline, width: 3 });
      const label = new Text({
        text: visual.label,
        style: {
          fill: visual.text,
          fontSize: 12,
          fontWeight: "800",
          stroke: { color: visual.outline, width: 3 }
        }
      });
      label.anchor.set(0.5, 1);
      label.y = -radius - 5;
      container.addChild(body, label);
    } else if (questGiverVisual(snapshot.visualId)) {
      const visual = questGiverVisual(snapshot.visualId)!;
      const radius = TILE_SIZE * snapshot.bodyRadius;
      const body = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: visual.fill })
        .stroke({ color: visual.outline, width: 3 });
      const label = new Text({
        text: visual.label,
        style: {
          fill: visual.text,
          fontSize: 12,
          fontWeight: "800",
          stroke: { color: visual.outline, width: 3 }
        }
      });
      label.anchor.set(0.5, 1);
      label.y = -radius - 5;
      container.addChild(body, label);
    } else {
      if (import.meta.env.DEV) {
        console.warn(
          `Unsupported NPC visual '${snapshot.visualId}' for placement '${snapshot.placementId}'`
        );
      }
      const radius = TILE_SIZE * 0.34;
      const fallback = new Graphics()
        .circle(0, 0, radius)
        .fill({ color: 0xff2bd6, alpha: 0.9 })
        .stroke({ color: 0xffffff, width: 3 })
        .moveTo(-radius * 0.55, -radius * 0.55)
        .lineTo(radius * 0.55, radius * 0.55)
        .moveTo(radius * 0.55, -radius * 0.55)
        .lineTo(-radius * 0.55, radius * 0.55)
        .stroke({ color: 0x24001f, width: 4 });
      container.addChild(fallback);
    }
    setDisplayPosition(container, this.options.map, snapshot.position);
    this.options.objectLayer.addChild(container);
    return { container, snapshot };
  }

  private destroyViews() {
    for (const view of this.npcs.values()) {
      view.container.destroy({ children: true });
    }
    this.npcs.clear();
  }
}
