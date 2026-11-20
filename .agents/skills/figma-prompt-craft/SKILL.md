---
name: figma-prompt-craft
description: Generates copy-pasteable, monochromatic Figma AI (First Draft / Make) prompts grounded in Palabrario's backend schema, DTO contracts, and role-based permissions. Balances editorial creative freedom (Swiss International Style / NYT Magazine / Kinfolk typographic tension) with strict monochrome physics, soft card surfaces, and realistic Spanish data so Figma AI never chokes or produces rigid black wireframe boxes.
---

# Skill: Figma Prompt Craft (Contract-Grounded, Editorial & Open-Composition)

This skill guides the agent to craft high-signal prompts for **Figma AI (First Draft / Figma Make)** across any UI scale—from micro-widgets, search omniboxes, and cards up to full views.

Because Figma AI produces generic, rigid black-boxed wireframes when over-specified with CSS/Tailwind classes (`h-12`, `border-black`, div-by-div box layouts), and degrades when overloaded with too many screens at once, this skill separates **Contract Precision** (for your reference header) from **Editorial Art Direction** (inside the 4 copy-pasteable prompt blocks).

---

## 1. Core Principles

1. **Contract-First Data Grounding & Summary Boundaries (Zero Hallucinated Fields):**
   - Always inspect [`.routing/DOMAIN.md`](../../../.routing/DOMAIN.md), the relevant service contract in [`.routing/services/`](../../../.routing/services/), canonical routes in [`.routing/ROUTES.md`](../../../.routing/ROUTES.md), [`SCHEMA_FINAL.sql`](../../../SCHEMA_FINAL.sql), and [`pkg/models/`](../../../pkg/models/) before drafting.
   - Reference **only** real DTO attributes, query contracts, and business rules (`RN01`–`RN13`). Never invent ratings, follower counts, popularity stars, or fields that do not exist in the backend.
   - **Summary vs. Detail Boundary:** In catalog lists and showcases, ground prompts strictly in summary-level fields. Never prompt for client-side N+1 aggregations.

2. **Inspire Craft Instead of Compiling Boxes (The Golden Rule):**
   - **Never serialize DOM/CSS inside the Figma prompt.** Forbidden inside `text` prompt blocks: Tailwind/UnoCSS class names (`h-12 px-4`, `rounded-none`, `tabular-nums`, `grid-cols-2`), UnoCSS shortcut definitions (`button-main (h-12 px-4 bg-black...)`), or micromanaged padding/box borders.
   - **Lead with Editorial Lineage & A Design Question:** Frame each prompt around world-class typographic references (*The New York Times Magazine, Kinfolk, Neue Zürcher Zeitung, Monocle*, Swiss International Style) and pose an art-direction question (*"How would a master typographer present..."* or *"Compose a museum-grade editorial spread for..."*).
   - **End with Creative Provocation:** Explicitly invite Figma AI to *"surprise with asymmetric rhythm, dramatic scale contrasts, generous breathing room, and typographic tension instead of generic boxed cards or repeated borders."*

3. **Soft Surface Hierarchy Over Harsh Wireframe Boxes:**
   - Palabrario's canvas uses `#FAFAFA` (`ground`) behind `#FFFFFF` elevated surfaces with whisper-quiet `#F5F5F5` (`light`) hairlines—**NOT** heavy `1px solid black` wireframe boxes around tables, modals, or cards.
   - Always describe surface constraints cleanly in plain language:
     - *"Soft `#FFFFFF` elevated surfaces over `#FAFAFA` canvas with subtle `#F5F5F5` hairlines—avoid heavy black outer borders; reserve solid black (`#000000`) strictly for headings, one primary action button, and deliberate focal accents. Sharp 90-degree corners, zero shadows."*

4. **One Copy-Pasteable Prompt Per Variation (~650–1,000 chars):**
   - Provide **4 self-contained, copy-pasteable prompt blocks** (`Variation 1` through `Variation 4`) tailored to distinct editorial rhythms:
     - **Micro-Widget / Control:** Inline compact vs. floating command bar vs. split-action strip vs. typographic ribbon.
     - **Card / List Row:** Editorial broadsheet lead vs. quiet hairline index vs. asymmetric media-plus-meta vs. elevated focal placard.
     - **Full View / Stage:** Asymmetric editorial split vs. calm Swiss poster canvas vs. generous index ledger vs. dramatic typographic spotlight.

5. **Realistic Spanish Content & Regional Naming Hygiene:**
   - Embed **1–2 authentic Spanish lexical samples** (e.g., *«Guagua»*, *«Chévere»*, *«Dichos y Refranes Mexicanos»*, realistic timing/score numbers) while keeping UI chrome in clean English (matching the current app UI) unless the target explicitly specifies Spanish chrome.
   - **No Duplicate Chrome:** Never instruct Figma AI to repeat the same counter in multiple places (e.g., `"3/8 players"` + `"3 of 8 spots filled"` + `"5 spots open"`). State each metric once.
   - **Regional Flags & Codes Prohibition:** Strictly forbid `flag_emoji` and regional ISO codes (`CU`, `CL`, `MX`). Always specify full textual region names (`Cuba`, `Chile`, `Mexico`, `Colombia`, `Argentina`). Zero decorative emojis; clean Lucide-style line icons only.

