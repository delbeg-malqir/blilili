import type { Hero } from "./types";

export type WheelRoleId =
  | "carry"
  | "assassin"
  | "dreadnought"
  | "frontliner"
  | "paladin"
  | "support"
  | "mage"
  | "traveller";

export interface WheelRole {
  id: WheelRoleId;
  name: string;
  color: string;
  blurb: string;
  strong: string;
  weak: string;
  tip: string;
  /** 0 = frágil, 100 = tanque */
  body: number;
  /** 0 = soul-hungry, 100 = soul-efficient */
  souls: number;
  mapX: number;
  mapY: number;
}

export const WHEEL_ROLES: WheelRole[] = [
  {
    id: "carry",
    name: "Carry",
    color: "#e04b43",
    blurb: "Quer ouro e itens. Começa contido e vira a partida no late.",
    strong: "dano sustentado, escalonamento, objetivo",
    weak: "early fraco, depende de farm e proteção",
    tip: "não force luta sem item; cada wave vale mais que uma kill duvidosa.",
    body: 35,
    souls: 10,
    mapX: 50,
    mapY: 17,
  },
  {
    id: "assassin",
    name: "Assassin",
    color: "#e07a3f",
    blurb: "Entra, mata o alvo isolado e sai. Vive de flanco e timing.",
    strong: "burst, mobilidade, pick-off",
    weak: "frágil, sofre com CC e visão",
    tip: "espere o CC do time sair; não abra a luta de frente.",
    body: 22,
    souls: 15,
    mapX: 21,
    mapY: 28,
  },
  {
    id: "dreadnought",
    name: "Dreadnought",
    color: "#cf5b4f",
    blurb: "Tanque/bruiser que também quer grana. Briga longa e ocupa espaço.",
    strong: "sustain, frontline, trade prolongada",
    weak: "kite, anti-cura, dano à distância",
    tip: "não persiga fora do alcance; force a luta perto da wave.",
    body: 78,
    souls: 20,
    mapX: 79,
    mapY: 28,
  },
  {
    id: "frontliner",
    name: "Frontliner",
    color: "#3d9bd6",
    blurb: "Abre espaço, inicia e segura a linha para o time jogar atrás.",
    strong: "engage, CC, presença de mapa",
    weak: "dano baixo sozinho, depende de follow-up",
    tip: "inicie com visão e objetivo; não gaste o CC sem o time perto.",
    body: 88,
    souls: 45,
    mapX: 88,
    mapY: 50,
  },
  {
    id: "paladin",
    name: "Paladin",
    color: "#3fb98a",
    blurb: "Tanque protetor: salva aliado, segura objective e sustenta a luta.",
    strong: "cura/escudo, peel, resistência",
    weak: "dano limitado, precisa de carry ao lado",
    tip: "jogue perto do carry; seu valor é manter o time vivo.",
    body: 80,
    souls: 82,
    mapX: 79,
    mapY: 73,
  },
  {
    id: "support",
    name: "Support",
    color: "#58c77a",
    blurb: "Utilidade, cura e CC. Joga pelo time, não pela estatística.",
    strong: "visão, peel, controle, sustain",
    weak: "pouco dano, depende de posicionamento",
    tip: "fique atrás do frontline e guarde o CC para o dive.",
    body: 45,
    souls: 92,
    mapX: 50,
    mapY: 84,
  },
  {
    id: "mage",
    name: "Mage",
    color: "#c9c04a",
    blurb: "Dano espiritual, área e controle. Prefere lutar de longe.",
    strong: "AoE, zona, burst mágico",
    weak: "frágil, sofre com dive e silêncio",
    tip: "cast atrás da wave; espere o engage antes de abrir o combo.",
    body: 25,
    souls: 78,
    mapX: 21,
    mapY: 73,
  },
  {
    id: "traveller",
    name: "Traveller",
    color: "#e0c34a",
    blurb: "Mobilidade e utilidade. Cria jogadas, rotaciona e desorganiza.",
    strong: "roam, flanco, utilidade, mapa",
    weak: "duelo direto, escalonamento",
    tip: "use a mobilidade para criar 2v1; não vire o centro da luta.",
    body: 30,
    souls: 55,
    mapX: 12,
    mapY: 50,
  },
];

const ROLE: Record<WheelRoleId, WheelRole> = Object.fromEntries(
  WHEEL_ROLES.map((r) => [r.id, r]),
) as Record<WheelRoleId, WheelRole>;

