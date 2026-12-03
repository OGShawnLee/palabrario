---
name: ui-ux-audit
description: UI/UX and ground-rule inspection heuristic for Palabrario across desktop (Wails v3), mobile (Capacitor iOS), and web LAN. Use when auditing views, components, layouts, accessibility, state completeness, or visual regressions against DESIGN.md, ROUTES.md, and CONTEXT.md.
---

# UI/UX Audit & Quality Assurance

Evaluate how Palabrario **looks, reads, breathes, and behaves** across Desktop (`1280x820`) and Mobile (`390x844`). A view that compiles but overflows, violates monochrome tokens, leaks raw backend errors, or misses states is defective.

## 1. Grounding & Execution Protocol
1. **Read canonical specs first:** [DESIGN.md](../../../.routing/DESIGN.md), [ROUTES.md](../../../.routing/ROUTES.md), [CONTEXT.md](../../../.routing/CONTEXT.md), and [uno.config.ts](../../../app/frontend/uno.config.ts).
2. **Static + Live DOM Inspection:**
   - Run static sweeps for ground-rule violations and UnoCSS typos.
   - When the user asks for browser verification, inspect Desktop (`1280x820`) and Mobile (`390x844`) via `preview_*` tools: check `document.documentElement.scrollWidth > window.innerWidth`, computed bounds, truncation, and safe-area behavior (`!isWailsRuntime()`).
3. **4-State Sweep:** Audit **Loading**, **Empty / Zero-Data**, **Populated (including long Spanish strings)**, and **Error / Degraded** for every view and dialog.

## 2. Core Audit Pillars

### 1. Monochrome Swiss-Broadsheet Compliance (`DESIGN.md`)
- **Palette & Surfaces:** Only `uno.config.ts` tokens (`main`, `side`, `dull`, `ground`, `light`, `white`). Zero dark mode, zero drop shadows, zero rounded corners (`rounded-none`), zero unauthorized accent colors.
- **Shortcuts & Geometry:** Use `button-main`, `button-side`, `button-side--light`, `button-icon`, `button--small`, `badge-main`, `badge-side`, `field`, `header`, `section-label`, `binding`, `dialog-overlay`. Catch silent typos (e.g., `rounded--none`, `button-side-light`).
- **Button Parity:** Sibling primary/secondary buttons share identical height (`h-12` or `button--small` `!h-10`) and sharp geometry; hierarchy comes from fill weight (`button-main` vs `button-side`), never mismatched sizes.
- **No Stretched Forms:** Constrain forms to readable widths (`max-w-md`–`max-w-xl`); keep multi-column grid baselines aligned.

### 2. Typography, Language & Regional Naming Hygiene
- **Font:** `Satoshi` everywhere (via `font-sans`); `tabular-nums` on timers, scores, XP, quorum counts (`0 / 3`), and character counters.
- **Language Split:** UI chrome, labels, errors, and empty states are **English** (Button Title Case, natural Sentence case for labels/eyebrows; avoid forced ALL-CAPS except `CEFR`, `SM-2`, `XP`). Linguistic content (lemmas, senses, examples, blurbs, cultural notes) is **authentic Spanish** with proper diacritics (`¿?`, `¡!`).
- **Zero Flags & Zero Raw Codes:** Never render `flag_emoji`, decorative emojis, or raw dialect codes (`CU`, `CL`, `MX`). Always render full region names from `app/frontend/src/data/regions.ts` and clean `lucide-vue-next` icons.
- **No Raw Enum Leaks:** Backend enums (`PENDING`, `SPAM_OR_VANDALISM`, `ROLE_EDITOR`) must map through human-readable formatters.

### 3. Long-Content Resiliency & Data Density
- Spanish definitions and academic justifications run 20–30% longer than English. Verify `min-w-0`, `break-words`, or `line-clamp-*` prevent horizontal overflow or badge collision on `390px` mobile.
- Separate primary identifiers (lemma, title) from metadata badges (`badge-main` CEFR, `badge-side` full region names).

### 4. Navigation, Shell & Modals
- **Wayfinding:** Active nav state in `TopBar`, accurate `AppBreadcrumb` trail (dynamic leaf labels reset on unmount/error), and clean Wails `WindowBar` vs. Capacitor safe-area offset (`App.vue`, `TopBar.vue`).
- **Reka UI Dialogs/Popovers:** Trap focus, close on `Escape` / backdrop click, prevent scroll bleed, never stack competing modals.

### 5. Accessibility & Interactive Hygiene
- **Contrast & Hit Targets:** WCAG 2.1 AA contrast (`main`/`side`/`dull` on `white`/`ground`); $\ge 44\times 44\text{px}$ mobile touch targets (`h-12` buttons satisfy this).
- **Keyboard & ARIA:** Visible keyboard focus, explicit `type="button"` / `type="submit"`, `aria-label` on icon-only buttons, `aria-pressed` on filter toggles, `role="alert"` on error banners, numeric `1–4` shortcuts in Arena.

### 6. State Lifecycle, RBAC & Security Hygiene
- **Complete States:** Loading placeholders without severe CLS; purposeful English empty states with a clear CTA; isolated error banners cleared on modal/route change; **zero** raw Go/SQL errors leaked.
- **Distinct `404` vs `403`:** Private resources (`RN04`) must render a distinct `403` state, not collapse into `404`.
- **RBAC & Business Rules:** Respect `meta.requiresAuth` / `meta.allowedRoles`, `RN02` (1 pending editor request), `RN03` (owner/`ADMIN` mutations), `RN05` (curator-only official/featured), `RN06`/`RN07` (quorum 3, no self-vote), `RN08` (`ADMIN` override/tickets), `RN12` ($\le 5\text{ MB}$ pre-read check, no `data:image/svg+xml` XSS, never bind `data:` URLs to `<a :href>`).
- **UI Isolation:** Zero `@bindings/palabrario/app/app` imports in views/composables/components (except pre-existing `WindowBar.vue`).

## 3. Audit Report Output Format
Deliver findings concisely using:
1. **Verdict & Scope:** `Pass | Needs Polish | Failing`, Audit Mode (`Static + Live DOM` or `Static Only`), 2–3 sentence summary.
2. **State Matrix Table:** `Loading`, `Empty`, `Populated (Long Spanish)`, `Error` (`OK / Missing / Needs Fix`).
3. **Findings Table:** `ID | Pillar | Severity (Critical/Major/Minor/Polish) | file:line & Defect | User Impact`.
4. **Prescribed Fixes:** Root cause + exact UnoCSS/Vue fix for each finding.
5. **Verification Commands:** Confirm `wails3 task check` (in `app/`) and `bun test` (in `app/frontend/`, if touching `src/api/`) exit `0`.
