---
name: deepen-task
description: Sharpen a task, prompt, or feature request to be deeper rather than bigger. Use when the user asks to deepen/refine a prompt or task, or during Router Step 2 when a request is broad, underspecified, security-sensitive, or risks shallow execution.
---

# Deepen Task (Deeper, Not Bigger)

Turn a surface-level or underspecified request into a rigorous, evidence-grounded brief **without inflating scope**. Depth means tighter root-cause grounding, sharper methods, and objective proof — never extra features or bonus deliverables.

## Core Invariant
- **Deeper $\neq$ Bigger:** Keep the exact target boundary of the user's request. Reject scope creep.
- **Inspect before prescribing:** Read the raw files/artifacts relevant to the domain before answering steps 1–4 so every point is grounded in this repository, not generic advice.

## 5-Step Protocol

Always deliver these five parts in order before executing or creating tickets:

### 1. Expert Blindspots (What a Top Practitioner Would Do That Wasn't Asked)
Identify 2–4 specific, high-leverage practices a senior specialist in this exact domain (security, Go backend, Vue/UnoCSS UI, agent harness, DB schema) would inspect or enforce here that the original prompt left unstated (e.g., blast radius on shared validators, XSS/injection vectors, 3-way adapter parity, race conditions, silent CSS typos).

### 2. Rawest Material (Primary Sources Over Digested Summaries)
Name the exact raw files, schemas, logs, diffs, or runtime specs to read first instead of relying on secondary summaries (`PROGRESS.md`, old `changelog.md`, or assumptions). Include exact repo paths (and line ranges when already known).

### 3. Specific Methods & Tools
Name the exact techniques, checks, queries, or repo tools to apply (e.g., cross-caller grep, `go test -race` against `127.0.0.1:5433`, `wails3 task check`, `bun test`, `sqlc generate`, live DOM geometry check via `preview_*`, contradiction matrix against `.routing/`).

### 4. Independent Proof of Correctness (Other Than You or Me)
Define 2–4 objective, reproducible external signals that falsifiably prove the work is right without relying on subjective opinion (exact command exit codes, zero-hit static greps, named negative/edge-case tests passing, dry-run verification against a live ticket or fixture).

### 5. Rewritten Prompt
Rewrite the user's request into a crisp, self-contained prompt that asks for **exactly** that depth within the original scope — ready to execute or turn directly into a ticket via [`ticket`](../ticket/SKILL.md).

## Integration with Router
- When triggered inside [`router`](../router/SKILL.md) Step 2, pause after Step 5 if any policy or scope decision remains open; once the user approves, translate the rewritten prompt directly into `task.md` (`Inputs` from Step 2, `Pitfalls` from Step 1, `spec.md` from Steps 3–4).
