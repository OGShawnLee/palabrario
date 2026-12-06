# DESIGN

Monochrome, Swiss-broadsheet design system for Palabrario. Source of truth for exact utility values is [`app/frontend/uno.config.ts`](../app/frontend/uno.config.ts); open design gaps live in [PROGRESS.md](PROGRESS.md).

## Core Visual Invariants
- **Shape:** Sharp corners everywhere (`rounded-none` / `border-radius: 0`), solid 1px hairline or black borders, zero drop shadows.
- **No dark mode:** Light monochrome canvas only.
- **Typography:** Single font family **Satoshi**, self-hosted as a variable WOFF2 (`app/frontend/public/fonts/Satoshi-Variable.woff2`, loaded via `src/assets/fonts.css` and `theme.fontFamily.sans` in `uno.config.ts`). **Satoshi only — never use `font-mono`, `monospace`, or unstyled `<code>` elements**; use `tabular-nums` (and `tracking-wider` when helpful) for aligned numerals, room codes, or ticket codes. Global root lives on `<body>` in `app/frontend/index.html` (`bg-ground text-side font-sans antialiased min-h-screen`). Layout wrappers (`App.vue`, `AppLayout.vue`) must inherit root classes rather than overriding the canvas with `bg-white`.
- **UnoCSS setup:** `presetWind3`, `transformerDirectives({ applyVariable: "--uno" })`, reset `@unocss/reset/tailwind-compat.css` imported in `src/main.ts` after `virtual:uno.css`.
- **Icons:** `lucide-vue-next`.
- **Language & casing:** UI copy is English; button labels use Title Case (`Sign In`, `Sign Up`); section labels and metadata use natural Sentence case (`text-sm font-bold text-dull`). Avoid forced all-caps (`uppercase tracking-widest`) except standard acronyms (`CEFR`, `SM-2`, `XP`).
- **No flags or dialect codes:** Never render `flag_emoji` or raw codes (`CU`, `CL`, `MX`). Always render full region names (`Cuba`, `Chile`, `Mexico`) from `app/frontend/src/data/regions.ts`.

## Color & Surface Hierarchy (`theme.colors`)

| Token | Value | Usage |
| :--- | :--- | :--- |
| `main` | `black` | Primary headings, active nav links, primary button fill & border, key labels. |
| `side` | `#404040` | Default body text (set on `<body>`), inactive nav links. |
| `dull` | `#737373` | Placeholders, input borders, muted metadata (`@username`, section labels). |
| `ground` | `#FAFAFA` | Default page canvas (`<body>`), `WindowBar`, translucent `TopBar` (`bg-ground/50`), `button-side`, `badge-side`. |
| `light` | `#F5F5F5` | Hairline structural borders (`border-light`), `button-icon`, `binding` keycaps. |
| `white` | `#FFFFFF` | Elevated foreground surfaces (popovers, modal cards, auth panels, `button-side--light`), primary button/badge text. |

## UnoCSS Shortcuts (`uno.config.ts`)

Workers must not edit `uno.config.ts`; propose new shortcuts in ticket `changelog.md`.

| Shortcut | Expansion / Intent |
| :--- | :--- |
| `button` | `h-12 min-w-fit px-4 border border-black border-solid rounded-none inline-flex items-center justify-center disabled:opacity-50` |
| `button-main` | `button bg-main font-medium text-white` (primary CTA) |
| `button-side` | `button bg-ground text-main` (secondary action) |
| `button-side--light` | `button bg-white text-main border-light` (elevated card button) |
| `button-icon` | `h-12 min-w-12 w-12 bg-light text-black disabled:opacity-50` (square icon button) |
| `button--small` | `!h-10 px-2.5 text-sm` (dense/nested button modifier) |
| `badge` | `h-6 px-2.5 inline-flex items-center border border-solid rounded-none font-bold text-xs` |
| `badge-main` | `badge bg-main border-black font-bold text-white` (high-emphasis tags, e.g. CEFR) |
| `badge-side` | `badge bg-ground border-light text-black` (secondary metadata, e.g. region names) |
| `binding` | `h-6 px-2 bg-light font-black text-xs text-black inline-flex items-center justify-center rounded-none` (keyboard shortcut keycap, paired with `text-xs text-black` label in `flex items-center gap-2`) |
| `field` | `h-12 px-4 border border-solid border-dull rounded-none font-medium placeholder-dull disabled:opacity-50` |
| `header` | `h-20 px-4 flex items-center justify-between border-b border-light` (dialog/panel header bar) |
| `section-label` | `text-sm font-bold text-dull mb-3` (section heading / eyebrow) |
| `dialog-overlay` | `fixed inset-0 z-50 bg-black/40 backdrop-filter backdrop-blur-sm` (modal backdrop) |

*Interaction states:* Hover, active, and unified monochrome keyboard focus indicators remain open in [PROGRESS.md](PROGRESS.md).
