# 065 — Terraform Azure VM provisioning and zero-SSH CI `.env` rendering

| Field | Value |
| :--- | :--- |
| **ID** | `065` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking) |
| **Role** | Infrastructure & CI/CD Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `infra/terraform/versions.tf` (create)
- `infra/terraform/variables.tf` (create)
- `infra/terraform/main.tf` (create)
- `infra/terraform/outputs.tf` (create)
- `infra/terraform/cloud-init.yaml` (create)
- `infra/terraform/terraform.tfvars.example` (create)
- `.github/workflows/deploy.yml` (edit)
- `.gitignore` (edit)
- `.routing/AZURE-DEPLOY.md` (edit)
- `.tickets/065-terraform-azure-and-ci-env-rendering/changelog.md` (create)

Must not touch:
- Any file outside the list above; no Go application code (`core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/`), no `docker-compose.yml`, no `Caddyfile`, no `app/frontend/`.
- **Do not run `terraform apply` or touch live Azure resources.** Only run local validation (`terraform fmt`, `terraform init -backend=false`, `terraform validate`).
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [.github/workflows/deploy.yml](../../.github/workflows/deploy.yml)
- [.env.example](../../.env.example)
- [docker-compose.yml](../../docker-compose.yml)
- [.gitignore](../../.gitignore)
- [.routing/AZURE-DEPLOY.md](../../.routing/AZURE-DEPLOY.md)

## Task
1. Create `infra/terraform/versions.tf`:
   - Set `required_version = ">= 1.5.0"`.
   - Declare `azurerm` (`hashicorp/azurerm`, `version = "~> 4.0"`).
   - Configure `provider "azurerm"` with `features {}` and `subscription_id = var.subscription_id`.
2. Create `infra/terraform/variables.tf` with typed variables and descriptions:
   - `subscription_id` (`string`, required)
   - `dns_label` (`string`, required — Azure public IP DNS name label, lowercase alphanumeric/hyphens)
   - `project_name` (`string`, default `"palabrario"`)
   - `location` (`string`, default `"eastus"`)
   - `vm_size` (`string`, default `"Standard_B1ms"`)
   - `admin_username` (`string`, default `"azureuser"`)
   - `ssh_public_key_path` (`string`, default `"~/.ssh/palabrario_azure.pub"`)
   - `ssh_allowed_cidr` (`string`, default `"*"`)
3. Create `infra/terraform/cloud-init.yaml`:
   - Start with `#cloud-config`.
   - Set `package_update: true` and `packages: [ca-certificates, curl, rsync]`.
   - Under `runcmd`, install Docker (`curl -fsSL https://get.docker.com | sh`), add `${admin_username}` to the `docker` group (`usermod -aG docker ${admin_username}`), enable and start Docker (`systemctl enable --now docker`), and create `/opt/palabrario` owned by `${admin_username}:${admin_username}`.
4. Create `infra/terraform/main.tf`:
   - Provision `azurerm_resource_group` (`rg-${var.project_name}-prod`), `azurerm_virtual_network` (`10.0.0.0/16`), `azurerm_subnet` (`10.0.1.0/24`), `azurerm_public_ip` (`allocation_method = "Static"`, `sku = "Standard"`, `domain_name_label = var.dns_label`), `azurerm_network_security_group` with 3 inbound Allow TCP rules (`AllowSSH` port `22` priority `100` from `var.ssh_allowed_cidr`, `AllowHTTP` port `80` priority `110` from `*`, `AllowHTTPS` port `443` priority `120` from `*`), `azurerm_network_interface`, `azurerm_network_interface_security_group_association`, and `azurerm_linux_virtual_machine`.
   - VM config: `size = var.vm_size`, `admin_username = var.admin_username`, `disable_password_authentication = true`, `admin_ssh_key` reading `trimspace(file(pathexpand(var.ssh_public_key_path)))`, `os_disk` (`caching = "ReadWrite"`, `storage_account_type = "Standard_LRS"`, `disk_size_gb = 30`), Ubuntu 24.04 LTS (`Canonical`, `ubuntu-24_04-lts`, `server`, `latest`), and `custom_data = base64encode(templatefile("${path.module}/cloud-init.yaml", { admin_username = var.admin_username }))`.
