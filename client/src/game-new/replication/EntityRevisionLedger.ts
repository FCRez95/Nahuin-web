import type { WorldSnapshotMessage } from "../../shared/types";

export type EntityKind =
  | "self-player"
  | "public-player"
  | "monster"
  | "loot";
export type ForgettableEntityKind = Exclude<EntityKind, "self-player">;

export type SnapshotRevisionBaseline = {
  selfPlayer: Map<string, number>;
  publicPlayers: Map<string, number>;
  monsters: Map<string, number>;
  loot: Map<string, number>;
};

export class EntityRevisionLedger {
  private selfPlayer = new Map<string, number>();
  private publicPlayers = new Map<string, number>();
  private monsters = new Map<string, number>();
  private loot = new Map<string, number>();

  acceptUpsert(kind: EntityKind, id: string, revision: number) {
    return this.accept(kind, id, revision);
  }

  acceptRemoval(kind: EntityKind, id: string, revision: number) {
    return this.accept(kind, id, revision);
  }

  prepareSnapshot(
    snapshot: WorldSnapshotMessage["payload"]
  ): SnapshotRevisionBaseline {
    const zoneId = validId(snapshot.zoneId, "snapshot zone");
    const ownerId = validId(snapshot.player.playerId, "snapshot owner");
    if (snapshot.player.zoneId !== zoneId) {
      throw new Error("Invalid entity revision baseline: owner zone mismatch");
    }

    const baseline: SnapshotRevisionBaseline = {
      selfPlayer: new Map([
        [ownerId, validRevision(snapshot.player.revision, "snapshot owner")]
      ]),
      publicPlayers: new Map(),
      monsters: new Map(),
      loot: new Map()
    };
    for (const player of snapshot.players) {
      if (player.zoneId !== zoneId || player.playerId === ownerId) {
        throw new Error("Invalid entity revision baseline: public player scope");
      }
      insertSnapshotRevision(
        baseline.publicPlayers,
        player.playerId,
        player.revision,
        "public player"
      );
    }
    for (const monster of snapshot.monsters) {
      if (monster.zoneId !== zoneId) {
        throw new Error("Invalid entity revision baseline: monster scope");
      }
      insertSnapshotRevision(
        baseline.monsters,
        monster.monsterId,
        monster.revision,
        "monster"
      );
    }
    for (const container of snapshot.lootContainers) {
      if (container.zoneId !== zoneId) {
        throw new Error("Invalid entity revision baseline: loot scope");
      }
      insertSnapshotRevision(
        baseline.loot,
        container.containerId,
        container.revision,
        "loot"
      );
    }
    return baseline;
  }

  replaceSnapshot(baseline: SnapshotRevisionBaseline) {
    this.selfPlayer = new Map(baseline.selfPlayer);
    this.publicPlayers = new Map(baseline.publicPlayers);
    this.monsters = new Map(baseline.monsters);
    this.loot = new Map(baseline.loot);
  }

  clear() {
    this.selfPlayer.clear();
    this.publicPlayers.clear();
    this.monsters.clear();
    this.loot.clear();
  }

  forget(kind: ForgettableEntityKind, id: string) {
    return this.map(kind).delete(validId(id, `${kind} identifier`));
  }

  revision(kind: EntityKind, id: string) {
    return this.map(kind).get(id);
  }

  private accept(kind: EntityKind, id: string, revision: number) {
    const validEntityId = validId(id, `${kind} identifier`);
    const validEntityRevision = validRevision(revision, `${kind} revision`);
    const revisions = this.map(kind);
    const current = revisions.get(validEntityId);
    if (current !== undefined && validEntityRevision <= current) {
      return false;
    }
    revisions.set(validEntityId, validEntityRevision);
    return true;
  }

  private map(kind: EntityKind) {
    switch (kind) {
      case "self-player":
        return this.selfPlayer;
      case "public-player":
        return this.publicPlayers;
      case "monster":
        return this.monsters;
      case "loot":
        return this.loot;
    }
  }
}

function insertSnapshotRevision(
  revisions: Map<string, number>,
  id: string,
  revision: number,
  label: string
) {
  const validEntityId = validId(id, `${label} identifier`);
  if (revisions.has(validEntityId)) {
    throw new Error(`Invalid entity revision baseline: duplicate ${label}`);
  }
  revisions.set(validEntityId, validRevision(revision, `${label} revision`));
}

function validId(value: unknown, label: string) {
  if (
    typeof value !== "string" ||
    value.length === 0 ||
    value.trim() !== value
  ) {
    throw new Error(`Invalid entity revision: ${label}`);
  }
  return value;
}

function validRevision(value: unknown, label: string) {
  if (!Number.isSafeInteger(value) || (value as number) <= 0) {
    throw new Error(`Invalid entity revision: ${label}`);
  }
  return value as number;
}
