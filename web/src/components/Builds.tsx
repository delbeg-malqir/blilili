import { useMemo } from "react";
import type { GameData } from "../types";
import { navigate } from "../router";
import { ItemChip, Portrait, useToast } from "./ui";
import { HeroIndex } from "./HeroIndex";

const nf = new Intl.NumberFormat("pt-BR");

function prettyGroup(name: string) {
  const clean = name.replace(/^[#\s]+/, "").replace(/_/g, " ").replace(/\s+/g, " ").trim();
  return clean.length > 28 ? clean.slice(0, 27) + "…" : clean || "geral";
}

export function Builds({
  data,
  slug,
  onUse,
}: {
  data: GameData;
  slug?: string;
  onUse: (slug: string) => void;
}) {
  const heroesWithBuilds = useMemo(() => data.heroes.filter((h) => (data.builds[h.slug] || []).length), [data]);
  const fallback = heroesWithBuilds[0]?.slug || data.heroes[0]?.slug;
  const active = (slug && data.bySlug.get(slug)) || (fallback ? data.bySlug.get(fallback) : null);
  const toast = useToast();

  if (!active) return <div className="dash-panel"><h2>Sem builds</h2></div>;
  const builds = data.builds[active.slug] || [];

  return (
    <div className="builds-console">
      <HeroIndex data={data} active={active.slug} buildOnly onSelect={(s) => navigate(`builds/${s}`)} />
      <div className="builds-page">
        <section className="dash-panel builds-head-panel">
          <Portrait hero={active} eager />
          <div className="builds-head-copy">
            <span className="kicker">BUILDS DA COMUNIDADE</span>
            <h2>{active.name}</h2>
            <p>{active.role} · {builds.length} builds sincronizadas</p>
          </div>
          <button
            className="primary builds-use"
            onClick={() => {
              onUse(active.slug);
              toast(`Build de ${active.name} carregada no coach`);
            }}
          >
            usar no coach
          </button>
        </section>

        <div className="build-list-console">
          {builds.map((b, idx) => (
            <article className="dash-panel build-item" key={b.id}>
              <header className="build-item-head">
                <span className="build-rank">#{idx + 1}</span>
                <div>
                  <h3>{b.name}</h3>
                  <p className="build-sub">{b.winrate}% win · {nf.format(b.matches)} partidas · {nf.format(b.players)} jogadores</p>
                </div>
                <button
                  className="mini"
                  onClick={() => {
                    onUse(active.slug);
                    toast(`Build de ${active.name} carregada no coach`);
                  }}
                >
                  usar no coach
                </button>
              </header>
              <div className="build-groups">
                {b.groups.map((g) => (
                  <div className="build-group" key={g.name}>
                    <span className="build-group-name" title={g.name}>{prettyGroup(g.name)}</span>
                    <div className="chips">{g.items.map((name) => <ItemChip key={name} name={name} items={data.items} />)}</div>
                  </div>
                ))}
              </div>
              <footer className="build-foot">
                <span className="build-date">atualizada {b.updated || "—"}</span>
              </footer>
            </article>
          ))}
          {!builds.length && <div className="dash-panel"><p className="muted">Sem builds para esse herói.</p></div>}
        </div>
      </div>
    </div>
  );
}
