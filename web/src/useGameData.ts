import { useEffect, useState } from "react";
import { api } from "./api";
import type { GameData } from "./types";

export function useGameData() {
  const [data, setData] = useState<GameData | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    Promise.all([api.heroes(), api.items(), api.meta(), api.builds(), api.matchups()])
      .then(([heroes, items, meta, builds, matchups]) => {
        if (!alive) return;
        setData({
          heroes: heroes.heroes,
          bySlug: new Map(heroes.heroes.map((h) => [h.slug, h])),
          items: new Map(items.items.map((i) => [i.name, i])),
          itemList: items.items,
          meta: meta.heroes,
          builds: builds.builds,
          matchups: matchups.matchups,
          version: heroes.version,
          patch: heroes.patch,
        });
      })
      .catch((err: Error) => alive && setError(err.message));
    return () => {
      alive = false;
    };
  }, []);

  return { data, error };
}
