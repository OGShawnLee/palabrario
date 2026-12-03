---
name: figma-prompt-craft
description: Generates copy-pasteable, monochromatic Figma AI (First Draft / Make) prompts grounded in Palabrario's DTO contracts, routes, and role permissions. Balances Swiss editorial art direction with strict monochrome rules and authentic Spanish lexical samples.
---

# Figma Prompt Craft (Contract-Grounded & Editorial)

Generate high-signal **Figma AI (First Draft / Make)** prompts for any Palabrario UI scale (micro-widget, card, modal, or full view). Separate **Contract Precision** (reference header) from **Editorial Art Direction** (4 copy-pasteable prompts) so Figma AI composes distinctive layouts instead of rigid black wireframe boxes.

## 1. Read First (Minimal Set)
1. [DESIGN.md](../../../.routing/DESIGN.md) and [ROUTES.md](../../../.routing/ROUTES.md).
2. [DOMAIN.md](../../../.routing/DOMAIN.md) $\to$ **only** the specific `.routing/services/<service>_service.md` file(s) for the target view (check `pkg/models/` only if a field is unclear; do not dump `SCHEMA_FINAL.sql`).

## 2. Core Principles
1. **Contract-First & Summary Boundaries:** Reference only real DTO fields and `RN01`–`RN13` rules. Never invent ratings, follower counts, or N+1 aggregations in list/catalog views.
2. **Art-Direct, Never Serialize CSS:** Inside `text` prompt blocks, **never** include UnoCSS/Tailwind classes (`h-12 px-4`, `rounded-none`, `grid-cols-2`), shortcut expansions, or div-by-div box specs. Lead with editorial lineage (*Neue Zürcher Zeitung, Kinfolk, NYT Magazine, Monocle*, Swiss International Style) and end with a creative provocation for asymmetric rhythm and typographic tension.
3. **Soft Monochrome Hierarchy:** Always state in plain language: `#FAFAFA` page ground, `#FFFFFF` elevated surfaces, whisper-quiet `#F5F5F5` hairlines (no heavy black outer frames), solid `#000000` reserved for headings, one primary CTA, and focal accents; sharp 90-degree corners; zero drop shadows; Satoshi typography; clean Lucide-style line icons; zero emojis.
4. **Authentic Spanish Data + English Chrome:** Include 1–2 realistic Spanish lexical samples (*«Guagua»*, *«Chévere»*, *«Tianguis»*) with English UI chrome. Never duplicate counters/metrics across multiple places. Strictly forbid `flag_emoji` and ISO dialect codes (`CU`, `CL`, `MX`) — use full region names (`Cuba`, `Chile`, `Mexico`, `Colombia`, `Argentina`, `Spain`, `Pan-Hispanic`).
5. **Role & State Precision:** Name the target role (`Guest`, `Learner`, `Host`, `Editor`, `Admin`) and primary state (`Populated`, `Empty`, `Locked`) concisely; place reflow/edge states in short follow-up modifier prompts.

## 3. Standard Output Structure

```markdown
# Figma AI Prompt Pack: [Widget / View Name]

## 1. Backend Contract & Role Matrix (Reference)
- **Service & DTOs:** `[.routing/services/<service>_service.md & DTO names]`
- **Real Fields Used:** `[Exact DTO fields]`
- **Business Rules & States:** `[RN01–RN13]`
- **Role Capabilities:** Guest vs. Owner / Host / Editor / Admin

## 2. Copy-Pasteable Figma AI Prompts (4 Distinct Variations, ~650–1,000 chars each)

### Variation 1–4: [Distinct Editorial Rhythm Name]
> **Why this works:** [1-sentence rationale on hierarchy & flow]

```text
Design a striking, museum-grade editorial [screen / component] for Palabrario: "[Purpose]" ([Viewport, e.g. Desktop 1280px]).

Inspiration & Composition: Draw from [editorial reference] and Swiss International Style. [1–2 evocative sentences posing a typographic/spatial concept — zero CSS classes.]

Constraints: Strict monochrome (#FAFAFA ground, #FFFFFF elevated surfaces, subtle #F5F5F5 hairlines — NO heavy black outer boxes, zero shadows), sharp 90-degree corners, Satoshi font, clean Lucide line icons, ZERO emojis. Full region names only ("Mexico", "Colombia", "Argentina", "Spain") — never flags or ISO codes. English UI chrome; authentic Spanish lexical data.

Real Data & Actions ([Target Role / State]):
- [Real DTO content with 1–2 Spanish examples; state each metric once]
- Primary CTA: [One solid black action]; secondary actions: [Quiet text/ghost/soft-outline actions]

Surprise me with asymmetric rhythm, dramatic scale contrasts, and typographic tension instead of generic boxed cards.
```

## 3. State & Reflow Modifier Prompts (3 Quick Follow-Ups)
- **Mobile (`390px`):** Stack columns cleanly with 48px primary touch targets, sharp 90-degree corners, and `#F5F5F5` hairlines.
- **Empty / Error State:** Soft `#FFFFFF` panel on `#FAFAFA` ground, `#F5F5F5` hairline, muted line icon, calm English copy, one solid black recovery CTA.
- **Role / Secondary State:** Swap controls cleanly for [alternate role/state] without redundant banners.
```
