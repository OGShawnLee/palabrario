---
name: human-prose
description: Enforces concise, natural, human-written prose in Palabrario engineering deliverables and academic reports. Eliminates AI writing patterns (excessive bolding, bullet sprawl, numbered headings, horizontal dividers, H4+ subheadings, filler) while preserving full rubric traceability, grounded technical evidence, and Word/PDF readiness.
---

# Human Prose — Engineering & Academic Deliverable Writing

Write like a sharp software engineer submitting a clear, direct, evidence-backed technical report. Never produce sprawling walls of bullet points, bold-highlighted clauses, generic textbook padding, or over-structured AI templates.

## Structural Rules (Strict)

1. **Heading hierarchy limited to H1, H2, and H3:** Use `#` for the document title, `##` for major sections (e.g., `## Requerimientos`, `## Diseño`, `## Pruebas`), and `###` for subsections (e.g., `### Vista lógica`, `### Estrategia de despliegue`). Never use `####` or deeper headings. When a course outline nests a third level (such as the five 4+1 architectural views inside architectural design), introduce the overview under `## Diseño` and promote each view directly to `###`.
2. **No numbered headings:** Write natural titles such as `## Diseño` or `### Vista de despliegue`, never `## 2. Diseño` or `### 2.1 Vista de despliegue`. Let Microsoft Word or Google Docs apply automatic heading numbering if the institutional template requires it.
3. **No section dividers:** Never place `---` horizontal rules between sections or after the metadata block.
4. **Zero-fluff density (never truncate required evidence):** Keep narrative sections tight—typically two to four cohesive paragraphs per subsection—by cutting repetition, restatements, and academic filler. Never omit required engineering evidence (requirement catalogs, use case specifications, architectural views, test matrices, or coverage formulas) just to make a document artificially short.

## Formatting & Anti-AI-Slop Rules

1. **Paragraphs over lists:** Default to flowing, cohesive paragraphs of 3 to 5 sentences for narrative explanations (introduction, context, technology justifications, concurrency, fault tolerance, security, deployment strategy, conclusions). Reserve lists or compact Markdown tables strictly for genuinely tabular or discrete engineering artifacts: user classes, functional and non-functional requirement matrices, use case specifications, distributed transparencies summary, automated test cases, and functional coverage breakdowns.
2. **Minimal bolding:** Eliminate bold lead-ins (`**Arquitectura:** El sistema...`) and mid-sentence bolding of numbers or phrases. Use `**bold**` only inside Markdown table headers or rare structural labels; narrative paragraphs must read as clean plain text.
3. **Eliminate robotic filler and repetitive placeholders:**
   - Cut empty academic throat-clearing (*"En estricto apego a los lineamientos..."*, *"Resulta fundamental señalar que..."*, *"De forma integral y holística..."*).
   - Never repeat noisy status tags across rows. When external visuals are pending capture (such as Figma wireframes or a post-remediation SonarCloud screenshot), place one clean, specific figure caption describing exactly what image belongs in that slot.
4. **Word / Google Docs / PDF readiness for external deliverables:**
   - Zero `file:///` links, zero internal agent bookkeeping (`.tickets/`, `.routing/`), zero raw source code snippets, and zero inline code backticks (`` ` ``) in narrative prose.
   - Zero blockquotes (`>`), GitHub alerts (`[!NOTE]`, `[!IMPORTANT]`), or raw LaTeX (`$...$`) formulas. Write formulas in clean plain text (e.g., `Cobertura funcional = Funcionalidades probadas / Total de funcionalidades`).
   - Keep Mermaid diagram sources out of the main PDF-bound Markdown deliverable; place them in a dedicated companion file (such as `DIAGRAMAS-FINAL.md`) so they can be exported to PNG or SVG and pasted into Word/Google Docs cleanly, while referencing them in the main document by consistent figure captions (`Figura 1. Diagrama de contexto del sistema.`).
   - Use natural Spanish prose while preserving accurate, standard industry terms in plain text (`REST`, `WebSockets`, `JWT`, `HMAC-SHA256`, `PostgreSQL`, `Docker Compose`, `Caddy`, `Terraform`, `GitHub Actions`, `SonarCloud`, `Wails`, `Capacitor`, `SM-2`, HTTP status codes). Avoid exposing internal `camelCase` variable names or file paths in narrative text.
5. **Grounded rubric evidence:** Every architectural, concurrency, security, testing, and CI/CD claim must reflect verified facts from the real Palabrario codebase (actual services, ports, protocols, database tables, workflows, and automated test counts). Never write generic textbook definitions detached from how Palabrario actually implements them.

## Quick Verification Checklist

Before finishing any deliverable under this skill, verify that:
- Horizontal rules (`---`) count is `0`.
- `H4+` (`####`) count is `0`.
- Numbered headings (`^#{1,3}\s+\d+`) count is `0`.
- `file:///` links, blockquotes (`>`), inline backticks (`` ` ``), and raw LaTeX `$...$` counts are `0` in the main deliverable.
- Bold markers (`**`) are near zero outside table headers.
- Every narrative section reads as clean, evidence-backed paragraphs rather than a bullet dump, and every required rubric criterion is demonstrably covered.
