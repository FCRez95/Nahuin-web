import { bindTouchJoystick } from "../../input/bindTouchJoystick";
import type { Vec2 } from "../../shared/types";

export class GameInput {
  private readonly keys = new Set<string>();
  private readonly joystickVector: Vec2 = { x: 0, y: 0 };
  private readonly removeJoystickHandlers?: () => void;

  constructor(root: HTMLElement) {
    const joystickEl = root.querySelector<HTMLDivElement>("[data-touch-joystick]");
    const joystickKnobEl = root.querySelector<HTMLDivElement>("[data-touch-joystick-knob]");
    if (joystickEl && joystickKnobEl) {
      this.removeJoystickHandlers = bindTouchJoystick(
        joystickEl,
        joystickKnobEl,
        this.joystickVector
      );
    }

    window.addEventListener("keydown", this.handleKeyDown);
    window.addEventListener("keyup", this.handleKeyUp);
  }

  destroy() {
    this.removeJoystickHandlers?.();
    window.removeEventListener("keydown", this.handleKeyDown);
    window.removeEventListener("keyup", this.handleKeyUp);
    this.keys.clear();
  }

  readMovement(): Vec2 {
    let x = 0;
    let y = 0;

    if (this.keys.has("arrowleft") || this.keys.has("a")) {
      x -= 1;
    }

    if (this.keys.has("arrowright") || this.keys.has("d")) {
      x += 1;
    }

    if (this.keys.has("arrowdown") || this.keys.has("s")) {
      y -= 1;
    }

    if (this.keys.has("arrowup") || this.keys.has("w")) {
      y += 1;
    }

    if (Math.hypot(this.joystickVector.x, this.joystickVector.y) > 0.02) {
      x += this.joystickVector.x;
      y += this.joystickVector.y;
    }

    if (x === 0 && y === 0) {
      return { x, y };
    }

    const length = Math.hypot(x, y);
    return {
      x: x / length,
      y: y / length
    };
  }

  private readonly handleKeyDown = (event: KeyboardEvent) => {
    this.keys.add(event.key.toLowerCase());
  };

  private readonly handleKeyUp = (event: KeyboardEvent) => {
    this.keys.delete(event.key.toLowerCase());
  };
}
