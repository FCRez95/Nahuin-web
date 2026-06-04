import { Container, Text } from "pixi.js";
import {
  DAMAGE_OFFSET_Y,
  FLOATING_TEXT_LIFETIME,
  TILE_SIZE
} from "../../game/constants";
import type { GameplayMap, Vec2 } from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";

type FloatingText = {
  container: Container;
  text: Text;
  elapsed: number;
};

export class FloatingTextController {
  private readonly floatingTexts: FloatingText[] = [];

  constructor(
    private readonly effectLayer: Container,
    private readonly map: GameplayMap
  ) {}

  show(position: Vec2, text: string, color: number) {
    const container = new Container();
    const label = new Text({
      text,
      style: {
        fill: color,
        fontSize: 16,
        fontWeight: "800",
        stroke: { color: "#111827", width: 4 }
      }
    });
    label.anchor.set(0.5);
    container.addChild(label);
    setDisplayPosition(container, this.map, {
      x: position.x,
      y: position.y + DAMAGE_OFFSET_Y
    });
    this.effectLayer.addChild(container);
    this.floatingTexts.push({ container, text: label, elapsed: 0 });
  }

  tick(deltaSeconds: number) {
    for (let index = this.floatingTexts.length - 1; index >= 0; index -= 1) {
      const floating = this.floatingTexts[index];
      floating.elapsed += deltaSeconds;
      floating.container.y -= TILE_SIZE * 0.9 * deltaSeconds;

      if (floating.elapsed > 0.35) {
        const fade = Math.min((floating.elapsed - 0.35) / (FLOATING_TEXT_LIFETIME - 0.35), 1);
        floating.text.alpha = 1 - fade;
      }

      if (floating.elapsed >= FLOATING_TEXT_LIFETIME) {
        floating.container.destroy({ children: true });
        this.floatingTexts.splice(index, 1);
      }
    }
  }

  destroy() {
    for (const floating of this.floatingTexts) {
      floating.container.destroy({ children: true });
    }
    this.floatingTexts.length = 0;
  }
}
