# 058 — Spec: Rewrite README.md (Direct, Accurate, Zero AI Slop)

- [x] `README.md` starts with `# Palabrario` and is between 80 and 180 lines.
- [x] Static grep on `README.md` returns `0` matches for `shields\.io|local-app|packages/ui|\.context/|AGENT_WORKFLOW|Single Source of Truth|Polymorphic Client|100% Complete`.
- [x] Static grep on `README.md` returns `0` emoji characters (`[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}]`).
- [x] Every relative markdown link in `README.md` resolves to an existing file on disk (`0` broken links).
- [x] `git diff --name-only` for this ticket touches only `README.md`, and `git log -n 1 --oneline` is unchanged (`51ca36d`, no unauthorized commits).
- [x] `.tickets/058-rewrite-readme-no-slop/changelog.md` exists and is concise (<= 30 lines).
