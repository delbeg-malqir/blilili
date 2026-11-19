import {
  AnimatePresence,
  motion,
  useMotionValue,
  useTransform,
  animate,
} from "framer-motion";
import { createContext, useContext, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import type { Hero, Item, Tone } from "../types";

export const cx = (...parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(" ");

export const portrait = (slug: string) => `/static/assets/heroes/${slug}.webp`;
export const itemIcon = (slug: string) => `/static/assets/items/${slug}.webp`;

export function Portrait({
  hero,
  className = "",
  eager = false,
}: {
  hero: Hero | string;
  className?: string;
  eager?: boolean;
}) {
  const slug = typeof hero === "string" ? hero : hero.slug;
  const name = typeof hero === "string" ? slug : hero.name;
  return (
    <img
      className={cx("portrait", className)}
      src={portrait(slug)}
      alt={name}
      loading={eager ? "eager" : "lazy"}
      draggable={false}
    />
  );
}

export function ItemIcon({
  name,
  items,
  className = "item-icon",
}: {
  name: string;
  items: Map<string, Item>;
  className?: string;
}) {
  const item = items.get(name);
  if (!item) return <span className={cx(className, "fallback")}>◆</span>;
  return (
    <img
      className={cx(className, `cat-${item.category}`)}
      src={itemIcon(item.slug)}
      alt={name}
      title={`${name} · T${item.tier}`}
      loading="lazy"
      draggable={false}
    />
  );
}

export function ItemChip({ name, items }: { name: string; items: Map<string, Item> }) {
  const item = items.get(name);
  return (
    <span className="chip item-chip">
      {item && <img className={cx("chip-icon", `cat-${item.category}`)} src={itemIcon(item.slug)} alt="" loading="lazy" />}
      <span>{name}</span>
    </span>
  );
}

export function Chip({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <span className={cx("chip", className)}>{children}</span>;
}

export function Skeleton({ lines = 4, className = "" }: { lines?: number; className?: string }) {
  return (
    <div className={cx("skeleton", className)}>
      {Array.from({ length: lines }).map((_, i) => (
        <span key={i} style={{ width: `${88 - (i % 3) * 14}%` }} />
      ))}
    </div>
  );
}

export function AnimatedNumber({ value, className = "" }: { value: number; className?: string }) {
  const mv = useMotionValue(0);
  const text = useTransform(mv, (v) => Math.round(v).toString());
  useEffect(() => {
    const controls = animate(mv, value, { duration: 0.8, ease: [0.22, 1, 0.36, 1] });
    return () => controls.stop();
  }, [mv, value]);
  return <motion.span className={className}>{text}</motion.span>;
}

export function Verdict({
  tone,
  verdict,
  score,
  big = false,
}: {
  tone: Tone;
  verdict: string;
  score: number;
  big?: boolean;
}) {
  return (
    <div className={cx("verdict", tone, big && "verdict-big")}>
      <span className="v-label">{verdict}</span>
      <span className="v-score">
        {score > 0 ? "+" : ""}
        <AnimatedNumber value={score} />
      </span>
    </div>
  );
}

export function ScoreRing({ score, tone = "even" }: { score: number; tone?: Tone }) {
  const pct = (score + 5) / 10;
  const radius = 46;
  const circumference = 2 * Math.PI * radius;
  return (
    <div className={`score-ring ${tone}`} aria-hidden>
      <svg viewBox="0 0 110 110">
        <circle className="ring-track" cx="55" cy="55" r={radius} />
        <motion.circle
          className="ring-fill"
          cx="55"
          cy="55"
          r={radius}
          strokeDasharray={circumference}
          initial={{ strokeDashoffset: circumference }}
          animate={{ strokeDashoffset: circumference * (1 - pct) }}
          transition={{ duration: 1.1, ease: [0.22, 1, 0.36, 1] }}
        />
      </svg>
      <span className="score-ring-value">{score > 0 ? `+${score}` : score}</span>
    </div>
  );
}

/* ---------------- modal ---------------- */

export function Modal({
  open,
  onClose,
  children,
  className = "",
}: {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  className?: string;
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    document.body.classList.add("modal-open");
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.classList.remove("modal-open");
    };
  }, [open, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          className="modal"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.2 }}
        >
          <motion.div className="modal-backdrop" onClick={onClose} />
          <motion.div
            className={cx("modal-card", className)}
            initial={{ opacity: 0, y: 24, scale: 0.97 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 16, scale: 0.98 }}
            transition={{ type: "spring", stiffness: 380, damping: 32 }}
            role="dialog"
            aria-modal="true"
          >
            <button className="modal-close" onClick={onClose} aria-label="Fechar">
              ×
            </button>
            {children}
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}

/* ---------------- seletor de herói (lane) ---------------- */

export function HeroGridModal({
  open,
  title,
  subtitle,
  heroes,
  taken,
  onPick,
  onClose,
}: {
  open: boolean;
  title: string;
  subtitle: string;
  heroes: Hero[];
  taken: Set<string>;
  onPick: (h: Hero) => void;
  onClose: () => void;
}) {
  const [q, setQ] = useState("");
  const filtered = useMemo(() => {
    const query = q.trim().toLowerCase();
    return query ? heroes.filter((h) => `${h.name} ${h.role} ${h.tags.join(" ")}`.toLowerCase().includes(query)) : heroes;
  }, [heroes, q]);

  useEffect(() => {
    if (open) setQ("");
  }, [open]);

  return (
    <Modal open={open} onClose={onClose} className="hero-grid-modal">
      <div className="modal-head">
        <div>
          <span className="kicker">{title}</span>
          <p className="modal-sub">{subtitle}</p>
        </div>
      </div>
      <input
        className="modal-search"
        value={q}
        onChange={(e) => setQ(e.target.value)}
        placeholder="Buscar por nome, role ou tag…"
        autoFocus
      />
      <div className="modal-grid">
        {filtered.map((h, i) => {
          const disabled = taken.has(h.slug);
          return (
            <motion.button
              key={h.slug}
              className={cx("modal-hero", disabled && "is-taken")}
              disabled={disabled}
              onClick={() => onPick(h)}
              initial={{ opacity: 0, y: 12 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: Math.min(i * 0.012, 0.25) }}
              whileHover={disabled ? {} : { y: -3 }}
            >
              <Portrait hero={h} />
              <span className="mh-name">{h.name}</span>
              <span className="mh-role">{h.role}</span>
            </motion.button>
          );
        })}
      </div>
    </Modal>
  );
}

/* ---------------- toast ---------------- */

const ToastContext = createContext<(message: string) => void>(() => {});
export const useToast = () => useContext(ToastContext);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [message, setMessage] = useState<string | null>(null);
  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => setMessage(null), 2600);
    return () => clearTimeout(t);
  }, [message]);
  return (
    <ToastContext.Provider value={setMessage}>
      {children}
      <AnimatePresence>
        {message && (
          <motion.div
            className="toast"
            initial={{ opacity: 0, y: 18, scale: 0.96 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 10, scale: 0.97 }}
          >
            <span className="dot on" /> {message}
          </motion.div>
        )}
      </AnimatePresence>
    </ToastContext.Provider>
  );
}
