import { AnimatePresence, motion } from "framer-motion";
import { useCallback, useEffect, useState } from "react";
import { useGameData } from "./useGameData";
import { navigate, useRoute } from "./router";
import type { GameData } from "./types";
import { Coach, type CoachSeed } from "./components/Coach";
import { Heroes } from "./components/Heroes";
import { Roles } from "./components/Roles";
import { Builds } from "./components/Builds";
import { Shop } from "./components/Shop";
import { ToastProvider } from "./components/ui";

export default function App() {
  const { data, error } = useGameData();
  const route = useRoute();
  const [seed, setSeed] = useState<CoachSeed | null>(null);

  const onSeedConsumed = useCallback(() => setSeed(null), []);

  useEffect(() => {
    const handler = (e: Event) => {
      const slug = (e as CustomEvent<string>).detail;
      if (slug) navigate(`builds/${slug}`);
    };
    window.addEventListener("open-builds", handler as EventListener);
    return () => window.removeEventListener("open-builds", handler as EventListener);
  }, []);

  useEffect(() => {
    if ("serviceWorker" in navigator && location.hostname !== "127.0.0.1" && location.hostname !== "localhost") {
      window.addEventListener("load", () => navigator.serviceWorker.register("/sw.js").catch(() => {}));
    }
  }, []);

  if (error) {
    return (
      <div className="boot error-boot">
        <div className="boot-mark">◆</div>
        <h1>DEADLOCK <em>COACH</em></h1>
        <p>{error}</p>
        <button className="primary" onClick={() => location.reload()}>tentar de novo</button>
      </div>
    );
  }

  if (!data) return <Boot />;

  const analyze = (slug: string) => {
    setSeed({ mode: "lane", you: slug });
    navigate("coach");
  };
  const addTeam = (slug: string) => {
    setSeed({ mode: "team", addYou: slug });
    navigate("coach");
  };
  const openBuilds = (slug: string) => navigate(`builds/${slug}`);
  const useBuild = (slug: string) => {
    setSeed({ mode: "lane", you: slug });
    navigate("coach");
  };
  const random = () => {
    if (route.view === "coach") {
      const pool = [...data.heroes].sort(() => Math.random() - 0.5);
      setSeed({ mode: "lane", you: pool[0].slug, enemy: pool[1].slug });
    } else if (route.view === "heroes" || route.view === "hero") {
      const h = data.heroes[Math.floor(Math.random() * data.heroes.length)];
      navigate(`hero/${h.slug}`);
    } else if (route.view === "builds") {
      const pool = data.heroes.filter((h) => (data.builds[h.slug] || []).length);
      const h = pool[Math.floor(Math.random() * pool.length)];
      if (h) navigate(`builds/${h.slug}`);
    } else if (route.view === "shop") {
      window.dispatchEvent(new CustomEvent("shop-random"));
    } else {
      navigate("heroes");
    }
  };

  return (
    <ToastProvider>
      <Background />
      <div className="app-console">
        <Sidebar route={route.view} data={data} />
        <div className="app-main">
          <TopBar data={data} route={route} onRandom={random} />
          <main className="app-view">
            <AnimatePresence mode="wait">
              <motion.div
                key={`${route.view}-${"slug" in route ? route.slug : ""}`}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -8 }}
                transition={{ duration: 0.24, ease: [0.22, 1, 0.36, 1] }}
              >
                {route.view === "coach" && <Coach data={data} seed={seed} onSeedConsumed={onSeedConsumed} />}
                {route.view === "heroes" && <Heroes data={data} onAnalyze={analyze} onAddTeam={addTeam} onBuilds={openBuilds} />}
                {route.view === "roles" && <Roles data={data} />}
                {route.view === "hero" && (
                  <Heroes data={data} slug={route.slug} onAnalyze={analyze} onAddTeam={addTeam} onBuilds={openBuilds} />
                )}
                {route.view === "builds" && <Builds data={data} slug={route.slug} onUse={useBuild} />}
                {route.view === "shop" && <Shop items={data.itemList} />}
              </motion.div>
            </AnimatePresence>
          </main>
        </div>
      </div>
    </ToastProvider>
  )
}

