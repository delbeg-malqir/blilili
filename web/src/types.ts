export type Tone = "good" | "even" | "bad";

export interface Hero {
  slug: string;
  name: string;
  role: string;
  archetype: string;
  difficulty: string;
  damage: string;
  range: string;
  tags: string[];
  goodAt: string[];
  badAt: string[];
  build: { early: string[]; core: string[]; late: string[] };
  ability: string;
  spike: string;
  tip: string;
  counters: string[];
  weakTo: string[];
}

export interface Item {
  id?: number;
  name: string;
  slug: string;
  category: "weapon" | "vitality" | "spirit" | string;
  tier: number;
  cost: number;
  active?: boolean;
  description?: string;
  stats?: string[];
}

export interface ItemPick {
  name: string;
  why: string;
  essential: boolean;
  tier: number;
}

export interface Advice {
  hero: Hero;
  enemy: Hero;
  score: number;
  verdict: string;
  tone: Tone;
  summary: string;
  reasons: string[];
  lane: string[];
  threats: string[];
  killPlan: string[];
  items: ItemPick[];
  spikes: string[];
  build: { early: string[]; core: string[]; late: string[] };
  note?: string;
}

export interface Comp {
  heroes: number;
  frontline: number;
  cc: number;
  heal: number;
  sustain: number;
  burst: number;
  dive: number;
  poke: number;
  stealth: number;
  summon: number;
  execute: number;
  early: number;
  scaling: number;
  bullet: number;
  spirit: number;
  hybrid: number;
}

export interface PairClash {
  you: string;
  enemy: string;
  score: number;
  why: string;
}

export interface TeamAdvice {
  you: Hero[];
  enemy: Hero[];
  tone: Tone;
  verdict: string;
  score: number;
  summary: string;
  yourComp: Comp;
  enemyComp: Comp;
  advantages: string[];
  problems: string[];
  plan: string[];
  items: ItemPick[];
  threats: PairClash[];
  targets: PairClash[];
  gold: string;
}

export interface Meta {
  id: number;
  type: string;
  tags: string[];
  complexity: number;
  role: string;
  playstyle: string;
  stats: { label: string; value: string }[];
  abilities: { key: string; name: string; desc: string; icon: string }[];
  popularItems: {
    early_game: { name: string; pick: number; win: number }[];
    mid_game: { name: string; pick: number; win: number }[];
    late_game: { name: string; pick: number; win: number }[];
  };
}

export interface Build {
  id: number;
  name: string;
  matches: number;
  winrate: number;
  players: number;
  updated: string;
  description: string;
  groups: { name: string; items: string[] }[];
}

export interface MatchupStat {
  win: number;
  matches: number;
}

export interface GameData {
  heroes: Hero[];
  bySlug: Map<string, Hero>;
  items: Map<string, Item>;
  itemList: Item[];
  meta: Record<string, Meta>;
  builds: Record<string, Build[]>;
  matchups: Record<string, Record<string, MatchupStat>>;
  version: string;
  patch: string;
}
