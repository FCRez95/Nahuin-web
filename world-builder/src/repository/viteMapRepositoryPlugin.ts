import type { IncomingMessage, ServerResponse } from "node:http";
import type { Plugin } from "vite";
import {
  FileMapRepository,
  isRepositoryZoneId
} from "./mapRepository";
import { FileContentRepository } from "./contentRepository";

const MAPS_ENDPOINT = "/__world-builder/maps";
const REGISTRY_ENDPOINT = "/__world-builder/registry";
const NPC_PLACEMENTS_ENDPOINT = "/__world-builder/npc-placements";
const MONSTER_LAIRS_ENDPOINT = "/__world-builder/monster-lairs";
const CONTENT_ENDPOINT = "/__world-builder/content";

export function mapRepositoryPlugin(
  mapDirectory: string,
  registryPath: string,
  npcPlacementsPath: string,
  monsterLairsPath: string
): Plugin {
  const repository = new FileMapRepository(mapDirectory);
  const contentRepository = new FileContentRepository(
    mapDirectory,
    registryPath,
    npcPlacementsPath,
    monsterLairsPath
  );
  return {
    name: "nahuin-world-builder-map-repository",
    configureServer(server) {
      server.middlewares.use(async (request, response, next) => {
        const pathname = new URL(
          request.url ?? "/",
          "http://127.0.0.1"
        ).pathname;
        if (pathname === MAPS_ENDPOINT) {
          if (request.method === "GET") {
            await handle(response, async () => ({
              maps: await repository.loadAll()
            }));
            return;
          }
          if (request.method === "PUT") {
            await handle(response, async () => {
              const body = await readJsonBody(request);
              if (
                typeof body !== "object" ||
                body === null ||
                !Array.isArray((body as Record<string, unknown>).maps)
              ) {
                throw new RequestError(
                  'Save request must contain a "maps" array.'
                );
              }
              return {
                maps: await repository.saveAll(
                  (body as { maps: unknown[] }).maps
                )
              };
            });
            return;
          }
          sendJson(response, 405, { error: "Method not allowed." });
          return;
        }

        if (pathname === REGISTRY_ENDPOINT) {
          if (request.method !== "GET") {
            sendJson(response, 405, { error: "Method not allowed." });
            return;
          }
          await handle(response, async () => ({
            registry: await contentRepository.loadRegistry()
          }));
          return;
        }

        if (pathname === NPC_PLACEMENTS_ENDPOINT) {
          if (request.method !== "GET") {
            sendJson(response, 405, { error: "Method not allowed." });
            return;
          }
          await handle(response, async () => ({
            npcPlacements: await contentRepository.loadNPCPlacements()
          }));
          return;
        }

        if (pathname === MONSTER_LAIRS_ENDPOINT) {
          if (request.method !== "GET") {
            sendJson(response, 405, { error: "Method not allowed." });
            return;
          }
          await handle(response, async () => ({
            monsterLairs: await contentRepository.loadMonsterLairs()
          }));
          return;
        }

        if (pathname === CONTENT_ENDPOINT) {
          if (request.method === "GET") {
            await handle(response, () => contentRepository.loadAllContent());
            return;
          }
          if (request.method !== "PUT") {
            sendJson(response, 405, { error: "Method not allowed." });
            return;
          }
          await handle(response, async () => {
            const body = await readJsonBody(request);
            if (
              typeof body !== "object" ||
              body === null ||
              !Array.isArray((body as Record<string, unknown>).maps)
            ) {
              throw new RequestError(
                'Save request must contain a "maps" array.'
              );
            }
            const record = body as Record<string, unknown>;
            return contentRepository.saveAllChanges(
              record.maps as unknown[],
              record.registry,
              record.npcPlacements,
              record.monsterLairs
            );
          });
          return;
        }

        const prefix = `${MAPS_ENDPOINT}/`;
        if (pathname.startsWith(prefix)) {
          if (request.method !== "GET") {
            sendJson(response, 405, { error: "Method not allowed." });
            return;
          }
          const zoneId = decodeURIComponent(pathname.slice(prefix.length));
          if (!isRepositoryZoneId(zoneId)) {
            sendJson(response, 404, {
              error: `Unknown World Builder repository map "${zoneId}".`
            });
            return;
          }
          await handle(response, async () => ({
            map: await repository.load(zoneId)
          }));
          return;
        }

        next();
      });
    }
  };
}

class RequestError extends Error {}

async function handle(
  response: ServerResponse,
  operation: () => Promise<unknown>
) {
  try {
    sendJson(response, 200, await operation());
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    sendJson(response, error instanceof RequestError ? 400 : 500, {
      error: message
    });
  }
}

async function readJsonBody(request: IncomingMessage): Promise<unknown> {
  const chunks: Buffer[] = [];
  for await (const chunk of request) {
    chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
  }
  const text = Buffer.concat(chunks).toString("utf8");
  try {
    return JSON.parse(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new RequestError(`Save request contains invalid JSON: ${message}`);
  }
}

function sendJson(
  response: ServerResponse,
  statusCode: number,
  body: unknown
) {
  response.statusCode = statusCode;
  response.setHeader("Content-Type", "application/json; charset=utf-8");
  response.setHeader("Cache-Control", "no-store");
  response.end(JSON.stringify(body));
}
