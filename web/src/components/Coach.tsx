import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import type { CSSProperties } from "react";
import { api } from "../api";
import { navigate } from "../router";
import type { Advice, Build, GameData, Hero, TeamAdvice } from "../types";
import {
  HeroGridModal,
  ItemChip,
  ItemIcon,
  ScoreRing,
  Skeleton,
  Verdict,
  cx,
} from "./ui";

const nf = new Intl.NumberFormat("pt-BR");
const fmt = (n: number) => nf.format(n || 0);

export interface CoachSeed {
  mode?: "lane" | "team";
  you?: string;
  enemy?: string;
  addYou?: string;
  addEnemy?: string;
}

interface SavedCoach {
  mode?: "lane" | "team";
  you?: string;
  enemy?: string;
  teamYou?: string[];
  teamEnemy?: string[];
}

type Picker = "you" | "enemy" | "teamYou" | "teamEnemy" | null;

function loadSaved(): SavedCoach {
  try {
    return JSON.parse(sessionStorage.getItem("dc-coach") || "{}") as SavedCoach;
  } catch {
    return {};
  }
}

export function Coach({
  data,
  seed,
  onSeedConsumed,
}: {
  data: GameData;
  seed: CoachSeed | null;
  onSeedConsumed: () => void;
}) {
  const saved = loadSaved();
  const [mode, setMode] = useState<"lane" | "team">(saved.mode === "team" ? "team" : "lane");
  const [you, setYou] = useState<Hero | null>(saved.you ? data.bySlug.get(saved.you) || null : null);
  const [enemy, setEnemy] = useState<Hero | null>(saved.enemy ? data.bySlug.get(saved.enemy) || null : null);
  const [teamYou, setTeamYou] = useState<Hero[]>(
    (saved.teamYou || []).map((slug) => data.bySlug.get(slug)).filter((h): h is Hero => !!h).slice(0, 6),
  );
  const [teamEnemy, setTeamEnemy] = useState<Hero[]>(
    (saved.teamEnemy || []).map((slug) => data.bySlug.get(slug)).filter((h): h is Hero => !!h).slice(0, 6),
  );
  const [advice, setAdvice] = useState<Advice | null>(null);
  const [teamAdvice, setTeamAdvice] = useState<TeamAdvice | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [picker, setPicker] = useState<Picker>(null);

  useEffect(() => {
    try {
      sessionStorage.setItem("dc-coach", JSON.stringify({
        mode,
        you: you?.slug,
        enemy: enemy?.slug,
        teamYou: teamYou.map((h) => h.slug),
        teamEnemy: teamEnemy.map((h) => h.slug),
      }));
    } catch {
      /* ignore */
    }
  }, [mode, you, enemy, teamYou, teamEnemy]);

  useEffect(() => {
    if (!seed) return;
    if (seed.mode) setMode(seed.mode);
    if (seed.you) setYou(data.bySlug.get(seed.you) || null);
    if (seed.enemy) setEnemy(data.bySlug.get(seed.enemy) || null);
    if (seed.addYou) {
      const h = data.bySlug.get(seed.addYou);
      if (h) setTeamYou((prev) => (prev.some((x) => x.slug === h.slug) || prev.length >= 6 ? prev : [...prev, h]));
    }
    if (seed.addEnemy) {
      const h = data.bySlug.get(seed.addEnemy);
      if (h) setTeamEnemy((prev) => (prev.some((x) => x.slug === h.slug) || prev.length >= 6 ? prev : [...prev, h]));
    }
    onSeedConsumed();
  }, [seed, data, onSeedConsumed]);

  useEffect(() => {
    if (!you || !enemy) {
      setAdvice(null);
      return;
    }
    let alive = true;
    setLoading(true);
    setError(null);
    api
      .coach(you.slug, enemy.slug)
      .then((a) => alive && setAdvice(a))
      .catch((e: Error) => alive && setError(e.message))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [you, enemy]);

  useEffect(() => {
    if (!teamYou.length || !teamEnemy.length) {
      setTeamAdvice(null);
      return;
    }
    let alive = true;
    setLoading(true);
    setError(null);
    api
      .team(
        teamYou.map((h) => h.slug),
        teamEnemy.map((h) => h.slug),
      )
      .then((a) => alive && setTeamAdvice(a))
      .catch((e: Error) => alive && setError(e.message))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [teamYou, teamEnemy]);

  const randomLane = () => {
    const pool = [...data.heroes].sort(() => Math.random() - 0.5);
    setMode("lane");
    setYou(pool[0]);
    setEnemy(pool[1]);
  };

  const randomTeam = () => {
    const pool = [...data.heroes].sort(() => Math.random() - 0.5);
    setMode("team");
    setTeamYou(pool.slice(0, 6));
    setTeamEnemy(pool.slice(6, 12));
  };

  const pickerList = picker === "teamYou" ? teamYou : picker === "teamEnemy" ? teamEnemy : [];
  const modalTitle =
    picker === "you" ? "SEU HERÓI" : picker === "enemy" ? "INIMIGO DA LANE" : picker === "teamYou" ? "SEU TIME" : "TIME INIMIGO";
  const modalSubtitle =
    picker === "you" || picker === "enemy"
      ? "escolha o herói do confronto"
      : `escolha um herói (${pickerList.length}/6)`;

  const addTeam = (side: "teamYou" | "teamEnemy", h: Hero) => {
    const setter = side === "teamYou" ? setTeamYou : setTeamEnemy;
    setter((prev) => (prev.length >= 6 || prev.some((x) => x.slug === h.slug) ? prev : [...prev, h]));
  };

  return (
    <div className="console-coach">
      <div className="coach-command">
        <div className="seg">
          {(["lane", "team"] as const).map((m) => (
            <button key={m} className={cx(mode === m && "on")} onClick={() => setMode(m)}>
              {m === "lane" ? "LANE" : "TIME"}
            </button>
          ))}
        </div>

        {mode === "lane" ? (
          <div className="duel-pick">
            <HeroSlot hero={you} label="VOCÊ" onClick={() => setPicker("you")} />
            <button
              className="swap-btn"
              title="Inverter"
              onClick={() => {
                setYou(enemy);
                setEnemy(you);
              }}
            >
              ⇄
            </button>
            <HeroSlot hero={enemy} label="INIMIGO" onClick={() => setPicker("enemy")} />
          </div>
        ) : (
          <div className="team-pick">
            <TeamStrip
              label="SEU TIME"
              heroes={teamYou}
              onClick={() => setPicker("teamYou")}
              onRemove={(slug) => setTeamYou((prev) => prev.filter((h) => h.slug !== slug))}
              onClear={() => setTeamYou([])}
            />
            <span className="vs-mini">VS</span>
            <TeamStrip
              label="TIME INIMIGO"
              heroes={teamEnemy}
              onClick={() => setPicker("teamEnemy")}
              onRemove={(slug) => setTeamEnemy((prev) => prev.filter((h) => h.slug !== slug))}
              onClear={() => setTeamEnemy([])}
            />
          </div>
        )}

        <button className="ghost small command-random" onClick={mode === "lane" ? randomLane : randomTeam}>
          aleatório
        </button>
      </div>

      <HeroGridModal
        open={picker !== null}
        title={modalTitle}
        subtitle={modalSubtitle}
        heroes={data.heroes}
        taken={picker === "teamYou" || picker === "teamEnemy" ? new Set(pickerList.map((h) => h.slug)) : new Set()}
        onPick={(h) => {
          if (picker === "you") setYou(h);
          else if (picker === "enemy") setEnemy(h);
          else if (picker === "teamYou" || picker === "teamEnemy") addTeam(picker, h);
          setPicker(null);
        }}
        onClose={() => setPicker(null)}
      />

      <div className="result-area">
        {error && <div className="error-box">{error}</div>}
        {mode === "lane" ? (
          <LaneResult
            data={data}
            you={you}
            enemy={enemy}
            advice={advice}
            loading={loading}
            onOpenBuilds={(slug) => window.dispatchEvent(new CustomEvent("open-builds", { detail: slug }))}
          />
        ) : (
          <TeamResult data={data} advice={teamAdvice} loading={loading} teamYou={teamYou} teamEnemy={teamEnemy} onRandom={randomTeam} />
        )}
      </div>
    </div>
  );
}

function HeroSlot({ hero, label, onClick }: { hero: Hero | null; label: string; onClick: () => void }) {
  return (
    <button className={cx("hero-slot", hero && "filled")} style={hero ? ({ "--accent": accent(hero) } as CSSProperties) : undefined} onClick={onClick}>
      <span className="slot-kicker">{label}</span>
      {hero ? (
        <>
          <img src={`/static/assets/heroes/${hero.slug}.webp`} alt="" />
          <span className="slot-meta">
            <b>{hero.name}</b>
            <small>{hero.role}</small>
          </span>
          <span className="slot-edit">trocar</span>
        </>
      ) : (
        <span className="slot-empty">
          <b>escolher herói</b>
          <small>clique para abrir o elenco</small>
        </span>
      )}
    </button>
  );
}

function TeamStrip({
  label,
  heroes,
  onClick,
  onRemove,
  onClear,
}: {
  label: string;
  heroes: Hero[];
  onClick: () => void;
  onRemove: (slug: string) => void;
  onClear: () => void;
}) {
  return (
    <div className="team-strip">
      <div className="strip-head">
        <span className="kicker">{label}</span>
        <span className="strip-count">{heroes.length}/6</span>
        <button className="strip-clear" onClick={onClear}>limpar</button>
      </div>
      <div className="strip-portraits">
        {heroes.map((h) => (
          <span className="strip-hero" key={h.slug} title={h.name}>
            <img src={`/static/assets/heroes/${h.slug}.webp`} alt="" />
            <button onClick={() => onRemove(h.slug)} aria-label={`Remover ${h.name}`}>×</button>
          </span>
        ))}
        {Array.from({ length: Math.max(0, 6 - heroes.length) }).map((_, i) => (
          <button key={i} className="strip-add" onClick={onClick}>+</button>
        ))}
      </div>
    </div>
  );
}

function LaneResult({
  data,
  you,
  enemy,
  advice,
  loading,
  onOpenBuilds,
}: {
  data: GameData;
  you: Hero | null;
  enemy: Hero | null;
  advice: Advice | null;
  loading: boolean;
  onOpenBuilds: (slug: string) => void;
}) {
  if (!you || !enemy) {
    return (
      <div className="console-empty dash-panel">
        <span className="kicker">AGUARDANDO CONFRONTO</span>
        <h2>Escolha os dois lados no topo</h2>
        <p>Seu herói e o inimigo da lane. O painel monta nota, plano, ameaças, compras e build.</p>
        <div className="empty-hints">
          <span>1 · escolher seu herói</span>
          <span>2 · escolher o inimigo</span>
          <span>3 · ler o playbook</span>
        </div>
      </div>
    );
  }
  if (loading || !advice) {
    return (
      <div className="coach-dash">
        <div className="dash-panel"><Skeleton lines={6} /></div>
        <div className="dash-panel"><Skeleton lines={8} /></div>
        <div className="dash-panel"><Skeleton lines={8} /></div>
      </div>
    );
  }
  return <AdviceView data={data} advice={advice} onOpenBuilds={onOpenBuilds} />;
}

function AdviceView({ data, advice, onOpenBuilds }: { data: GameData; advice: Advice; onOpenBuilds: (slug: string) => void }) {
  const a = advice;
  const real = data.matchups[a.hero.slug]?.[a.enemy.slug];
  const builds = data.builds[a.hero.slug] || [];
  const topBuild = builds[0];
  const mxRows = Object.entries(data.matchups[a.hero.slug] || {})
    .filter(([slug]) => slug !== a.enemy.slug)
    .sort((x, y) => y[1].win - x[1].win);
  const otherMx = [...mxRows.slice(0, 2), ...mxRows.slice(-2)];

  return (
    <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} className="coach-dash">
      <section className="dash-panel matchup-panel">
        <div className="panel-head">
          <h3>Confronto</h3>
          <span className={cx("tone-badge", a.tone)}>{a.verdict}</span>
        </div>
        <div className="duel-art">
          <div className="duel-side">
            <img src={`/static/assets/heroes/${a.hero.slug}.webp`} alt="" />
            <span>VOCÊ</span>
            <b>{a.hero.name}</b>
            <small>{a.hero.role}</small>
          </div>
          <div className="duel-mid">
            <ScoreRing score={a.score} tone={a.tone} />
            <Verdict tone={a.tone} verdict={a.verdict} score={a.score} />
          </div>
          <div className="duel-side right">
            <img src={`/static/assets/heroes/${a.enemy.slug}.webp`} alt="" />
            <span>INIMIGO</span>
            <b>{a.enemy.name}</b>
            <small>{a.enemy.role}</small>
          </div>
        </div>
        <div className="kv-grid">
          <span>Winrate {a.hero.name}</span><b>{real ? `${real.win.toFixed(1)}%` : "—"}</b>
          <span>Amostra</span><b>{real ? fmt(real.matches) : "—"}</b>
          <span>Alcance</span><b>{a.hero.range} × {a.enemy.range}</b>
          <span>Dano</span><b>{a.hero.damage} × {a.enemy.damage}</b>
        </div>
        {real && (
          <>
            <div className="win-bar"><motion.span initial={{ width: 0 }} animate={{ width: `${real.win}%` }} transition={{ duration: 0.9 }} /></div>
            <p className="panel-foot">winrate geral · todos os ranks · a nota acima é de lane.</p>
          </>
        )}
        <div className="tags">
          {a.hero.tags.map((t) => <span className="tag" key={t}>{t}</span>)}
        </div>
        {otherMx.length > 0 && (
          <div className="other-mx">
            <span className="panel-sub">outros confrontos</span>
            {otherMx.map(([slug, stat]) => {
              const h = data.bySlug.get(slug);
              if (!h) return null;
              return (
                <button key={slug} onClick={() => navigate(`hero/${slug}`)}>
                  <img src={`/static/assets/heroes/${slug}.webp`} alt="" />
                  <span>{h.name}</span>
                  <em className={stat.win >= 50 ? "good" : "bad"}>{stat.win.toFixed(0)}%</em>
                </button>
              );
            })}
          </div>
        )}
      </section>

      <section className="dash-panel plan-panel">
        <div className="panel-head">
          <h3>Plano de lane</h3>
          <span className="panel-sub">o que fazer, em ordem</span>
        </div>
        <p className="coach-summary">{a.summary}</p>
        <ol className="dash-timeline">
          {a.lane.map((x) => <li key={x}>{x}</li>)}
        </ol>
        <details className="reason-box">
          <summary>por que essa nota</summary>
          <ul>{a.reasons.slice(0, 3).map((r) => <li key={r}>{r}</li>)}</ul>
        </details>
        <div className="dash-split">
          <div>
            <h3>Ameaças</h3>
            <ul className="dash-list">{a.threats.map((x) => <li key={x}>{x}</li>)}</ul>
          </div>
          <div>
            <h3>Como matar</h3>
            <ul className="dash-list">{a.killPlan.map((x) => <li key={x}>{x}</li>)}</ul>
          </div>
        </div>
      </section>

      <aside className="dash-side">
        <section className="dash-panel">
          <div className="panel-head"><h3>Comprar</h3><span className="panel-sub">itens da lane</span></div>
          {a.items.length ? (
            <div className="item-rows">
              {a.items.map((it) => (
                <div className="item-row" key={it.name}>
                  <span className={cx("star", it.essential && "on")}>{it.essential ? "★" : ""}</span>
                  <ItemIcon name={it.name} items={data.items} />
                  <div>
                    <div className="item-name">{it.name} {it.tier > 0 && <span className="chip tier">T{it.tier}</span>}</div>
                    <div className="item-why">{it.why}</div>
                  </div>
                </div>
              ))}
            </div>
          ) : <p className="muted">Nada específico contra esse kit — siga a build base.</p>}
        </section>

        <section className="dash-panel">
          <div className="panel-head"><h3>Build base</h3><span className="panel-sub">cedo / core / late</span></div>
          <BuildRow label="cedo" items={a.build.early} data={data} />
          <BuildRow label="core" items={a.build.core} data={data} />
          <BuildRow label="late" items={a.build.late} data={data} />
        </section>

        <section className="dash-panel">
          <div className="panel-head"><h3>Picos & papel</h3></div>
          <ul className="dash-list">
            {a.spikes.map((x) => <li key={x}>{x}</li>)}
            <li><b>{a.hero.role}</b> — {a.hero.goodAt[0]}.</li>
            <li><b>Habilidade</b> — {a.hero.ability}</li>
          </ul>
        </section>
      </aside>

      <section className="dash-panel wide community-panel">
        <div className="panel-head">
          <h3>Builds da comunidade</h3>
          <button className="link-btn" onClick={() => onOpenBuilds(a.hero.slug)}>ver todas de {a.hero.name} →</button>
        </div>
        {topBuild ? (
          <div className="community-table">
            {builds.slice(0, 3).map((b, i) => (
              <div className="build-table-row" key={b.id}>
                <span className="build-rank">{i + 1}</span>
                <div className="build-name-cell">
                  <b>{b.name}</b>
                  <span>{b.winrate}% win · {fmt(b.matches)} partidas</span>
                </div>
                <div className="build-items-cell">
                  {flattenBuild(b, 5).map((name) => <ItemChip key={name} name={name} items={data.items} />)}
                </div>
              </div>
            ))}
          </div>
        ) : <p className="muted">Sem builds da comunidade para esse herói.</p>}
      </section>

      {a.note && <div className="dash-note"><span className="kicker">NOTA DO CONFRONTO</span><p>{a.note}</p></div>}
      <div className="golden wide"><span className="kicker">REGRA DE OURO · {a.hero.name}</span><p>{a.hero.tip}</p></div>
    </motion.div>
  );
}

function BuildRow({ label, items, data }: { label: string; items: string[]; data: GameData }) {
  return (
    <div className="build-row">
      <span className="build-label">{label}</span>
      <div className="chips">{items.map((name) => <ItemChip key={name} name={name} items={data.items} />)}</div>
    </div>
  );
}

function flattenBuild(build: Build, limit: number) {
  const out: string[] = [];
  for (const g of build.groups) {
    for (const item of g.items) {
      if (!out.includes(item) && out.length < limit) out.push(item);
    }
  }
  return out;
}

function TeamResult({
  data,
  advice,
  loading,
  teamYou,
  teamEnemy,
  onRandom,
}: {
  data: GameData;
  advice: TeamAdvice | null;
  loading: boolean;
  teamYou: Hero[];
  teamEnemy: Hero[];
  onRandom: () => void;
}) {
  if (!teamYou.length || !teamEnemy.length) {
    return (
      <div className="console-empty dash-panel">
        <span className="kicker">AGUARDANDO TIMES</span>
        <h2>Monte a matchup inteira</h2>
        <p>Com 1 de cada lado já sai análise; com 6v6 sai o retrato completo da composição.</p>
        <div className="empty-hints"><span>use os slots no topo</span><span>ou sorteie um 6v6</span></div>
        <button className="primary" onClick={onRandom}>sortear 6v6</button>
      </div>
    );
  }
  if (loading || !advice) {
    return <div className="coach-dash"><div className="dash-panel"><Skeleton lines={8} /></div><div className="dash-panel"><Skeleton lines={8} /></div></div>;
  }

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="coach-dash team-dash">
      <section className="dash-panel matchup-panel">
        <div className="panel-head"><h3>Composição</h3><span className="panel-sub">{advice.you.length} vs {advice.enemy.length}</span></div>
        <TeamComp heroes={advice.you} comp={advice.yourComp} label="SEU TIME" />
        <div className="team-score">
          <ScoreRing score={advice.score} tone={advice.tone} />
          <Verdict tone={advice.tone} verdict={advice.verdict} score={advice.score} />
        </div>
        <TeamComp heroes={advice.enemy} comp={advice.enemyComp} label="TIME INIMIGO" />
        <p className="coach-summary">{advice.summary}</p>
      </section>

      <section className="dash-panel plan-panel">
        <div className="panel-head"><h3>Plano de jogo</h3><span className="panel-sub">5v5 / 6v6</span></div>
        <h3>Vantagens</h3>
        <ul className="dash-list">{advice.advantages.map((x) => <li key={x}>{x}</li>)}</ul>
        <h3>Problemas</h3>
        <ul className="dash-list">{advice.problems.map((x) => <li key={x}>{x}</li>)}</ul>
        <h3>Como jogar</h3>
        <ol className="dash-timeline">{advice.plan.map((x) => <li key={x}>{x}</li>)}</ol>
        <h3>Objetivos</h3>
        <ul className="dash-list">
          <li><b>Walker</b> não perca a primeira torre por farm.</li>
          <li><b>Mapa</b> rotacione com visão antes de forçar luta.</li>
          <li><b>Lutas</b> escolha corredor e objetivo, não o aberto.</li>
        </ul>
      </section>

      <aside className="dash-side">
        <section className="dash-panel">
          <h3>Itens pro time</h3>
          <div className="item-rows">
            {advice.items.map((it) => (
              <div className="item-row" key={it.name}>
                <span className={cx("star", it.essential && "on")}>{it.essential ? "★" : ""}</span>
                <ItemIcon name={it.name} items={data.items} />
                <div>
                  <div className="item-name">{it.name} {it.tier > 0 && <span className="chip tier">T{it.tier}</span>}</div>
                  <div className="item-why">{it.why}</div>
                </div>
              </div>
            ))}
          </div>
        </section>
      </aside>

      <section className="dash-panel wide team-pairs">
        <div className="panel-head"><h3>Pares críticos</h3><span className="panel-sub">quem mata quem</span></div>
        <div className="pair-grid">
          <PairList title="Cuidado com" pairs={advice.threats} tone="bad" />
          <PairList title="Alvos" pairs={advice.targets} tone="good" />
        </div>
      </section>

      <div className="golden wide"><span className="kicker">REGRA DE OURO · 6v6</span><p>{advice.gold}</p></div>
    </motion.div>
  );
}

