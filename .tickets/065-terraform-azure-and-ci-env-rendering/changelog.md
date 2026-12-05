# 065 — Changelog

## Files Changed
- `infra/terraform/versions.tf` — Created Terraform `>= 1.5.0` and `azurerm ~> 4.0` provider config.
- `infra/terraform/variables.tf` — Created typed input variables (`subscription_id`, `dns_label`, VM/SSH/network defaults).
- `infra/terraform/cloud-init.yaml` — Created `#cloud-config` installing Docker, adding admin user to `docker` group, and preparing `/opt/palabrario`.
- `infra/terraform/main.tf` — Created Azure RG, VNet/Subnet, Static Standard Public IP, NSG (22/80/443), NIC, and Ubuntu 24.04 LTS VM.
- `infra/terraform/outputs.tf` — Exported `resource_group_name`, `public_ip`, `fqdn`, `app_url`, and `ssh_command`.
- `infra/terraform/terraform.tfvars.example` — Created placeholder tfvars template without secrets.
- `.github/workflows/deploy.yml` — Added `environment: production`, `--exclude='infra'`, atomic SSH stdin `.env` rendering, and `vars.PUBLIC_BASE_URL` smoke check.
- `.gitignore` — Added Terraform ignore rules (`**/.terraform/`, `*.tfstate*`, `*.tfvars`, `!*.tfvars.example`, `crash.log`, `override.tf*`).
- `.routing/AZURE-DEPLOY.md` — Updated runbook (45 lines) covering Terraform provisioning, GitHub `production` environment setup, secret rotation, and teardown.

## Verification
- `terraform fmt -check -recursive infra/terraform` -> exit `0` (all Terraform files formatted).
- `terraform -chdir=infra/terraform init -backend=false` + `terraform -chdir=infra/terraform validate` -> exit `0` (`Success! The configuration is valid.`), followed by removing `.terraform/` and `.terraform.lock.hcl`.
- `bun -e "const fs=require('fs'); Bun.YAML.parse(fs.readFileSync('infra/terraform/cloud-init.yaml','utf8'))"` -> exit `0` (`cloud-init ok`).
- `bun -e "const fs=require('fs'); Bun.YAML.parse(fs.readFileSync('.github/workflows/deploy.yml','utf8'))"` -> exit `0` (`deploy.yml ok`).
- `(Get-Content .routing/AZURE-DEPLOY.md).Count` -> `45` (`<= 90` lines).
- `Select-String -Path infra/terraform/* -Pattern "JWT_SECRET|PGPASSWORD|BOOTSTRAP_ADMIN_PASSWORD"` -> exit `0`, zero matches.
- `git log -n 1 --oneline` -> `c0c68ba` (unchanged); no files touched outside Scope.

## Proposals / Issues
- None.
