import { Application, Container } from "pixi.js";

export type PixiGameApp = {
  app: Application;
  world: Container;
  tileLayer: Container;
  tutorialLayer: Container;
  objectLayer: Container;
  lootLayer: Container;
  entityLayer: Container;
  effectLayer: Container;
  destroy: () => void;
};

export async function createPixiGameApp(container: HTMLElement): Promise<PixiGameApp> {
  const app = new Application();
  await app.init({
    resizeTo: container,
    antialias: false,
    background: "#11161d",
    resolution: Math.min(window.devicePixelRatio || 1, 2),
    autoDensity: true
  });

  app.canvas.className = "game-canvas";
  container.append(app.canvas);

  const world = new Container();
  const tileLayer = new Container();
  const tutorialLayer = new Container();
  const objectLayer = new Container();
  const lootLayer = new Container();
  const entityLayer = new Container();
  const effectLayer = new Container();

  world.addChild(tileLayer, tutorialLayer, lootLayer, entityLayer, objectLayer, effectLayer);
  app.stage.addChild(world);

  return {
    app,
    world,
    tileLayer,
    tutorialLayer,
    objectLayer,
    lootLayer,
    entityLayer,
    effectLayer,
    destroy: () => {
      const canvas = app.canvas;
      canvas.remove();
      app.destroy();
    }
  };
}
