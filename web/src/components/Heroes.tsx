import { motion, useMotionValue, useTransform } from "framer-motion";
import type { CSSProperties } from "react";
import type { GameData, Hero } from "../types";
import { navigate } from "../router";
import { Chip, ItemChip, Portrait, cx } from "./ui";
import { HeroIndex } from "./HeroIndex";
import { roleForHero } from "../roles";

export function Heroes({
  data,
  slug,
  onAnalyze,
  onAddTeam,
  onBuilds,
}: {
  data: GameData;
  slug?: string;
  onAnalyze: (slug: string) => void;
  onAddTeam: (slug: string) => void;
  onBuilds: (slug: string) => void;
}) {
  const hero = (slug ? data.bySlug.get(slug) : data.heroes[0]) || data.heroes[0];
  return (
    <div className="heroes-console">
      <HeroIndex data={data} active={hero?.slug} onSelect={(s) => navigate(`hero/${s}`)} />
      {hero ? (
        <HeroDetail data={data} hero={hero} onAnalyze={onAnalyze} onAddTeam={onAddTeam} onBuilds={onBuilds} />
      ) : (
        <div className="dash-panel"><h2>Herói não encontrado</h2></div>
      )}
    </div>
  );
}

function HeroDetail({
  data,
  hero,
  onAnalyze,
  onAddTeam,
  onBuilds,
}: {
  data: GameData;
  hero: Hero;
  onAnalyze: (slug: string) => void;
  onAddTeam: (slug: string) => void;
  onBuilds: (slug: string) => void;
}) {
  const meta = data.meta[hero.slug];
  const wheelRole = roleForHero(hero);
  const builds = data.builds[hero.slug] || [];
  const mx = useMotionValue(0);
  const my = useMotionValue(0);
  const x = useTransform(mx, [-0.5, 0.5], [-9, 9]);
  const y = useTransform(my, [-0.5, 0.5], [-6, 6]);
  const rows = Object.entries(data.matchups[hero.slug] || {}).sort((a, b) => b[1].win - a[1].win);
  const good = rows.filter(([, s]) => s.win >= 50).slice(0, 5);
  const bad = rows.filter(([, s]) => s.win < 50).slice(-5).reverse();

  return (
    <div className="hero-page">
      <motion.section
        className="dash-panel hero-head-panel"
        style={{ "--accent": accent(hero) } as CSSProperties}
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: 1, y: 0 }}
        onMouseMove={(e) => {
          const r = e.currentTarget.getBoundingClientRect();
          mx.set((e.clientX - r.left) / r.width - 0.5);
          my.set((e.clientY - r.top) / r.height - 0.5);
        }}
        onMouseLeave={() => { mx.set(0); my.set(0); }}
      >
        <div className="hero-head-copy">
          <span className="kicker">HERÓI{meta?.complexity ? ` · COMPLEXIDADE ${meta.complexity}` : ""}</span>
          <h2>{hero.name}</h2>
          <p className="role">{hero.role}</p>
          <button className="wheel-badge" style={{ "--role": wheelRole.color } as CSSProperties} onClick={() => navigate("roles")}>
            <i /> {wheelRole.name}
          </button>
          <p className="playstyle">{hero.goodAt.join(", ")}. {hero.tip}</p>
          <div className="chips">
            {(meta?.stats || []).map((s) => <Chip key={s.label}>{s.label} {s.value}</Chip>)}
          </div>
          <div className="tags">{(meta?.tags || hero.tags).map((t) => <span className="tag" key={t}>{t}</span>)}</div>
          <div className="hero-role-bars">
            <div><span>frágil ↔ tanque</span><i><em style={{ width: `${wheelRole.body}%`, background: wheelRole.color }} /></i></div>
            <div><span>soul-hungry ↔ eficiente</span><i><em style={{ width: `${wheelRole.souls}%`, background: wheelRole.color }} /></i></div>
          </div>
          <div className="hero-actions">
            <button className="primary" onClick={() => onAnalyze(hero.slug)}>analisar lane</button>
            <button className="ghost" onClick={() => onAddTeam(hero.slug)}>adicionar ao time</button>
            <button className="ghost" onClick={() => onBuilds(hero.slug)}>ver builds</button>
          </div>
        </div>
        <div className="hero-head-art">
          <motion.img
            src={`/static/assets/heroes/${hero.slug}-render.webp`}
            alt={hero.name}
            style={{ x, y }}
            onError={(e) => { (e.currentTarget as HTMLImageElement).src = `/static/assets/heroes/${hero.slug}.webp`; }}
          />
        </div>
      </motion.section>

      <div className="hero-detail-grid">
        <section className="dash-panel span-2">
          <div className="panel-head"><h3>Habilidades</h3><span className="panel-sub">kit completo</span></div>
          <div className="abilities">
            {(meta?.abilities || []).map((ab) => (
              <div className="ability" key={ab.key}>
                {ab.icon ? <img className="ability-icon" src={ab.icon} alt="" loading="lazy" /> : <span className="ability-icon fallback">◆</span>}
                <div className="ability-body">
                  <div className="ability-name"><span className="ability-key">{ab.key}</span>{ab.name}</div>
                  <p className="ability-desc">{ab.desc}</p>
                </div>
              </div>
            ))}
          </div>
        </section>

        {meta?.popularItems && (
          <section className="dash-panel">
            <div className="panel-head"><h3>Itens populares</h3><span className="panel-sub">pick %</span></div>
            {([["early_game", "Early"], ["mid_game", "Mid"], ["late_game", "Late"]] as const).map(([key, label]) => {
              const list = meta.popularItems[key] || [];
              if (!list.length) return null;
              return (
                <div className="phase-row" key={key}>
                  <span className="phase-label">{label}</span>
                  <div className="phase-items">
                    {list.slice(0, 5).map((it) => (
                      <span className="pop-item" key={it.name} title={`${it.pick}% pick · ${it.win}% win`}>
                        {data.items.has(it.name) ? <ItemChip name={it.name} items={data.items} /> : <Chip>{it.name}</Chip>}
                        <em>{it.pick}%</em>
                      </span>
                    ))}
                  </div>
                </div>
              );
            })}
          </section>
        )}

        <section className="dash-panel">
          <div className="panel-head"><h3>Builds</h3><button className="link-btn" onClick={() => onBuilds(hero.slug)}>ver todas →</button></div>
          {builds.length ? (
            <>
              <div className="build-mini">
                <div className="build-mini-head"><strong>{builds[0].name}</strong><span>{builds[0].winrate}% win</span></div>
                <div className="chips">{flatten(builds[0], 5).map((name) => <ItemChip key={name} name={name} items={data.items} />)}</div>
              </div>
              <p className="panel-foot">{builds.length} builds sincronizadas da comunidade.</p>
            </>
          ) : <p className="muted">Sem builds sincronizadas para este herói.</p>}
        </section>

        <section className="dash-panel span-2">
          <div className="panel-head"><h3>Confrontos</h3><span className="panel-sub">winrate geral</span></div>
          <div className="vs-lists">
            <MatchList title="Ganha de" rows={good} data={data} />
            <MatchList title="Cuidado com" rows={bad} data={data} />
          </div>
        </section>

        <section className="dash-panel span-3">
          <div className="panel-head"><h3>Leitura rápida</h3></div>
          <ul className="dash-list">
            <li><b>Papel</b> — {wheelRole.name}: {wheelRole.blurb}</li>
            <li><b>Bom em</b> — {hero.goodAt.join(", ")}.</li>
            <li><b>Sofre com</b> — {hero.badAt.join(", ")}.</li>
            <li><b>Habilidade</b> — {hero.ability}</li>
            <li><b>Pico</b> — {hero.spike}</li>
            <li><b>Regra</b> — {hero.tip}</li>
          </ul>
        </section>
      </div>
    </div>
  );
}

