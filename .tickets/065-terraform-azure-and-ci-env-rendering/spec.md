# 065 — Acceptance Spec

## Terraform Validation & Formatting
- [x] `terraform fmt -check -recursive infra/terraform` exits `0`.
- [x] `terraform -chdir=infra/terraform init -backend=false && terraform -chdir=infra/terraform validate` exits `0`.
- [x] All 6 Terraform files exist: `infra/terraform/{versions.tf,variables.tf,main.tf,outputs.tf,cloud-init.yaml,terraform.tfvars.example}`.
- [x] `infra/terraform/cloud-init.yaml` starts with `#cloud-config` and parses as valid YAML (`bun -e "const fs=require('fs'); Bun.YAML.parse(fs.readFileSync('infra/terraform/cloud-init.yaml','utf8'))"`) with exit `0`.
- [x] `infra/terraform/main.tf` defines `azurerm_resource_group`, `azurerm_virtual_network`, `azurerm_subnet`, `azurerm_public_ip` (Static + Standard + `domain_name_label`), `azurerm_network_security_group` (ports `22`, `80`, `443`), `azurerm_network_interface`, `azurerm_network_interface_security_group_association`, and `azurerm_linux_virtual_machine` (`disable_password_authentication = true`, Ubuntu 24.04 LTS, `custom_data`).

## Security & Secret Hygiene
- [x] Zero occurrences of `JWT_SECRET`, `PGPASSWORD`, or `BOOTSTRAP_ADMIN_PASSWORD` anywhere under `infra/terraform/`.
- [x] `.github/workflows/deploy.yml` parses as valid YAML (`bun -e "const fs=require('fs'); Bun.YAML.parse(fs.readFileSync('.github/workflows/deploy.yml','utf8'))"`) with exit `0`.
- [x] `.github/workflows/deploy.yml` declares `environment: production`, excludes `infra` in `rsync`, passes all secrets via `env:` (zero `${{ secrets.` interpolated inside `run:` blocks), validates required vars/secrets, writes `/opt/palabrario/.env` atomically with `umask 077` + `chmod 600`, and omits `BOOTSTRAP_ADMIN_PASSWORD=` when empty.
- [x] `.gitignore` ignores `**/.terraform/`, `*.tfstate`, `*.tfstate.*`, `*.tfvars`, and keeps `!*.tfvars.example`.

## Documentation & Scope Hygiene
- [x] `.routing/AZURE-DEPLOY.md` exists, is `<= 90` lines, and documents `terraform init` / `terraform apply`, GitHub `production` Environment Secrets & Variables, `JWT_SECRET` rotation, and `terraform destroy`.
- [x] `git status --short` contains no untracked files outside `Scope` (in particular no `infra/terraform/.terraform.lock.hcl` or `*.tfstate`) and `git log -n 1 --oneline` HEAD is unchanged (`c0c68ba`).
- [x] `.tickets/065-terraform-azure-and-ci-env-rendering/changelog.md` exists and records files changed and verification exit codes.
