import { useState } from "react";
import type { CSSProperties } from "react";
import type { GameData } from "../types";
import { navigate } from "../router";
import { WHEEL_ROLES, heroMapPos, heroesInRole, roleById, roleForHero, type WheelRoleId } from "../roles";
import { Portrait } from "./ui";

const LABEL_POS: Record<WheelRoleId, { x: number; y: number }> = {
  carry: { x: 50, y: 27 },
  assassin: { x: 13, y: 13 },
  dreadnought: { x: 87, y: 13 },
  frontliner: { x: 88, y: 64 },
  paladin: { x: 88, y: 80 },
  support: { x: 50, y: 94 },
  mage: { x: 31, y: 58 },
  traveller: { x: 4, y: 34 },
};

export function Roles({ data }: { data: GameData }) {
  const [selected, setSelected] = useState<WheelRoleId | null>(null);
  const role = selected ? roleById(selected) : null;
  const heroes = selected ? heroesInRole(data.heroes, selected) : [];

  return (
    <div className="roles-page">
      <header className="dash-panel roles-intro">
        <div>
          <span className="kicker">MAPA DE PAPÉIS</span>
          <h2>Nem todo herói quer a mesma coisa</h2>
          <p>
            Cada retrato é um herói posicionado no plano: <strong>vertical</strong> mede
            soul-hungry ↔ soul-efficient (quanto depende de ouro) e <strong>horizontal</strong> mede
            frágil ↔ tanque. Os oito papéis são uma leitura editorial do kit/posicionamento —
            não uma tier list nem classificação oficial.
          </p>
        </div>
        <div className="axis-key">
          <span><b>↑</b> soul-hungry</span>
          <span><b>↓</b> soul-efficient</span>
          <span><b>←</b> frágil</span>
          <span><b>→</b> tanque</span>
        </div>
      </header>

      <div className="roles-layout">
        <div className="dash-panel map-panel">
          <div className="role-map" role="group" aria-label="Plano cartesiano de papéis">
            <span className="axis-label top">SOUL-HUNGRY</span>
            <span className="axis-label bottom">SOUL-EFFICIENT</span>
            <span className="axis-label left">FRÁGIL</span>
            <span className="axis-label right">TANQUE</span>
            <span className="axis-line h" />
            <span className="axis-line v" />
            {WHEEL_ROLES.map((r) => (
              <span
                key={r.id}
                className={`role-glow ${selected === r.id ? "on" : ""}`}
                style={{ left: `${r.mapX}%`, top: `${r.mapY}%`, "--role": r.color } as CSSProperties}
              />
            ))}
            {WHEEL_ROLES.map((r) => (
              <button
                key={`label-${r.id}`}
                type="button"
                className={`map-role-label ${selected === r.id ? "on" : ""}`}
                style={{ left: `${LABEL_POS[r.id].x}%`, top: `${LABEL_POS[r.id].y}%`, "--role": r.color } as CSSProperties}
                onClick={() => setSelected(r.id)}
              >
                {r.name}
              </button>
            ))}
            {data.heroes.map((h) => {
              const r = roleForHero(h);
              const p = heroMapPos(h);
              const dim = selected !== null && selected !== r.id;
              return (
                <button
                  key={h.slug}
                  className={`map-hero ${dim ? "dim" : ""}`}
                  style={{ left: `${p.x}%`, top: `${p.y}%`, "--role": r.color } as CSSProperties}
                  title={`${h.name} · ${r.name}`}
                  aria-label={`${h.name}, papel ${r.name}`}
                  onClick={() => navigate(`hero/${h.slug}`)}
                >
                  <img src={`/static/assets/heroes/${h.slug}.webp`} alt="" loading="lazy" />
                </button>
              );
            })}
          </div>
          <p className="map-note">clique num herói para abrir a ficha · clique num papel para destacar o grupo.</p>
        </div>

        <aside className="dash-panel role-detail">
          {role && selected ? (
            <>
              <button className="back-link" onClick={() => setSelected(null)}>← todos os papéis</button>
              <div className="role-detail-head">
                <span className="kicker">PAPEL SELECIONADO</span>
                <h2 style={{ color: role.color }}>{role.name}</h2>
                <p>{role.blurb}</p>
              </div>
              <div className="role-meta">
                <div><span>Forte em</span><b>{role.strong}</b></div>
                <div><span>Cuidado com</span><b>{role.weak}</b></div>
                <div><span>Regra de ouro</span><b>{role.tip}</b></div>
              </div>
              <div className="role-bars">
                <div><span>frágil ↔ tanque</span><i><em style={{ width: `${role.body}%`, background: role.color }} /></i></div>
                <div><span>soul-hungry ↔ eficiente</span><i><em style={{ width: `${role.souls}%`, background: role.color }} /></i></div>
              </div>
              <div className="panel-head" style={{ marginTop: 14 }}>
                <h3>Heróis nesse papel</h3><span className="panel-sub">{heroes.length}</span>
              </div>
              <div className="role-heroes">
                {heroes.map((h) => (
                  <button key={h.slug} className="role-hero" onClick={() => navigate(`hero/${h.slug}`)}>
                    <Portrait hero={h} />
                    <span><b>{h.name}</b><small>{h.role}</small></span>
                  </button>
                ))}
              </div>
            </>
          ) : (
            <div className="role-overview">
              <span className="kicker">COMECE POR AQUI</span>
              <h2>44 heróis, 8 papéis</h2>
              <p>
                O plano mostra todos ao mesmo tempo. Quanto mais para cima, mais o herói precisa
                de ouro; quanto mais para a direita, mais tanque ele é. Passe o mouse para ver o
                nome e clique para abrir a ficha.
              </p>
              <div className="overview-roles">
                {WHEEL_ROLES.map((r) => (
                  <button key={r.id} className="overview-role" style={{ "--role": r.color } as CSSProperties} onClick={() => setSelected(r.id)}>
                    <i /><b>{r.name}</b><span>{heroesInRole(data.heroes, r.id).length}</span>
                  </button>
                ))}
              </div>
              <p className="panel-foot">A classificação é editorial: o papel não muda a build nem os dados do coach.</p>
            </div>
          )}
        </aside>
      </div>
    </div>
  );
}