function TeamComp({ heroes, comp, label }: { heroes: Hero[]; comp: TeamAdvice["yourComp"]; label: string }) {
  return (
    <div className="team-comp">
      <div className="strip-head"><span className="kicker">{label}</span><span className="strip-count">{heroes.length}/6</span></div>
      <div className="comp-portraits">
        {heroes.map((h) => <img key={h.slug} src={`/static/assets/heroes/${h.slug}.webp`} alt={h.name} title={h.name} />)}
        {Array.from({ length: Math.max(0, 6 - heroes.length) }).map((_, i) => <span key={i} className="comp-empty">+</span>)}
      </div>
      <div className="comp-line">
        <span><b>{comp.frontline}</b> front</span>
        <span><b>{comp.cc}</b> CC</span>
        <span><b>{comp.heal + comp.sustain}</b> cura</span>
        <span><b>{comp.bullet}</b> tiro</span>
        <span><b>{comp.spirit}</b> espírito</span>
        {comp.hybrid > 0 && <span><b>{comp.hybrid}</b> híbrido</span>}
      </div>
    </div>
  );
}

function PairList({ title, pairs, tone }: { title: string; pairs: TeamAdvice["threats"]; tone: "bad" | "good" }) {
  return (
    <div className="pair-block">
      <h3>{title}</h3>
      {pairs.length ? pairs.map((p) => (
        <div className="pair" key={`${p.you}-${p.enemy}`}>
          <div className="pair-line">
            <span>{p.you} <em>vs</em> {p.enemy}</span>
            <span className={cx("pair-score", tone)}>{p.score > 0 ? "+" : ""}{p.score}</span>
          </div>
          <div className="pair-why">{p.why}</div>
        </div>
      )) : <p className="muted">Nenhum confronto crítico nessa composição.</p>}
    </div>
  );
}

function accent(hero: Hero) {
  const map: Record<string, string> = {
    tank: "#7fa6c9", bruiser: "#c98f5a", carry: "#e8833a", assassin: "#d95d5d",
    support: "#62c08a", initiator: "#d8b45a", mage: "#a97fe0", sniper: "#58c7c7", disruptor: "#d97fb5",
  };
  return map[hero.archetype] || "#f2a94f";
}
