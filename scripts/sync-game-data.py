#!/usr/bin/env python3
"""Gera os dados de builds, heróis e itens a partir da API pública do Deadlock.

Uso:
    python3 scripts/sync-game-data.py

Saída (sobrescreve):
    internal/data/items.json       (enriquece o catálogo local)
    internal/data/hero_meta.json   (stats, habilidades e itens populares)
    internal/data/builds.json      (top builds da comunidade por herói)
    internal/web/static/assets/abilities/*.webp

Requer apenas a stdlib + Pillow (para redimensionar os ícones).
"""
import argparse
import html
import json
import os
import re
import shutil
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone

from PIL import Image

API = "https://api.deadlock-api.com"
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DATA = os.path.join(ROOT, "internal", "data")
ASSETS = os.path.join(ROOT, "internal", "web", "static", "assets")
SOURCE = DATA
FORCE_ICONS = False
STARTED = time.time()
UA = {"User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0"}
TOP_BUILDS = 3
VERSION = "2026.11"
BLOCKED_WORDS = ("sexual", "sex ", "rape", "nazi", "hitler", "porn", "nigger", "faggot", "retard")


def safe_build_name(name, build_id):
    low = (name or "").lower()
    if any(word in low for word in BLOCKED_WORDS):
        return f"Build da comunidade #{build_id}"
    return name



def get_json(url, tries=4):
    for attempt in range(tries):
        try:
            req = urllib.request.Request(url, headers=UA)
            with urllib.request.urlopen(req, timeout=45) as r:
                return json.load(r)
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            if attempt == tries - 1:
                raise
            print(f"  retry {attempt + 1} {url}: {exc}")
            time.sleep(1.5 * (attempt + 1))


def get_bytes(url, tries=3):
    for attempt in range(tries):
        try:
            req = urllib.request.Request(url, headers=UA)
            with urllib.request.urlopen(req, timeout=45) as r:
                return r.read()
        except (urllib.error.URLError, TimeoutError) as exc:
            if attempt == tries - 1:
                raise
            time.sleep(1.2)


def clean_html(raw):
    if not raw:
        return ""
    text = re.sub(r"<br\s*/?>", " ", str(raw), flags=re.I)
    text = re.sub(r"<[^>]+>", "", text)
    text = html.unescape(text)
    text = re.sub(r"\{[^}]*\}", "", text)  # tokens tipo {s:BonusHealth}
    return re.sub(r"\s+", " ", text).strip()


def fmt_stat(prop):
    label = (prop.get("label") or "").strip()
    value = prop.get("value")
    if not label or value in (None, "", 0, "0", -1, -1.0, " -1"):
        return ""
    text = str(value).strip()
    if any(ch.isalpha() for ch in text) or "{" in text:
        return f"{label}: {text}"
    postfix = (prop.get("postfix") or "").strip()
    return f"{label}: {text}{postfix}"


SKIP_STATS = {
    "AbilityCooldown", "AbilityDuration", "AbilityCastRange", "AbilityUnitTargetLimit",
    "AbilityCastDelay", "AbilityChannelTime", "AbilityPostCastDuration", "AbilityCharges",
    "AbilityCooldownBetweenCharge", "ChannelMoveSpeed", "AbilityResourceCost",
}


def item_stats(asset):
    out, seen = [], set()
    for key, prop in (asset.get("properties") or {}).items():
        if key in SKIP_STATS or not isinstance(prop, dict):
            continue
        line = fmt_stat(prop)
        if line and line not in seen:
            seen.add(line)
            out.append(line)
        if len(out) >= 6:
            break
    return out


def item_description(asset, stats):
    desc = asset.get("description") or {}
    texts = []
    for key in ("desc", "active", "passive"):
        if isinstance(desc.get(key), str) and desc[key].strip():
            texts.append(clean_html(desc[key]))
    if not texts:
        for section in asset.get("tooltip_sections") or []:
            for attr in section.get("section_attributes") or []:
                if attr.get("loc_string"):
                    texts.append(clean_html(attr["loc_string"]))
    text = " ".join(t for t in texts if t).strip()
    if not text and stats:
        text = "Concede " + ", ".join(stats[:2]) + "."
    return text


def title_case(name):
    mapping = {
        "EARLY GAME": "Early game", "MID GAME": "Mid game", "LATE GAME": "Late game",
        "LANING": "Lane", "CORE": "Core", "OPTIONAL": "Opcional", "FARM": "Farm",
        "JUNGLING": "Jungle", "SITUATIONAL": "Situacional", "FLEX": "Flex",
    }
    key = name.strip().upper()
    if key in mapping:
        return mapping[key]
    return name.strip().title()


def download_ability_icon(url, slug, index):
    if not url:
        return ""
    dest = os.path.join(ASSETS, "abilities", f"{slug}-{index}.webp")
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    if not FORCE_ICONS and os.path.exists(dest):
        return f"/static/assets/abilities/{slug}-{index}.webp"
    try:
        raw = get_bytes(url)
        from io import BytesIO
        im = Image.open(BytesIO(raw)).convert("RGBA").resize((64, 64), Image.LANCZOS)
        im.save(dest, "WEBP", quality=88, method=6)
        return f"/static/assets/abilities/{slug}-{index}.webp"
    except Exception as exc:  # ícone é opcional
        print(f"  ícone falhou {slug}-{index}: {exc}")
        return ""


