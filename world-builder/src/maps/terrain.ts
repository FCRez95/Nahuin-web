import type { TerrainTileId } from "./types";

export type TerrainDefinition = {
  tileId: TerrainTileId;
  displayName: string;
  texturePath: string;
  defaultWalkable: boolean;
  previewColor: number;
};

export const TERRAIN_DEFINITIONS: readonly TerrainDefinition[] = [
  {
    tileId: "dirt",
    displayName: "Dirt",
    texturePath: "/assets/terrain/dirt.png",
    defaultWalkable: true,
    previewColor: 0x8b6848
  },
  {
    tileId: "grass",
    displayName: "Grass",
    texturePath: "/assets/terrain/grass.png",
    defaultWalkable: true,
    previewColor: 0x668b52
  },
  {
    tileId: "sand",
    displayName: "Sand",
    texturePath: "/assets/terrain/sand.png",
    defaultWalkable: true,
    previewColor: 0xc6a768
  },
  {
    tileId: "stone",
    displayName: "Stone",
    texturePath: "/assets/terrain/stone.png",
    defaultWalkable: false,
    previewColor: 0x747b78
  },
  {
    tileId: "water",
    displayName: "Water",
    texturePath: "/assets/terrain/water.png",
    defaultWalkable: false,
    previewColor: 0x3e7185
  }
];

const TERRAIN_DEFINITION_BY_ID = Object.fromEntries(
  TERRAIN_DEFINITIONS.map((definition) => [definition.tileId, definition])
) as Record<TerrainTileId, TerrainDefinition>;

export const ERASE_MATERIAL = "erase" as const;
export type PaintMaterial = TerrainTileId | typeof ERASE_MATERIAL;
export type EditTool = "brush" | "area";

export function getTerrainDefinition(tileId: TerrainTileId) {
  return TERRAIN_DEFINITION_BY_ID[tileId];
}