/** Classificação editorial baseada em kit/posicionamento, não é oficial. */
const HERO_ROLE: Record<string, WheelRoleId> = {
  abrams: "dreadnought",
  apollo: "assassin",
  baba: "dreadnought",
  bebop: "mage",
  billy: "dreadnought",
  calico: "assassin",
  celeste: "mage",
  "deadman-danny": "mage",
  drifter: "assassin",
  dynamo: "support",
  graves: "mage",
  "grey-talon": "carry",
  haze: "carry",
  holliday: "carry",
  infernus: "carry",
  ivy: "paladin",
  kelvin: "paladin",
  "lady-geist": "mage",
  lash: "frontliner",
  mcginnis: "support",
  mina: "mage",
  mirage: "traveller",
  "mo-and-krill": "frontliner",
  "nurse-harrow": "support",
  paige: "support",
  paradox: "traveller",
  pocket: "assassin",
  "rat-king": "frontliner",
  rem: "paladin",
  seven: "mage",
  shiv: "dreadnought",
  silver: "carry",
  sinclair: "mage",
  solomon: "mage",
  "the-doorman": "traveller",
  venator: "mage",
  victor: "dreadnought",
  vindicta: "carry",
  violet: "support",
  viscous: "frontliner",
  vyper: "carry",
  warden: "frontliner",
  wraith: "carry",
  yamato: "assassin",
};

const FALLBACK: Record<string, WheelRoleId> = {
  tank: "frontliner",
  bruiser: "dreadnought",
  carry: "carry",
  assassin: "assassin",
  support: "support",
  initiator: "frontliner",
  mage: "mage",
  sniper: "carry",
  disruptor: "traveller",
};

export function roleForHero(hero: Hero): WheelRole {
  return ROLE[HERO_ROLE[hero.slug] || FALLBACK[hero.archetype] || "support"];
}

export function heroesInRole(heroes: Hero[], id: WheelRoleId): Hero[] {
  return heroes.filter((h) => roleForHero(h).id === id);
}


/** Posição editorial de cada herói no plano (x: frágil→tanque, y: hungry→eficiente). */
const HERO_POS: Record<string, { x: number; y: number }> = {
  abrams: { x: 74, y: 22 }, apollo: { x: 24, y: 28 }, baba: { x: 84, y: 30 },
  bebop: { x: 31, y: 77 }, billy: { x: 76, y: 30 }, calico: { x: 13, y: 20 },
  celeste: { x: 8, y: 64 }, "deadman-danny": { x: 24, y: 76 }, drifter: { x: 20, y: 18 },
  dynamo: { x: 42, y: 80 }, graves: { x: 10, y: 75 }, "grey-talon": { x: 42, y: 12 },
  haze: { x: 48, y: 8 }, holliday: { x: 56, y: 21 }, infernus: { x: 46, y: 16 },
  ivy: { x: 80, y: 72 }, kelvin: { x: 74, y: 68 }, "lady-geist": { x: 29, y: 66 },
  lash: { x: 90, y: 54 }, mcginnis: { x: 50, y: 88 }, mina: { x: 36, y: 65 },
  mirage: { x: 12, y: 46 }, "mo-and-krill": { x: 88, y: 42 }, "nurse-harrow": { x: 54, y: 80 },
  paige: { x: 48, y: 78 }, paradox: { x: 8, y: 54 }, pocket: { x: 27, y: 20 },
  "rat-king": { x: 94, y: 60 }, rem: { x: 86, y: 70 }, seven: { x: 15, y: 63 },
  shiv: { x: 80, y: 20 }, silver: { x: 58, y: 13 }, sinclair: { x: 22, y: 64 },
  solomon: { x: 17, y: 75 }, "the-doorman": { x: 6, y: 42 }, venator: { x: 37, y: 84 },
  victor: { x: 86, y: 23 }, vindicta: { x: 44, y: 20 }, violet: { x: 60, y: 82 },
  viscous: { x: 96, y: 52 }, vyper: { x: 52, y: 17 }, warden: { x: 94, y: 45 },
  wraith: { x: 54, y: 9 }, yamato: { x: 16, y: 27 },
};

export function heroMapPos(hero: Hero): { x: number; y: number } {
  return HERO_POS[hero.slug] || { x: roleForHero(hero).mapX, y: roleForHero(hero).mapY };
}

export function roleById(id: WheelRoleId): WheelRole {
  return ROLE[id];
}