def write_status(ok, started, counts, message=""):
    payload = {
        "ok": ok,
        "updated_at": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "duration_s": round(time.time() - started, 1),
        "counts": counts,
        "message": message,
    }
    os.makedirs(DATA, exist_ok=True)
    with open(os.path.join(DATA, "sync-status.json"), "w", encoding="utf-8") as f:
        json.dump(payload, f, ensure_ascii=False, indent=1)


def main():
    global DATA, ASSETS, SOURCE, FORCE_ICONS, STARTED
    parser = argparse.ArgumentParser(description="Atualiza o snapshot de dados do Deadlock.")
    parser.add_argument("--data-dir", default=DATA, help="saída dos JSONs (ex.: /data)")
    parser.add_argument("--source-dir", default=DATA, help="de onde copiar heroes/items se faltarem")
    parser.add_argument("--assets-dir", default=ASSETS, help="ícones de habilidade")
    parser.add_argument("--force-icons", action="store_true", help="rebaixa todos os ícones")
    args = parser.parse_args()
    DATA = os.path.abspath(args.data_dir)
    SOURCE = os.path.abspath(args.source_dir)
    ASSETS = os.path.abspath(args.assets_dir)
    FORCE_ICONS = args.force_icons
    STARTED = time.time()
    started = STARTED

    os.makedirs(DATA, exist_ok=True)
    os.makedirs(ASSETS, exist_ok=True)
    for name in ("heroes.json", "items.json"):
        dst = os.path.join(DATA, name)
        src = os.path.join(SOURCE, name)
        if os.path.abspath(dst) != os.path.abspath(src) and not os.path.exists(dst):
            shutil.copyfile(src, dst)
            print(f"  seed: {name} -> {DATA}")

    print("Baixando assets (itens e heróis)…")
    assets_items = get_json(f"{API}/v1/assets/items")
    assets_heroes = get_json(f"{API}/v1/assets/heroes")
    by_id = {it["id"]: it for it in assets_items if it.get("id") is not None}
    by_class = {it["class_name"]: it for it in assets_items if it.get("class_name")}
    by_name = {it["name"]: it for it in assets_items if it.get("type") == "upgrade"}

    # ---------- itens ----------
    print("Enriquecendo items.json…")
    catalog_path = os.path.join(DATA, "items.json")
    catalog = json.load(open(catalog_path, encoding="utf-8"))
    missing = []
    for item in catalog["items"]:
        asset = by_name.get(item["name"])
        if not asset:
            missing.append(item["name"])
            continue
        stats = item_stats(asset)
        item["id"] = asset.get("id")
        item["active"] = bool(asset.get("is_active_item"))
        item["stats"] = stats
        item["description"] = item_description(asset, stats)
    if missing:
        print("  sem descrição (não achados):", missing)
    with open(catalog_path, "w", encoding="utf-8") as f:
        json.dump(catalog, f, ensure_ascii=False, indent=1)
    item_names = {i["name"] for i in catalog["items"]}

    # ---------- heróis ----------
    print("Gerando hero_meta.json…")
    ours = json.load(open(os.path.join(DATA, "heroes.json"), encoding="utf-8"))["heroes"]
    heroes_by_name = {h["name"]: h for h in assets_heroes if h.get("player_selectable")}
    meta = {}
    for hero in ours:
        slug = hero["slug"]
        raw = heroes_by_name.get(hero["name"])
        if not raw:
            print("  herói sem match:", hero["name"])
            continue
        stats = []
        ss = raw.get("starting_stats") or {}
        for key, label in (
            ("max_health", "Vida"), ("max_move_speed", "Velocidade"),
            ("sprint_speed", "Sprint"), ("light_melee_damage", "Melee leve"),
            ("heavy_melee_damage", "Melee pesado"),
        ):
            value = (ss.get(key) or {}).get("value")
            if value:
                stats.append({"label": label, "value": str(value).rstrip("0").rstrip(".") if isinstance(value, float) else str(value)})

        abilities = []
        for idx in range(1, 5):
            class_name = (raw.get("items") or {}).get(f"signature{idx}")
            asset = by_class.get(class_name)
            if not asset:
                continue
            desc = clean_html((asset.get("description") or {}).get("desc"))
            icon = download_ability_icon(
                asset.get("image_webp") or asset.get("image"), slug, idx)
            abilities.append({"key": str(idx), "name": asset.get("name") or class_name,
                              "desc": desc, "icon": icon})

        popular = {}
        for phase in ("early_game", "mid_game", "late_game"):
            rows = []
            for row in (raw.get("popular_items") or {}).get(phase) or []:
                asset = by_id.get(row.get("item_id"))
                if not asset or asset.get("name") not in item_names:
                    continue
                rows.append({
                    "name": asset["name"],
                    "pick": round(float(row.get("pick_pct") or 0), 1),
                    "win": round(float(row.get("winrate_pct") or 0), 1),
                })
                if len(rows) >= 6:
                    break
            popular[phase] = rows

        complexity = raw.get("complexity")
        meta[slug] = {
            "id": raw.get("id"),
            "type": raw.get("hero_type") or "",
            "tags": raw.get("tags") or [],
            "complexity": complexity if isinstance(complexity, int) else 0,
            "role": (raw.get("description") or {}).get("role") or "",
            "playstyle": (raw.get("description") or {}).get("playstyle") or "",
            "stats": stats,
            "abilities": abilities,
            "popularItems": popular,
        }
        print(f"  {slug}: {len(abilities)} habilidades, {len(stats)} stats")

    with open(os.path.join(DATA, "hero_meta.json"), "w", encoding="utf-8") as f:
        json.dump({"version": VERSION, "updated": datetime.now(timezone.utc).isoformat(timespec="seconds"),
                   "heroes": meta}, f, ensure_ascii=False, indent=1)

    # ---------- builds ----------
    print("Buscando top builds por herói…")
    builds = {}
    for hero in ours:
        slug = hero["slug"]
        info = meta.get(slug)
        if not info:
            builds[slug] = []
            continue
        stats = get_json(f"{API}/v1/analytics/hero-build-stats/{info['id']}")
        stats = [s for s in stats if (s.get("matches") or 0) >= 50]
        stats.sort(key=lambda s: (s.get("matches") or 0, s.get("wins") or 0), reverse=True)
        top = stats[:TOP_BUILDS]
        rows = []
        for s in top:
            build_id = s.get("hero_build_id")
            try:
                detail = get_json(f"{API}/v1/builds/{info['id']}/{build_id}")
            except Exception as exc:
                print(f"  build {build_id} falhou: {exc}")
                continue
            hb = detail.get("hero_build") or {}
            groups, seen = [], set()
            for cat in ((hb.get("details") or {}).get("mod_categories") or []):
                names = []
                for mod in cat.get("mods") or []:
                    asset = by_id.get(mod.get("ability_id"))
                    if not asset or asset.get("type") != "upgrade":
                        continue
                    name = asset.get("name")
                    if name in item_names and name not in names:
                        names.append(name)
                if not names:
                    continue
                key = title_case(cat.get("name") or "Itens")
                if key in seen:
                    continue
                seen.add(key)
                groups.append({"name": key, "items": names})
            matches = int(s.get("matches") or 0)
            wins = int(s.get("wins") or 0)
            rows.append({
                "id": build_id,
                "name": safe_build_name(clean_html(hb.get("name")) or f"Build {build_id}", build_id),
                "matches": matches,
                "winrate": round(100 * wins / matches, 1) if matches else 0,
                "players": int(s.get("players") or 0),
                "updated": datetime.fromtimestamp(
                    hb.get("last_updated_timestamp") or 0, tz=timezone.utc).strftime("%Y-%m-%d"),
                "description": clean_html(hb.get("description"))[:240],
                "groups": groups,
            })
            time.sleep(0.08)
        builds[slug] = rows
        print(f"  {slug}: {len(rows)} builds")

    with open(os.path.join(DATA, "builds.json"), "w", encoding="utf-8") as f:
        json.dump({"version": VERSION, "updated": datetime.now(timezone.utc).isoformat(timespec="seconds"),
                   "builds": builds}, f, ensure_ascii=False, indent=1)

    # ---------- matchups reais (winrate por par) ----------
    print("Buscando estatísticas de matchup…")
    counter = get_json(f"{API}/v1/analytics/hero-counter-stats")
    id_slug = {info["id"]: slug for slug, info in meta.items() if info.get("id")}
    matchups = {}
    for row in counter:
        a = id_slug.get(row.get("hero_id"))
        b = id_slug.get(row.get("enemy_hero_id"))
        matches = int(row.get("matches_played") or 0)
        if not a or not b or a == b or matches < 300:
            continue
        matchups.setdefault(a, {})[b] = {
            "win": round(100 * int(row.get("wins") or 0) / matches, 1),
            "matches": matches,
        }
    with open(os.path.join(DATA, "matchups.json"), "w", encoding="utf-8") as f:
        json.dump({
            "version": VERSION,
            "updated": datetime.now(timezone.utc).isoformat(timespec="seconds"),
            "source": "deadlock-api.com/v1/analytics/hero-counter-stats",
            "matchups": matchups,
        }, f, ensure_ascii=False, indent=1)
    print(f"  matchups: {sum(len(v) for v in matchups.values())} pares")

    counts = {
        "items": len(catalog["items"]),
        "heroes": len(meta),
        "builds": sum(len(v) for v in builds.values()),
    }
    write_status(True, started, counts)
    print("Pronto.")
    print(f"  items: {counts['items']}")
    print(f"  heróis: {counts['heroes']}")
    print(f"  builds: {counts['builds']}")
    print(f"  status: {os.path.join(DATA, 'sync-status.json')}")


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:
        try:
            write_status(False, STARTED, {"items": 0, "heroes": 0, "builds": 0}, str(exc))
        except Exception:
            pass
        raise
