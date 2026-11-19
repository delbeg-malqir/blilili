import { useEffect, useState } from "react";

export type Route =
  | { view: "coach" }
  | { view: "heroes" }
  | { view: "roles" }
  | { view: "hero"; slug: string }
  | { view: "builds"; slug?: string }
  | { view: "shop" };

function parse(hash: string): Route {
  const clean = hash.replace(/^#\/?/, "");
  const parts = clean.split("/").filter(Boolean);
  if (parts[0] === "hero" && parts[1]) return { view: "hero", slug: decodeURIComponent(parts[1]) };
  if (parts[0] === "heroes") return { view: "heroes" };
  if (parts[0] === "roles") return { view: "roles" };
  if (parts[0] === "builds") return { view: "builds", slug: parts[1] ? decodeURIComponent(parts[1]) : undefined };
  if (parts[0] === "shop") return { view: "shop" };
  return { view: "coach" };
}

export function navigate(path: string) {
  const next = path.startsWith("#") ? path : `#/${path.replace(/^\//, "")}`;
  if (location.hash === next) return;
  location.hash = next;
}

export function useRoute(): Route {
  const [route, setRoute] = useState<Route>(() => parse(location.hash));
  useEffect(() => {
    const onChange = () => setRoute(parse(location.hash));
    window.addEventListener("hashchange", onChange);
    return () => window.removeEventListener("hashchange", onChange);
  }, []);
  return route;
}
