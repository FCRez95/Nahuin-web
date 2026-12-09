import type { Session, SupabaseClient } from "@supabase/supabase-js";
import { createAuthPage } from "../auth/createAuthPage";
import { loadCurrentSession } from "../auth/supabaseClient";
import { markCharacterFirstLoginSeen } from "../characters/characterRepository";
import { createCharactersPage } from "../characters/createCharactersPage";
import { createGameClientPage } from "../game-new/createGameClientPage";

type AppRouterOptions = {
  root: HTMLDivElement;
  supabase?: SupabaseClient;
};

type RoutePath = "/" | "/auth" | "/characters" | "/game";

export type AppRouter = {
  start: () => void;
  navigate: (path: RoutePath, options?: { replace?: boolean }) => void;
};

export function createAppRouter(options: AppRouterOptions): AppRouter {
  let renderToken = 0;
  let routeCleanup: (() => void) | undefined;

  const navigate = (path: RoutePath, routeOptions: { replace?: boolean } = {}) => {
    if (window.location.pathname === path) {
      void renderCurrentRoute();
      return;
    }

    if (routeOptions.replace) {
      window.history.replaceState({}, "", path);
    } else {
      window.history.pushState({}, "", path);
    }

    void renderCurrentRoute();
  };

  const renderCurrentRoute = async () => {
    const token = renderToken + 1;
    renderToken = token;

    const session = await currentSession(options.supabase);
    if (token !== renderToken) {
      return;
    }

    switch (normalizePath(window.location.pathname)) {
      case "/":
        navigate(session ? "/characters" : "/auth", { replace: true });
        return;
      case "/auth":
        renderAuthRoute(session);
        return;
      case "/characters":
        renderCharactersRoute(session);
        return;
      case "/game":
        renderGameRoute(session);
        return;
      default:
        navigate("/", { replace: true });
    }
  };

  const renderAuthRoute = (session: Session | null) => {
    if (session) {
      navigate("/characters", { replace: true });
      return;
    }

    clearCurrentRoute();
    createAuthPage(options.root, {
      supabase: options.supabase,
      onAuthenticated: () => {
        navigate("/characters", { replace: true });
      }
    });
  };

  const renderCharactersRoute = (session: Session | null) => {
    if (!options.supabase || !session) {
      navigate("/auth", { replace: true });
      return;
    }

    clearCurrentRoute();
    routeCleanup = createCharactersPage(options.root, {
      supabase: options.supabase,
      session,
      onEnterWorld: (character) => {
        window.localStorage.setItem("nahuin.selectedCharacterId", character.id);
        window.localStorage.setItem(
          "nahuin.selectedCharacterIsFirstLogin",
          character.isFirstLogin ? "true" : "false"
        );
        navigate("/game");
      },
      onSignOut: async () => {
        window.localStorage.removeItem("nahuin.selectedCharacterId");
        window.localStorage.removeItem("nahuin.selectedCharacterIsFirstLogin");
        navigate("/auth", { replace: true });
      }
    });
  };

  const renderGameRoute = (session: Session | null) => {
    const supabase = options.supabase;
    if (!session || !supabase) {
      navigate("/auth", { replace: true });
      return;
    }

    clearCurrentRoute();
    const selectedCharacterId = window.localStorage.getItem("nahuin.selectedCharacterId");
    if (!selectedCharacterId) {
      navigate("/characters", { replace: true });
      return;
    }

    routeCleanup = createGameClientPage(options.root, {
      characterId: selectedCharacterId,
      accessToken: session.access_token,
      subscribeToAccessToken: (onChange) => {
        const { data: { subscription } } = supabase.auth.onAuthStateChange((event, nextSession) => {
          if (nextSession || event === "SIGNED_OUT" || event === "INITIAL_SESSION") {
            onChange(nextSession?.access_token);
          }
        });
        return () => subscription.unsubscribe();
      },
      getAccessToken: async () => (await currentSession(supabase))?.access_token,
      isFirstLogin: window.localStorage.getItem("nahuin.selectedCharacterIsFirstLogin") === "true",
      onFirstLoginSeen: async () => {
        await markCharacterFirstLoginSeen(supabase, selectedCharacterId);
        window.localStorage.setItem("nahuin.selectedCharacterIsFirstLogin", "false");
      },
      onBackToCharacters: () => {
        window.localStorage.removeItem("nahuin.selectedCharacterId");
        window.localStorage.removeItem("nahuin.selectedCharacterIsFirstLogin");
        navigate("/characters");
      }
    });
  };

  const start = () => {
    window.addEventListener("popstate", () => {
      void renderCurrentRoute();
    });

    void renderCurrentRoute();
  };

  return { start, navigate };

  function clearCurrentRoute() {
    const cleanup = routeCleanup;
    routeCleanup = undefined;
    try {
      cleanup?.();
    } catch (error) {
      console.error("Route cleanup failed", error);
    }
  }
}

async function currentSession(supabase: SupabaseClient | undefined) {
  if (!supabase) {
    return null;
  }

  return loadCurrentSession(supabase);
}

function normalizePath(pathname: string): RoutePath | "unknown" {
  switch (pathname) {
    case "/":
    case "/auth":
    case "/characters":
    case "/game":
      return pathname;
    default:
      return "unknown";
  }
}