function Boot() {
  return (
    <div className="boot">
      <motion.div
        className="boot-mark"
        animate={{ rotate: [0, 90, 180, 270, 360], scale: [1, 1.08, 1] }}
        transition={{ duration: 3.2, repeat: Infinity, ease: "easeInOut" }}
      >
        ◆
      </motion.div>
      <h1>DEADLOCK <em>COACH</em></h1>
      <p>carregando o elenco, builds e loja…</p>
      <div className="boot-bar"><span /></div>
    </div>
  );
}

function Background() {
  return (
    <div className="bg" aria-hidden>
      <div className="bg-aurora" />
      <div className="bg-grid" />
      {Array.from({ length: 7 }).map((_, i) => (
        <motion.span
          key={i}
          className="bg-diamond"
          style={{ left: `${8 + i * 13}%`, top: `${18 + ((i * 17) % 56)}%` }}
          animate={{ y: [-10, 10, -10], rotate: [0, 180, 360], opacity: [0.12, 0.3, 0.12] }}
          transition={{ duration: 14 + i * 2, repeat: Infinity, ease: "easeInOut", delay: i * 0.8 }}
        >
          ◆
        </motion.span>
      ))}
    </div>
  );
}

function Sidebar({ route, data }: { route: string; data: GameData }) {
  const active = route === "hero" ? "heroes" : route;
  const tabs = [
    ["coach", "Coach", "◆"],
    ["heroes", "Heróis", "◈"],
    ["roles", "Papéis", "◉"],
    ["builds", "Builds", "▤"],
    ["shop", "Loja", "◇"],
  ] as const;
  return (
    <aside className="side">
      <button className="side-brand" onClick={() => navigate("coach")}>
        <span className="side-mark">◆</span>
        <span>DEADLOCK<br /><em>COACH</em></span>
      </button>
      <nav className="side-nav">
        {tabs.map(([key, label, icon]) => (
          <button key={key} className={cx(active === key && "on")} onClick={() => navigate(key)}>
            <i>{icon}</i><span>{label}</span>
            {active === key && <motion.span className="side-pill" layoutId="side-pill" />}
          </button>
        ))}
      </nav>
      <div className="side-bottom">
        <div className="side-data">
          <span><b>dados</b> {data.version}</span>
          <span><b>patch</b> {data.patch}</span>
        </div>
        <div className="side-links">
          <a href="/admin">infra</a>
          <a href="/healthz">health</a>
        </div>
        <p className="side-legal">projeto de fã · não oficial<br />retratos e ícones © Valve</p>
      </div>
    </aside>
  );
}

function TopBar({
  data,
  route,
  onRandom,
}: {
  data: GameData;
  route: ReturnType<typeof useRoute>;
  onRandom: () => void;
}) {
  const slug = "slug" in route && route.slug ? data.bySlug.get(route.slug)?.name : undefined;
  const view = route.view === "hero" ? "heroes" : route.view;
  const labels: Record<string, string> = { coach: "Coach", heroes: "Heróis", roles: "Papéis", builds: "Builds", shop: "Loja" };
  return (
    <header className="app-topbar">
      <div className="crumb">
        <button className="mobile-brand" onClick={() => navigate("coach")}>◆</button>
        <span>{labels[view]}</span>
        {slug && <><i>/</i><b>{slug}</b></>}
        {route.view === "coach" && <><i>/</i><b>lane e time</b></>}
      </div>
      <div className="top-actions">
        <span className="online"><i /> online</span>
        <span className="data-chip">dados {data.version}</span>
        {route.view !== "coach" && route.view !== "roles" && (
          <button className="icon-btn" onClick={onRandom} title="Aleatório">aleatório</button>
        )}
      </div>
    </header>
  );
}

function cx(cond: boolean | string | undefined) {
  return cond ? "on" : "";
}
