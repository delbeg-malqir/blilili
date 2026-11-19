async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(path, { headers: { Accept: "application/json" } });
  if (!res.ok) {
    let message = `falha em ${path}`;
    try {
      const body = await res.json();
      if (body?.error) message = body.error;
    } catch {
      /* ignore */
    }
    throw new Error(message);
  }
  return res.json() as Promise<T>;
}

export const api = {
  heroes: () => getJSON<{ version: string; patch: string; heroes: import("./types").Hero[] }>("/api/heroes"),
  items: () => getJSON<{ items: import("./types").Item[] }>("/api/items"),
  meta: () => getJSON<{ heroes: Record<string, import("./types").Meta> }>("/api/meta"),
  builds: () => getJSON<{ builds: Record<string, import("./types").Build[]> }>("/api/builds"),
  matchups: () =>
    getJSON<{ matchups: Record<string, Record<string, import("./types").MatchupStat>> }>("/api/matchups"),
  coach: (hero: string, vs: string) =>
    getJSON<import("./types").Advice>(`/api/coach?hero=${encodeURIComponent(hero)}&vs=${encodeURIComponent(vs)}`),
  team: (you: string[], vs: string[]) =>
    getJSON<import("./types").TeamAdvice>(
      `/api/team?you=${you.map(encodeURIComponent).join(",")}&vs=${vs.map(encodeURIComponent).join(",")}`,
    ),
};
