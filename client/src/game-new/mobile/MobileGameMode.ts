import type { Vec2 } from "../../shared/types";

const GAME_VIEWPORT_CONTENT =
  "width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, viewport-fit=cover";

export type MobileGameModeController = {
  toGameViewportPoint: (clientX: number, clientY: number) => Vec2;
  destroy: () => void;
};

export type MobileGameModeOptions = {
  immersive?: boolean;
};

type LockableScreenOrientation = ScreenOrientation & {
  lock?: (orientation: "landscape") => Promise<void>;
};

export function activateMobileGameMode(
  root: HTMLElement,
  options: MobileGameModeOptions = {}
): MobileGameModeController {
  const viewport = document.querySelector<HTMLMetaElement>("meta[name='viewport']");
  const previousViewportContent = viewport?.getAttribute("content");
  const documentElement = document.documentElement;
  const immersive = options.immersive ?? true;
  let landscapeLocked = false;
  let fullscreenRoot: Element | undefined;
  let destroyed = false;

  if (immersive) {
    documentElement.classList.add("is-game-mode-active");
    document.body.classList.add("is-game-mode-active");
  }
  root.classList.add("is-mobile-game-mode");
  viewport?.setAttribute("content", GAME_VIEWPORT_CONTENT);

  const updateOrientationFallback = () => {
    if (destroyed) {
      return;
    }

    const useFallback = isTouchDevice() && window.innerHeight > window.innerWidth;
    root.classList.toggle("is-mobile-landscape-fallback", useFallback);
  };

  const scheduleOrientationUpdate = () => {
    if (destroyed) {
      return;
    }

    window.requestAnimationFrame(updateOrientationFallback);
  };

  const preventDefault = (event: Event) => {
    if (event.cancelable) {
      event.preventDefault();
    }
  };

  const preventRootDefault = (event: Event) => {
    if (event.target instanceof Node && root.contains(event.target)) {
      preventDefault(event);
    }
  };

  const preventMultiTouch = (event: TouchEvent) => {
    if (event.touches.length > 1 && !isGameUiTarget(event.target)) {
      preventDefault(event);
    }
  };

  const requestLandscapeLock = async (allowFullscreen: boolean) => {
    if (destroyed || !isTouchDevice()) {
      return;
    }

    const orientation = screen.orientation as LockableScreenOrientation | undefined;
    if (!orientation?.lock) {
      return;
    }

    try {
      await orientation.lock("landscape");
      if (destroyed) {
        orientation.unlock?.();
        return;
      }
      landscapeLocked = true;
      return;
    } catch {
      // Some mobile browsers require fullscreen before an orientation lock.
    }

    if (!allowFullscreen || !document.fullscreenEnabled || document.fullscreenElement) {
      return;
    }

    try {
      await root.requestFullscreen();
      fullscreenRoot = root;
      if (destroyed) {
        if (document.fullscreenElement === root) {
          void document.exitFullscreen().catch(() => {
            // The browser may already have left fullscreen.
          });
        }
        return;
      }
      await orientation.lock("landscape");
      if (destroyed) {
        orientation.unlock?.();
        return;
      }
      landscapeLocked = true;
    } catch {
      // iOS Safari does not allow locking arbitrary web content; CSS handles that fallback.
    }
  };

  const requestLandscapeLockFromInput = () => {
    void requestLandscapeLock(true);
  };

  updateOrientationFallback();
  void requestLandscapeLock(false);

  window.addEventListener("resize", scheduleOrientationUpdate);
  window.addEventListener("orientationchange", scheduleOrientationUpdate);
  window.visualViewport?.addEventListener("resize", scheduleOrientationUpdate);
  root.addEventListener("pointerdown", requestLandscapeLockFromInput, { once: true });
  if (immersive) {
    root.addEventListener("touchstart", preventMultiTouch, { passive: false });
    root.addEventListener("touchmove", preventMultiTouch, { passive: false });
    root.addEventListener("contextmenu", preventRootDefault, { capture: true });
    root.addEventListener("selectstart", preventRootDefault, { capture: true });
    root.addEventListener("dragstart", preventRootDefault, { capture: true });
    root.addEventListener("dblclick", preventRootDefault, { capture: true });
    document.addEventListener("gesturestart", preventDefault, { passive: false });
    document.addEventListener("gesturechange", preventDefault, { passive: false });
    document.addEventListener("gestureend", preventDefault, { passive: false });
  }

  return {
    toGameViewportPoint: (clientX: number, clientY: number) => {
      if (root.classList.contains("is-mobile-landscape-fallback")) {
        const viewportWidth = window.innerWidth;
        const viewportHeight = window.innerHeight;
        return {
          x: clamp(clientY, 0, viewportHeight),
          y: clamp(viewportWidth - clientX, 0, viewportWidth)
        };
      }

      const bounds = root.getBoundingClientRect();
      return {
        x: clamp(clientX - bounds.left, 0, root.clientWidth || window.innerWidth),
        y: clamp(clientY - bounds.top, 0, root.clientHeight || window.innerHeight)
      };
    },
    destroy: () => {
      destroyed = true;
      window.removeEventListener("resize", scheduleOrientationUpdate);
      window.removeEventListener("orientationchange", scheduleOrientationUpdate);
      window.visualViewport?.removeEventListener("resize", scheduleOrientationUpdate);
      root.removeEventListener("pointerdown", requestLandscapeLockFromInput);
      if (immersive) {
        root.removeEventListener("touchstart", preventMultiTouch);
        root.removeEventListener("touchmove", preventMultiTouch);
        root.removeEventListener("contextmenu", preventRootDefault, { capture: true });
        root.removeEventListener("selectstart", preventRootDefault, { capture: true });
        root.removeEventListener("dragstart", preventRootDefault, { capture: true });
        root.removeEventListener("dblclick", preventRootDefault, { capture: true });
        document.removeEventListener("gesturestart", preventDefault);
        document.removeEventListener("gesturechange", preventDefault);
        document.removeEventListener("gestureend", preventDefault);
      }
      root.classList.remove("is-mobile-game-mode", "is-mobile-landscape-fallback");
      if (immersive) {
        documentElement.classList.remove("is-game-mode-active");
        document.body.classList.remove("is-game-mode-active");
      }

      if (viewport) {
        if (previousViewportContent === null) {
          viewport.removeAttribute("content");
        } else {
          viewport.setAttribute("content", previousViewportContent ?? "");
        }
      }

      if (landscapeLocked) {
        screen.orientation?.unlock();
      }

      if (fullscreenRoot && document.fullscreenElement === fullscreenRoot) {
        void document.exitFullscreen().catch(() => {
          // The browser may already have left fullscreen.
        });
      }
    }
  };
}

function isTouchDevice() {
  return navigator.maxTouchPoints > 0 || window.matchMedia("(pointer: coarse)").matches;
}

function isGameUiTarget(target: EventTarget | null) {
  return target instanceof Element && Boolean(target.closest("[data-game-ui]"));
}

function clamp(value: number, min: number, max: number) {
  return Math.max(min, Math.min(value, max));
}
