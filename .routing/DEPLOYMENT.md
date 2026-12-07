# DEPLOYMENT

Canonical deployment, cloud provisioning, CI/CD, and mobile release guide for **Palabrario** (for both human operators and agents). Local dev, ports, and test commands live in [INFRASTRUCTURE.md](INFRASTRUCTURE.md).

## 1. Topology & Tech Stack

```text
Browser / iPhone PWA / Android APK / Wails Desktop
        │  HTTPS (:443) + WSS (/ws/*)
        ▼
Azure Ubuntu 24.04 VM (Standard_B1ms / B2s, Static IP + Azure FQDN)
  └── Docker Compose (/opt/palabrario)
        ├── caddy:2-alpine        :80 / :443 (auto Let's Encrypt TLS, SPA + reverse proxy)
        ├── core-service          127.0.0.1:8000 (Go 1.25, Chi v5, sqlc, pgxpool)
        ├── realtime-service      127.0.0.1:8001 (Go 1.25, Gorilla WebSocket Arena)
        ├── image-service         127.0.0.1:8002 (Go 1.25, WebP uploads → image_uploads volume)
        └── postgres:17-alpine    127.0.0.1:5432 (clean SCHEMA_FINAL.sql → postgres_data volume)
```

- **IaC:** Terraform (`>= 1.5.0`, `hashicorp/azurerm ~> 4.0`) + `cloud-init` (provisions VM, VNet, NSG `22/80/443`, Static IP + FQDN, Docker, `/opt/palabrario`).
- **CI/CD:** GitHub Actions (`ci.yml`, `deploy.yml`, `desktop-release.yml`, `mobile-release.yml`) with GitHub `production` Environment Secrets/Variables (zero manual `.env` SSH editing).
- **Clients:** Portable Windows `.exe` (`desktop-release.yml`, baked-in `defaultServerURL`), Android `.apk` (`mobile-release.yml`, `@capacitor/android`), and iPhone standalone Home Screen PWA (`manifest.webmanifest`). Pushing a `v*` tag attaches both `.exe` and `.apk` to a GitHub Release automatically.

## 2. File Ownership Map

| Path | Responsibility | Notes |
| :--- | :--- | :--- |
| [`infra/terraform/versions.tf`](../infra/terraform/versions.tf) | Terraform & `azurerm ~> 4.0` provider config | Binds `subscription_id = var.subscription_id` |
| [`infra/terraform/variables.tf`](../infra/terraform/variables.tf) | Typed IaC inputs (`dns_label`, `vm_size`, etc.) | Never store app secrets here |
| [`infra/terraform/main.tf`](../infra/terraform/main.tf) | RG, VNet, Subnet, NSG (`22/80/443`), Static IP, Ubuntu 24.04 VM | Password auth disabled; SSH key only |
| [`infra/terraform/cloud-init.yaml`](../infra/terraform/cloud-init.yaml) | First-boot install of Docker, `rsync`, and `/opt/palabrario` | Rendered via `templatefile()` |
| [`infra/terraform/outputs.tf`](../infra/terraform/outputs.tf) | Exports `public_ip`, `fqdn`, `app_url`, `ssh_command` | Used to populate GitHub `production` env |
| [`infra/terraform/terraform.tfvars.example`](../infra/terraform/terraform.tfvars.example) | Local tfvars template | Copy to gitignored `terraform.tfvars` |
| [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) | PR/push validation (`main`) | Postgres 17 + Go `-race`, `bun test`, `vue-tsc`, `vite build`, BFF tests, `docker compose build` |
| [`.github/workflows/deploy.yml`](../.github/workflows/deploy.yml) | Azure VM deploy (`workflow_dispatch` / `v*` tag) | Builds `dist`, `rsync`s, renders `/opt/palabrario/.env` (`0600`), rebuilds stack + force-recreates `caddy`, auto-runs `goose` migrations on `core-service` boot, runs `smoke.sh` |
| [`.github/workflows/desktop-release.yml`](../.github/workflows/desktop-release.yml) | Portable Windows `Palabrario-windows-amd64.exe` | Cross-compiles Wails v3 (`CGO_ENABLED=0`) with `-X main.defaultServerURL=` from `vars.PUBLIC_BASE_URL`; attaches to GitHub Release on `v*` tags |
| [`.github/workflows/mobile-release.yml`](../.github/workflows/mobile-release.yml) | On-demand Android `Palabrario.apk` build | Generates `android/` in CI using `vars.PUBLIC_BASE_URL`; attaches to GitHub Release on `v*` tags |
| [`Dockerfile`](../Dockerfile) & [`.dockerignore`](../.dockerignore) | Unified multi-stage Go 1.25 image (`ARG SERVICE`) | Non-root `appuser` on `alpine:3.21`; copies `pkg/`, `sql/migrations/` (embedded `goose` SQL), and `${SERVICE}/` |
| [`docker-compose.yml`](../docker-compose.yml) & [`Caddyfile`](../Caddyfile) | Container stack & single-origin HTTPS gateway | `/api/*` → core, `/ws/*` → realtime, `/uploads/*` → image, `/*` → SPA |
| [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql) + [`sql/migrations/`](../sql/migrations/) vs [`sql/seed_dev.sql`](../sql/seed_dev.sql) | Prod clean schema & embedded `goose` migrations vs dev/test fixtures | Prod mounts only `SCHEMA_FINAL.sql` on fresh DBs; `core-service` automatically runs idempotent `pressly/goose/v3` migrations (`goose_db_version`) on every startup |
| [`core-service/internal/service/bootstrap.go`](../core-service/internal/service/bootstrap.go) | One-time empty-DB initial `ADMIN` creation | Runs only in `production` when 0 active admins exist |
| [`scripts/smoke.sh`](../scripts/smoke.sh) | Post-deploy HTTP smoke test | Verifies `GET /`, `GET /api/v1/regions`, and optional JWT sign-in + `/me` |

