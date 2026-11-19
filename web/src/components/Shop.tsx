import { useEffect, useMemo, useState } from "react";
import type { Item } from "../types";
import { Chip, Modal } from "./ui";

const CATS = [
  ["all", "Todas"],
  ["weapon", "Arma"],
  ["vitality", "Vitalidade"],
  ["spirit", "Espírito"],
] as const;
const TIERS = ["Todos", "T1", "T2", "T3", "T4"];
const LABEL: Record<string, string> = { weapon: "Arma", vitality: "Vitalidade", spirit: "Espírito" };
const nf = new Intl.NumberFormat("pt-BR");

export function Shop({ items }: { items: Item[] }) {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState<string>("all");
  const [tier, setTier] = useState(0);
  const [selected, setSelected] = useState<Item | null>(null);
  const [page, setPage] = useState(0);

  useEffect(() => {
    const onRandom = () => {
      if (!items.length) return;
      setSelected(items[Math.floor(Math.random() * items.length)]);
    };
    window.addEventListener("shop-random", onRandom);
    return () => window.removeEventListener("shop-random", onRandom);
  }, [items]);

  useEffect(() => { setPage(0); }, [q, cat, tier]);

  const filtered = useMemo(() => {
    const query = q.trim().toLowerCase();
    return items
      .filter((it) => cat === "all" || it.category === cat)
      .filter((it) => !tier || it.tier === tier)
      .filter((it) => !query || `${it.name} ${it.description || ""}`.toLowerCase().includes(query))
      .sort((a, b) => {
        const order: Record<string, number> = { weapon: 0, vitality: 1, spirit: 2 };
        return (order[a.category] ?? 9) - (order[b.category] ?? 9) || a.tier - b.tier || a.name.localeCompare(b.name);
      });
  }, [items, q, cat, tier]);

  const PAGE = 36;
  const pages = Math.max(1, Math.ceil(filtered.length / PAGE));
  const current = Math.min(page, pages - 1);
  const visible = filtered.slice(current * PAGE, current * PAGE + PAGE);

  return (
    <div className="shop-console">
      <aside className="dash-panel shop-filters">
        <div className="panel-head"><h3>Filtros</h3><span className="index-count">{filtered.length}/{items.length}</span></div>
        <input className="index-search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Buscar item…" />
        <div className="filter-block">
          <span className="filter-label">Categoria</span>
          <div className="filter-btns">
            {CATS.map(([value, label]) => (
              <button key={value} className={`filter-btn ${cat === value ? "on" : ""}`} onClick={() => setCat(value)}>{label}</button>
            ))}
          </div>
        </div>
        <div className="filter-block">
          <span className="filter-label">Tier</span>
          <div className="filter-btns">
            {TIERS.map((label, i) => (
              <button key={label} className={`filter-btn ${tier === i ? "on" : ""}`} onClick={() => setTier(i)}>{label}</button>
            ))}
          </div>
        </div>
        <p className="panel-foot">clique em um item para ver a descrição completa.</p>
      </aside>

      <section className="dash-panel shop-table-panel">
        <div className="shop-table-head">
          <span /><span>Item</span><span>Categoria</span><span>Souls</span>
        </div>
        <div className="shop-table">
          {visible.map((it) => (
            <button className="shop-row" key={it.name} onClick={() => setSelected(it)}>
              <img className={`shop-icon cat-${it.category}`} src={`/static/assets/items/${it.slug}.webp`} alt="" loading="lazy" />
              <span className="sr-name">
                <b>{it.name}</b>
                <small>{it.description || "Sem descrição nos dados atuais."}</small>
              </span>
              <span className="sr-cat">T{it.tier} · {LABEL[it.category] || it.category}</span>
              <span className="sr-cost">{nf.format(it.cost)}</span>
            </button>
          ))}
          {!filtered.length && <div className="empty"><h2>Nada encontrado</h2><p>Ajuste a busca ou os filtros.</p></div>}
        </div>
        {filtered.length > 0 && (
          <div className="shop-pager">
            <span>{current * PAGE + 1}–{Math.min(filtered.length, current * PAGE + PAGE)} de {filtered.length}</span>
            <button disabled={current === 0} onClick={() => setPage(current - 1)}>‹</button>
            <span>{current + 1} / {pages}</span>
            <button disabled={current >= pages - 1} onClick={() => setPage(current + 1)}>›</button>
          </div>
        )}
      </section>

      <Modal open={!!selected} onClose={() => setSelected(null)} className="item-modal">
        {selected && (
          <>
            <div className="item-sheet">
              <img className={`item-sheet-icon cat-${selected.category}`} src={`/static/assets/items/${selected.slug}.webp`} alt="" />
              <div>
                <span className="kicker">{LABEL[selected.category] || selected.category}{selected.active ? " · ATIVO" : ""}</span>
                <h2>{selected.name}</h2>
                <p className="item-sheet-sub">T{selected.tier} · {nf.format(selected.cost)} souls</p>
              </div>
            </div>
            <p className="item-sheet-desc">{selected.description || "Sem descrição nos dados atuais."}</p>
            <ul className="item-sheet-stats">
              {(selected.stats || []).map((s) => <li key={s}><Chip>{s}</Chip></li>)}
            </ul>
          </>
        )}
      </Modal>
    </div>
  );
}
