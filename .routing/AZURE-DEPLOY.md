# Palabrario — Azure Student VM Deployment Runbook

## 1. Generate Deploy SSH Key & Authenticate Azure CLI
```bash
ssh-keygen -t ed25519 -C "palabrario-deploy" -f ~/.ssh/palabrario_azure -N ""
az login
```
Keep `~/.ssh/palabrario_azure` private (for GitHub Secret `AZURE_SSH_KEY`). Terraform installs `~/.ssh/palabrario_azure.pub` on the VM.

## 2. Provision VM via Terraform (`infra/terraform`)
```bash
cd infra/terraform
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars: set subscription_id and a unique lowercase dns_label
terraform init
terraform apply
```
Terraform provisions an Ubuntu 24.04 LTS VM (`Standard_B1ms` default), static public IP + Azure FQDN, NSG (TCP `22`, `80`, `443`), Docker via `cloud-init.yaml`, and `/opt/palabrario`. Note the `fqdn` and `app_url` outputs.

## 3. Configure GitHub `production` Environment
In **Settings → Environments → `production`**, configure:

**Secrets** (`secrets.*`):
- `AZURE_HOST`: Terraform `fqdn` output (`<dns_label>.<region>.cloudapp.azure.com`)
- `AZURE_USER`: `azureuser` (or your `admin_username`)
- `AZURE_SSH_KEY`: full contents of `~/.ssh/palabrario_azure`
- `PGPASSWORD`: strong PostgreSQL password
- `JWT_SECRET`: random secret (`>= 32` chars)
- `BOOTSTRAP_ADMIN_PASSWORD`: initial admin password (`>= 12` chars; remove after first boot)

**Variables** (`vars.*`):
- `PUBLIC_BASE_URL`: `https://<dns_label>.<region>.cloudapp.azure.com`
- `CADDY_SITE`: `<dns_label>.<region>.cloudapp.azure.com`
- `BOOTSTRAP_ADMIN_EMAIL`: initial admin email (optional)
- `BOOTSTRAP_ADMIN_NAME`: initial admin display name (optional)
- Optional overrides: `PGUSER` (`postgres`), `PGDATABASE` (`palabrario`), `PGPORT` (`5432`), `MAX_FILE_SIZE_MB` (`5`), `CORS_ALLOWED_ORIGINS`

## 4. Deploy & Post-Boot Hardening
1. Run **Deploy to Azure VM** (`workflow_dispatch`) or push a `v*` tag (`git tag v1.0.0 && git push origin v1.0.0`).
2. `deploy.yml` builds `app/frontend/dist`, rsyncs to `/opt/palabrario/` (excluding `infra` and repo tooling), atomically renders `/opt/palabrario/.env` (`chmod 600`) over SSH stdin, runs `docker compose up -d --build --remove-orphans`, and runs `scripts/smoke.sh "$PUBLIC_BASE_URL"`.
3. Production PostgreSQL starts clean with only reference `regions` and `achievements` (zero demo accounts or sample words); `core-service` creates the initial `ADMIN` account on first boot.
4. After first successful boot, **delete `BOOTSTRAP_ADMIN_PASSWORD`** from GitHub `production` Secrets and re-run **Deploy to Azure VM**. Removing `BOOTSTRAP_ADMIN_PASSWORD` is safe even if `BOOTSTRAP_ADMIN_EMAIL` remains in Variables: `deploy.yml` omits all `BOOTSTRAP_ADMIN_*` lines when the password secret is empty.

## 5. Secret Rotation & Teardown
- **Rotate `JWT_SECRET` (zero SSH):** Update `JWT_SECRET` in GitHub `production` Secrets and re-run **Deploy to Azure VM**; CI re-renders `/opt/palabrario/.env` and recreates containers.
- **Teardown caveat:** `terraform destroy` deletes the VM and its OS disk, which **permanently wipes** Docker volumes (`postgres_data` and `image_uploads`). Back up data before destroying.