function MatchList({ title, rows, data }: { title: string; rows: [string, { win: number; matches: number }][]; data: GameData }) {
  if (!rows.length) return null;
  return (
    <div className="vs-block">
      <h4>{title}</h4>
      <div className="chips">
        {rows.map(([slug, stat]) => {
          const h = data.bySlug.get(slug);
          if (!h) return null;
          return (
            <button className="hero-chip" key={slug} onClick={() => navigate(`hero/${slug}`)}>
              <Portrait hero={h} />
              <span>{h.name}</span>
              <em className={cx(stat.win >= 50 ? "good" : "bad")}>{stat.win.toFixed(0)}%</em>
            </button>
          );
        })}
      </div>
    </div>
  );
}

function flatten(build: { groups: { items: string[] }[] }, limit: number) {
  const out: string[] = [];
  for (const g of build.groups) for (const i of g.items) if (!out.includes(i) && out.length < limit) out.push(i);
  return out;
}

function accent(hero: Hero) {
  const map: Record<string, string> = {
    tank: "#7fa6c9", bruiser: "#c98f5a", carry: "#e8833a", assassin: "#d95d5d",
    support: "#62c08a", initiator: "#d8b45a", mage: "#a97fe0", sniper: "#58c7c7", disruptor: "#d97fb5",
  };
  return map[hero.archetype] || "#f2a94f";
}
