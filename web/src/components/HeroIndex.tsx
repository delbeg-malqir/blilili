import { useMemo, useState } from "react";
import type { GameData } from "../types";
import { Portrait } from "./ui";
import { roleForHero } from "../roles";

export function HeroIndex({
  data,
  active,
  onSelect,
  buildOnly = false,
}: {
  data: GameData;
  active?: string;
  onSelect: (slug: string) => void;
  buildOnly?: boolean;
}) {
  const [q, setQ] = useState("");
  const base = useMemo(
    () => (buildOnly ? data.heroes.filter((h) => (data.builds[h.slug] || []).length) : data.heroes),
    [data, buildOnly],
  );
  const list = useMemo(() => {
    const query = q.trim().toLowerCase();
    return query ? base.filter((h) => `${h.name} ${h.role} ${h.tags.join(" ")}`.toLowerCase().includes(query)) : base;
  }, [base, q]);

  return (
    <aside className="hero-index dash-panel">
      <div className="index-head">
        <span className="kicker">{buildOnly ? "COM BUILDS" : "ELENCO"}</span>
        <span className="index-count">{list.length}/{base.length}</span>
      </div>
      <input className="index-search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filtrar herói…" />
      <div className="index-list">
        {list.map((h) => {
          const role = roleForHero(h);
          return (
            <button key={h.slug} className={`index-row ${active === h.slug ? "on" : ""}`} onClick={() => onSelect(h.slug)}>
              <Portrait hero={h} />
              <span className="index-meta"><b>{h.name}</b><small>{h.role}</small></span>
              <span className="index-arch" style={{ color: role.color }}>{role.name}</span>
            </button>
          );
        })}
      </div>
    </aside>
  );
}