5. Create `infra/terraform/outputs.tf` exporting `resource_group_name`, `public_ip`, `fqdn`, `app_url` (`"https://${azurerm_public_ip.main.fqdn}"`), and `ssh_command`.
6. Create `infra/terraform/terraform.tfvars.example` with clear placeholder values for `subscription_id`, `dns_label`, `location`, `vm_size`, and `ssh_public_key_path` (zero real secrets).
7. Update `.github/workflows/deploy.yml`:
   - Add `environment: production` to the `deploy` job.
   - Add `--exclude='infra'` to the `rsync` command so Terraform files are not copied to the VM.
   - Add a `Render production .env on Azure VM` step right after `Sync repository and dist to Azure VM` and right before `Start or update containers on Azure VM`:
     - Validate that required env inputs `PGPASSWORD`, `JWT_SECRET`, `CADDY_SITE`, and `PUBLIC_BASE_URL` are non-empty (fail fast with `exit 1` if missing).
     - Stream the rendered `.env` content over SSH stdin (never echo secrets to logs) into `/opt/palabrario/.env.tmp` with `umask 077`, `chmod 600 /opt/palabrario/.env.tmp`, and `mv /opt/palabrario/.env.tmp /opt/palabrario/.env`.
     - Render: `ENVIRONMENT=production`, `PGUSER` (default `postgres`), `PGPASSWORD`, `PGDATABASE` (default `palabrario`), `PGPORT` (default `5432`), `JWT_SECRET`, `PUBLIC_BASE_URL`, `CORS_ALLOWED_ORIGINS` (default `${PUBLIC_BASE_URL},https://localhost,http://localhost,capacitor://localhost,wails://wails.localhost`), `MAX_FILE_SIZE_MB` (default `5`), `CADDY_SITE`, `CADDY_HTTP_PORT=80`, `CADDY_HTTPS_PORT=443`, `INTERNAL_BIND_HOST=127.0.0.1`, plus optional `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, and `BOOTSTRAP_ADMIN_NAME` lines **only when non-empty**.
   - Update `Run live smoke check` to use `vars.PUBLIC_BASE_URL` (no duplicate `APP_URL` secret needed).
8. Update `.gitignore` to add a Terraform section ignoring `**/.terraform/`, `*.tfstate`, `*.tfstate.*`, `*.tfvars`, `!*.tfvars.example`, `crash.log`, `override.tf`, and `override.tf.json`.
9. Update `.routing/AZURE-DEPLOY.md` (concise, <= 90 lines) to document the automated workflow:
   - Step 1: Generate SSH key + `az login`
   - Step 2: Provision VM via `infra/terraform` (`terraform init` + `terraform apply`)
   - Step 3: Configure GitHub `production` Environment Secrets & Variables (exact list matching `deploy.yml`)
   - Step 4: Run `Deploy to Azure VM` workflow + remove `BOOTSTRAP_ADMIN_PASSWORD` from GitHub Secrets after first boot
   - Step 5: Rotating `JWT_SECRET` (update secret + re-run workflow, zero SSH) and `terraform destroy` caveat (wipes `postgres_data` and `image_uploads` volumes).
10. Run `terraform fmt -recursive infra/terraform`, `terraform -chdir=infra/terraform init -backend=false`, and `terraform -chdir=infra/terraform validate`, then remove `infra/terraform/.terraform` and `infra/terraform/.terraform.lock.hcl`? No — keep `.terraform.lock.hcl` only if needed, or better: remove `.terraform/` directory (it is gitignored anyway) and do not leave untracked provider binaries; `.terraform.lock.hcl` is optional — let's **not** commit `.terraform.lock.hcl` unless listed in Scope, so remove `infra/terraform/.terraform` and `infra/terraform/.terraform.lock.hcl` after `terraform validate` succeeds so `git status` stays strictly within `Scope`.

## Pitfalls & Non-Goals
- Do not put `JWT_SECRET`, `PGPASSWORD`, or any application secrets inside Terraform variables or `cloud-init.yaml`.
- Do not echo secret values in `deploy.yml`; use `env:` bindings + `printf` piped directly to `ssh ... "umask 077 && cat > /opt/palabrario/.env.tmp && chmod 600 /opt/palabrario/.env.tmp && mv /opt/palabrario/.env.tmp /opt/palabrario/.env"`.
- In `deploy.yml`, never use `<<EOF` with unescaped `${{ secrets.* }}` directly inside the `run:` script body (shell injection risk); always pass secrets/vars via step `env:` and reference `"$VAR"` in bash.
- Do not leave `.terraform.lock.hcl` behind outside `Scope`.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/065-terraform-azure-and-ci-env-rendering/changelog.md` (max ~40 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary.
- **Proposals / Issues:** any blockers or notes.