6. **Role-Gated & State-Aware Precision:**
   - Briefly state the **Target Role** (`Guest`, `Host`, `Learner`, `Editor`, `Admin`) and **Target State** (`Populated`, `Empty`, `Locked`, `Reconnect`) in plain functional terms inside the prompt, keeping edge-state explorations in concise follow-up modifier prompts.

---

## 2. Standard Output Structure

Deliver responses in this exact structure:

```markdown
# Figma AI Prompt Pack: [Widget / View Name]

## 1. Backend Contract & Role Matrix (Reference Summary)
- **Source Service & DTOs:** `[.routing/services/<service>_service.md & DTO names]`
- **Real Fields Used:** `[Exact schema/DTO fields]`
- **Business Rules & States:** `[RN01–RN13 rules, state transitions]`
- **Role Capabilities:**
  - **Guest / Non-Owner:** `[Capabilities]`
  - **Owner / Host / Editor / Admin:** `[Capabilities]`

---

## 2. Copy-Pasteable Figma AI Prompts (4 Distinct Variations)

### Variation 1: [Editorial Direction Name, e.g., Asymmetric Broadsheet Lead]
> **Why this works:** [1-sentence rationale on hierarchy, breathing room, and flow]

```text
Design a striking, museum-grade editorial [screen / view / component] for Palabrario: "[Name & Purpose]" ([Target Viewport, e.g. Desktop 1280px]).

Inspiration & Composition: Take inspiration from [e.g., Neue Zürcher Zeitung / Kinfolk / NYT Magazine] and the Swiss International Style. [1–2 evocative sentences posing a typographic challenge or spatial concept—no div boxes, no CSS class strings.]

Constraints: Strict monochrome (#FAFAFA page ground, #FFFFFF elevated surfaces, whisper-quiet #F5F5F5 hairlines—NO heavy black outer frames or boxes, zero drop shadows), sharp 90-degree corners, Satoshi typography, clean Lucide-style line icons, ZERO emojis. Full country names only ("Mexico", "Colombia", "Argentina", "Spain")—never flag emojis or ISO codes. UI chrome in English; Spanish domain content.

Real Data & Actions ([Target Role / State]):
- [Concise list of real DTO content with 1–2 authentic Spanish examples]
- Primary action: [One solid black CTA label]; secondary actions: [Quiet text/ghost/soft-outline actions]

Surprise me with asymmetric rhythm, dramatic scale contrasts, and typographic tension instead of generic boxed cards.
```

### Variation 2: [Editorial Direction Name, e.g., Calm Typographic Index]
> **Why this works:** [1-sentence rationale]

```text
[Self-contained prompt following the same open editorial structure with a genuinely distinct spatial rhythm...]
```

### Variation 3: [Editorial Direction Name, e.g., Two-Column Editorial Spread]
> **Why this works:** [1-sentence rationale]

```text
[Self-contained prompt following the same open editorial structure...]
```

### Variation 4: [Editorial Direction Name, e.g., High-Contrast Typographic Spotlight]
> **Why this works:** [1-sentence rationale]

```text
[Self-contained prompt following the same open editorial structure...]
```

---

## 3. State & Reflow Modifier Prompts (Quick Follow-Ups for Figma AI)
- **Mobile (`390px`) Reflow Prompt:** `Adapt this exact layout cleanly to a 390px mobile frame: keep generous breathing room, stack columns without heavy boxes, ensure comfortable 48px touch targets for primary actions, and preserve sharp 90-degree geometry and soft #F5F5F5 hairlines.`
- **Empty / Error State Prompt:** `Adapt this layout for the [empty / error] state: soft #FFFFFF surface on #FAFAFA canvas with subtle #F5F5F5 hairline, muted line icon, calm editorial copy, and one solid black recovery CTA.`
- **Role / Secondary State Prompt:** `Switch this view to [Host vs. Participant / Locked / Replay] mode: [specific real controls swapped cleanly without redundant helper banners].`
```

---

## 3. Workflow Checklist

1. **Read Contracts First:** Inspect [`.routing/DOMAIN.md`](../../../.routing/DOMAIN.md), [`.routing/services/*_service.md`](../../../.routing/services/), [`.routing/ROUTES.md`](../../../.routing/ROUTES.md), [`.routing/DESIGN.md`](../../../.routing/DESIGN.md), and [`pkg/models/`](../../../pkg/models/) before writing a single line.
2. **Audit Out-of-Scope Clutter:** Remove CSS utility strings (`h-12`, `border-black`), Tailwind measurements, `#000000 borders`, and duplicate status lines from prompt text.
3. **Preserve Strict Ground Rules:** `#FAFAFA` / `#FFFFFF` / `#F5F5F5` hairlines / `#000000` ink, zero rounded corners, zero shadows, Satoshi font, zero flags/emojis, full region names (`Mexico`, `Colombia`, `Chile`, `Cuba`, `Argentina`, `Spain`, `Central America`, `Pan-Hispanic`).
4. **Keep Prompts Open & Editorial:** Every variation must read like an art director brief that lets Figma AI compose fresh asymmetric layouts rather than copying rigid boxes.