## 3. Sequential Deployment Flow

1. **Continuous Integration (`ci.yml`):** Triggers on every push/PR to `main`. Runs 3 jobs: `backend` (Postgres 17 + `go vet` + Go `-race`), `frontend-and-bff` (73 `bun test`, `vue-tsc`, `vite build`, 23 BFF Go `-race` tests), and `fullstack-e2e` (full `docker compose up -d --build` + `sql/seed_dev.sql` + `scripts/smoke.sh` + 19 `chromedp` E2E tests against live Caddy `:8080`).
2. **Infrastructure Provisioning (`infra/terraform/`):** Human runs `terraform apply` locally against Azure. Terraform creates networking, Static IP + `<dns_label>.<region>.cloudapp.azure.com` FQDN, NSG (`22/80/443`), and Ubuntu 24.04 VM; `cloud-init.yaml` installs Docker, `rsync`, and `/opt/palabrario`.
3. **Production Deployment (`deploy.yml`):** Triggered via `workflow_dispatch` or `v*` tag under GitHub `production` Environment:
   - Installs Bun deps and builds `app/frontend/dist` (`VITE_API_MODE=http`).
   - Configures SSH deploy key and `rsync --delete`s repo + `dist` to `/opt/palabrario/` (excluding `.git`, `.env`, `node_modules`, `infra`, `.tickets`, `.routing`, `.agents`, `.github`, `Vagrantfile`, `Taskfile.yml`, etc.).
   - Validates required secrets/vars and streams `/opt/palabrario/.env` atomically over SSH stdin (`umask 077`, `chmod 600`, `mv .env.tmp .env`).
   - Runs `docker compose up -d --build --remove-orphans && docker compose up -d --force-recreate caddy` (Postgres initializes empty schema on fresh VMs; `core-service` runs embedded idempotent `pressly/goose/v3` migrations automatically and bootstraps the first `ADMIN` if none exists; Caddy refreshes config/static mounts and obtains Let's Encrypt TLS automatically).
   - Executes `bash scripts/smoke.sh "$PUBLIC_BASE_URL"` (`/` + `/api/v1/regions`).
4. **Client Distribution (`workflow_dispatch` or `v*` tag Release):**
   - **Windows Desktop:** Run `desktop-release.yml` (or push `v*` tag) → downloads portable `Palabrario-windows-amd64.exe` pre-pointed at `https://<fqdn>` (double-click to run; `PALABRARIO_SERVER_URL` still overrides locally).
   - **Android:** Run `mobile-release.yml` (or push `v*` tag) → downloads `Palabrario.apk` pre-pointed at `https://<fqdn>`.
   - **iPhone:** Open `https://<fqdn>` in Safari → Share → **Add to Home Screen** (standalone PWA via `manifest.webmanifest`).

## 4. Environment & Secrets Contract

| Name | Where Configured | Req | Default / Example | Rotation / Lifecycle |
| :--- | :--- | :---: | :--- | :--- |
| `subscription_id` | Local `infra/terraform/terraform.tfvars` | Yes | `az account show --query id -o tsv` | Local only (gitignored) |
| `dns_label` | Local `infra/terraform/terraform.tfvars` | Yes | `palabrario-<name>` (lowercase) | Changing replaces DNS label |
| `location` / `vm_size` | Local `infra/terraform/terraform.tfvars` | No | `eastus` / `Standard_B1ms` | Resize/recreate via Terraform |
| `AZURE_HOST` | GitHub `production` **Secret** | Yes | Terraform `fqdn` output | Update if VM FQDN changes |
| `AZURE_USER` | GitHub `production` **Secret** | Yes | `azureuser` | Matches `admin_username` |
| `AZURE_SSH_KEY` | GitHub `production` **Secret** | Yes | Contents of `~/.ssh/palabrario_azure` | Rotate keypair in Terraform + GitHub |
| `PGPASSWORD` | GitHub `production` **Secret** | Yes | Strong random password | **Must run `ALTER USER` in Postgres** before updating |
| `JWT_SECRET` | GitHub `production` **Secret** | Yes | Random `>= 32` chars | Update secret → re-run `deploy.yml` (invalidates active sessions) |
| `BOOTSTRAP_ADMIN_PASSWORD` | GitHub `production` **Secret** | 1st boot | Strong `12–72` bytes | **Delete after first boot** → re-run `deploy.yml` |
| `PUBLIC_BASE_URL` | GitHub `production` **Variable** | Yes | `https://<fqdn>` | Used by `image-service`, CORS default, and `smoke.sh` |
| `CADDY_SITE` | GitHub `production` **Variable** | Yes | `<fqdn>` (no `https://`) | Controls Caddy Let's Encrypt domain |
| `BOOTSTRAP_ADMIN_EMAIL` | GitHub `production` **Variable** | 1st boot | `admin@yourdomain.com` | Only emitted in `.env` when `BOOTSTRAP_ADMIN_PASSWORD` is non-empty |
| `BOOTSTRAP_ADMIN_NAME` | GitHub `production` **Variable** | No | `Palabrario Admin` | Only emitted when `BOOTSTRAP_ADMIN_PASSWORD` is non-empty |
| `CORS_ALLOWED_ORIGINS` | GitHub `production` **Variable** | No | `${PUBLIC_BASE_URL},https://localhost,http://localhost,capacitor://localhost,wails://wails.localhost` | Override only if adding custom web origins |
| `PGUSER` / `PGDATABASE` / `PGPORT` / `MAX_FILE_SIZE_MB` | GitHub `production` **Variables** | No | `postgres` / `palabrario` / `5432` / `5` | Standard defaults |
| `ENVIRONMENT`, `CADDY_HTTP_PORT`, `CADDY_HTTPS_PORT`, `INTERNAL_BIND_HOST` | Fixed by `deploy.yml` | Auto | `production`, `80`, `443`, `127.0.0.1` | Never overridden manually |

## 5. Human Operator Runbook

### Day 0 — Provision Azure VM (Once)
```bash
ssh-keygen -t ed25519 -C "palabrario-deploy" -f ~/.ssh/palabrario_azure -N ""
az login
cd infra/terraform
cp terraform.tfvars.example terraform.tfvars   # set subscription_id and unique dns_label
terraform init
terraform apply                                # note fqdn and app_url outputs
```

### Day 1 — Configure GitHub `production` Environment & Deploy
1. In GitHub **Settings → Environments → `production`**, add the Secrets and Variables from Section 4.
2. Run **Actions → Deploy to Azure VM → Run workflow** (or push tag `v1.0.0`).
3. Verify the site opens at `https://<fqdn>` and sign in with your bootstrapped admin credentials (DB starts clean with `regions` and `achievements` only).
4. **Post-boot hardening:** Delete `BOOTSTRAP_ADMIN_PASSWORD` from GitHub `production` Secrets and re-run **Deploy to Azure VM** (zero SSH required; `BOOTSTRAP_ADMIN_EMAIL` can safely stay in Variables).

### Day N — Secret Rotation & Teardown
- **Rotate `JWT_SECRET` (zero SSH):** Edit `JWT_SECRET` in GitHub `production` Secrets → re-run **Deploy to Azure VM**. Containers recreate automatically with the new key.
- **Stop Azure spend (`terraform destroy`):** Destroying the VM **permanently deletes** Docker volumes (`postgres_data` and `image_uploads`) on the VM OS disk. Back up PostgreSQL (`pg_dump`) and uploads before running `terraform destroy`.

## 6. Harness Invariants (Agent Guardrails)

- **Zero app secrets in Terraform:** Never put `JWT_SECRET`, `PGPASSWORD`, or `BOOTSTRAP_ADMIN_PASSWORD` in `infra/terraform/*` (Terraform stores values in plaintext state files).
- **Zero secret interpolation in workflow `run:` scripts:** Always bind `${{ secrets.* }}` via step `env:` and reference `"$VAR"` in Bash to prevent shell injection and log leaks.
- **Keep `SCHEMA_FINAL.sql` production-clean:** Never add demo accounts (`palabrario.org`, `password123`) or sample words/decks to `SCHEMA_FINAL.sql`; put dev/test fixtures exclusively in `sql/seed_dev.sql`.
- **Keep `postgres` single-file in `docker-compose.yml`:** Only `postgres-test` and `ci.yml` load `sql/seed_dev.sql`; production `postgres` mounts only `SCHEMA_FINAL.sql`.
- **Guard `BOOTSTRAP_ADMIN_*` as a unit in `deploy.yml`:** Emit `BOOTSTRAP_ADMIN_EMAIL`/`NAME`/`PASSWORD` only when `BOOTSTRAP_ADMIN_PASSWORD` is non-empty so post-boot secret deletion never breaks `validateBootstrapCredentials`.
- **Never commit local state or secrets:** `.env`, `*.tfstate*`, `*.tfvars`, and `**/.terraform/` stay strictly gitignored.
