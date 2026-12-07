# go-todo

A todo-list REST API in Go, backed by PostgreSQL. It runs with Docker Compose on a single AWS EC2 instance behind Nginx with HTTPS. Terraform provisions the infrastructure, Ansible configures the server and deploys the app, and GitHub Actions runs CI/CD.

I built this to learn Docker Compose, Terraform, Ansible and CI/CD from scratch, following the roadmap.sh [Multi-Container Application](https://roadmap.sh/projects/multi-container-service) project. The project suggests Node.js and MongoDB; I used Go and PostgreSQL instead.

The AWS deployment has been torn down to save costs. Everything in this repo recreates it from scratch (see [Deploy from scratch](#deploy-from-scratch)).

## Architecture

```mermaid
flowchart LR
    U[Client] -->|HTTPS 443 / HTTP 80 → 301| N
    subgraph EC2 [EC2: Ubuntu 24.04, Docker Compose]
        N[Nginx<br/>TLS termination] -->|api:3000| A[Go API<br/>distroless]
        A --> D[(PostgreSQL 19<br/>named volume)]
        C[certbot.timer] -.renews.-> N
    end
    GH[GitHub Actions] -->|push image| H[Docker Hub]
    GH -->|OIDC → IAM role → SSM| EC2
    EC2 -->|pull image by SHA| H
    TF[Terraform] -.provisions.-> EC2
```

- Only Nginx publishes host ports (80, 443). The API and Postgres are reachable only on the internal Compose network.
- Port 22 is closed. All access, including Ansible from CI, goes through AWS Systems Manager (SSM).
- Each deploy is pinned to the git commit SHA, so rolling back means redeploying an older SHA.

## Tech choices

| Choice | Why |
|---|---|
| Go `net/http` (no framework) | Go 1.22+ routing patterns (`GET /todos/{id}`) cover everything this API needs. |
| `pgx` (no ORM) | I wanted to write the SQL myself: parameterized queries, `RETURNING`, single-statement updates and deletes. |
| Multi-stage build, distroless image | Static binary (`CGO_ENABLED=0`), no shell, runs as non-root, about 20 MB. |
| `GENERATED ALWAYS AS IDENTITY`, `TIMESTAMPTZ` | IDs can't be set manually, and timestamps are absolute moments, not wall-clock times. |
| SSM instead of SSH | No open port 22 and no SSH keys in CI. Access is controlled by IAM. |
| GitHub OIDC instead of AWS access keys | Each run gets short-lived credentials, and the trust policy only allows `main` of this repo. |
| Ansible Vault | Database credentials are encrypted in the repo. The vault password lives only in GitHub Secrets. |

## API

| Method | Path | Success | Errors |
|---|---|---|---|
| `GET` | `/todos` | `200` array (`[]` when empty), ordered by `id` | `500` |
| `POST` | `/todos` | `201` created todo | `400` invalid JSON / empty `title` |
| `GET` | `/todos/{id}` | `200` | `400` non-numeric id, `404` |
| `PUT` | `/todos/{id}` | `200` updated todo | `400` invalid JSON, missing `title` or `completed`, `404` |
| `DELETE` | `/todos/{id}` | `204` | `400`, `404` |
| `GET` | `/healthz` | `200 {"status":"ok"}` | `503` if the database is unreachable |

All responses are JSON. Errors look like `{"error":"Not Found","message":"ID not found"}`.

```bash
curl -X POST localhost:3000/todos -d '{"title":"buy milk"}'
curl -X PUT  localhost:3000/todos/1 -d '{"title":"buy milk","completed":true}'
```

> The API is unauthenticated on purpose (that's the project spec). Anyone can create or delete todos.

## Run locally

Requirements: Docker with the Compose plugin.

```bash
git clone https://github.com/ibrahim-baatiah/go-todo.git
cd go-todo

cat > .env <<'EOF'
POSTGRES_DB=todos
POSTGRES_USER=todo
POSTGRES_PASSWORD=change-me
EOF

docker compose -f compose.dev.yml up -d --build
curl localhost:3000/healthz
```

`compose.dev.yml` builds the image from source. `compose.prod.yml` pulls a pinned image from Docker Hub and adds Nginx.

Data lives in the `pgdata` named volume:
- `docker compose -f compose.dev.yml down` keeps your data.
- `down -v` deletes it.

Without Docker (Go 1.27+, a running Postgres):

```bash
DATABASE_URL='postgres://todo:change-me@localhost:5432/todos' go run .
```

The app exits with an error if `DATABASE_URL` isn't set. It creates its table on startup.

## Deploy from scratch

### Prerequisites

- An AWS account and a non-root IAM user for Terraform (`export AWS_PROFILE=...`).
- A domain you control.
- A Docker Hub account.

### 1. Infrastructure

```bash
cd infra
cp terraform.tfvars.example terraform.tfvars   # set ssh_key_path and my_ip_address
terraform init
terraform apply
terraform output ec2_public_ip
```

This creates:
- a VPC and public subnet
- a security group allowing only 80/443 in
- a `t3.small` Ubuntu 24.04 instance with IMDSv2 required and an SSM instance profile
- an Elastic IP
- the GitHub OIDC provider and deploy role
- the S3 bucket Ansible uses to move files over SSM

### 2. DNS

Point an A record for the domain at the Elastic IP.

### 3. GitHub secrets

| Secret | Value |
|---|---|
| `DOCKERHUB_USERNAME` | Docker Hub username |
| `DOCKERHUB_ACCESS_TOKEN` | Docker Hub access token (read/write), not the password |
| `AWS_ROLE_ARN` | ARN of the `github_action` role created by Terraform |
| `ANSIBLE_VAULT_PASSWORD` | Password for `ansible/group_vars/all/vault.yml` |

### 4. Deploy

Push to `main`. The pipeline builds the image, then Ansible:

1. installs Docker from Docker's apt repo and enables unattended upgrades
2. writes the Compose file, `.env` (mode 0600) and Nginx config
3. starts the stack
4. gets a Let's Encrypt certificate
5. switches Nginx to HTTPS

On a fresh server, Nginx starts with an HTTP-only config so certbot can complete the HTTP-01 challenge. After the certificate exists, Ansible renders the full HTTPS config and reloads Nginx.

Set `letsencrypt_staging: true` in `ansible/group_vars/all/vars.yml` while testing, so you don't hit Let's Encrypt's production rate limits.

## CI/CD

`.github/workflows/ci.yml`:

| Trigger | check | push | deploy |
|---|---|---|---|
| Pull request to `main` | ✅ | — | — |
| Push to `main` | ✅ | ✅ | ✅ |
| Manual (`workflow_dispatch`) | — | — | ✅ (with a given tag) |

- **check:** `gofmt` must report nothing, then `go vet` and `go build`.
- **push:** builds and pushes `ibrahim2122/go-todo:<git-sha>`, with GitHub Actions layer cache. PRs never push images.
- **deploy:**
  1. assumes the AWS role via OIDC
  2. validates the tag is a 40-character SHA
  3. runs the playbook over SSM
  4. curls `https://…/healthz` with certificate verification. The job fails if the app isn't healthy.

Locally, a git pre-commit hook blocks commits with unformatted Go code.

## Rollback

There's no automatic rollback. If a deploy fails the health check, the broken version stays live until I roll back.

1. GitHub → Actions → **CI pipeline** → **Run workflow**.
2. Enter the full SHA of the last good commit as `image_tag`.

The image is already on Docker Hub, so nothing is rebuilt. Ansible updates `IMAGE_TAG` in the server's `.env` and recreates the API container.

## Operations notes

- **Shutdown:** the API handles SIGTERM. It stops accepting connections, gives in-flight requests up to 8 s (under Docker's 10 s grace period), closes the DB pool, and exits 0. If draining times out, it exits 1.
- **Healthchecks:** the API container's healthcheck runs the binary itself (`/todo healthcheck`), because the distroless image has no curl or shell. The API starts only after Postgres passes `pg_isready`.
- **Nginx upstream:** resolved through Docker's DNS (`resolver 127.0.0.11 valid=10s`), so recreating the API container with a new IP doesn't break the proxy.
- **Nginx config mount:** the config folder is mounted, not a single file. Ansible replaces files atomically, which a single-file bind mount wouldn't pick up.
- **Certificate renewal:** handled by `certbot.timer`. A deploy hook reloads Nginx after renewal.
- **Server shell:** `aws ssm start-session --target <instance-id>`

## Security notes

- No SSH port. Postgres is never published to the host.
- Publishing a container port bypasses `ufw` (Docker manages iptables directly), so the security group is the real firewall.
- The OIDC trust policy is pinned to `repo:ibrahim-baatiah/go-todo:ref:refs/heads/main`. The deploy role can only start SSM sessions on this instance with the shell document, plus use its S3 bucket.
- No secrets in git: `.env`, `terraform.tfvars` and state files are gitignored; DB credentials are vault-encrypted.
- Membership in the `docker` group on the server is effectively root.

## Known limitations

- Single instance, single database, no backups.
- No automatic rollback on a failed health check.
- The Elastic IP lives in the same Terraform stack as the server, so `terraform destroy` releases it and DNS has to be updated by hand. In real production I'd move it into a separate long-lived stack and attach it with `aws_eip_association`.
- Terraform state is local (no remote backend or locking).
- Switching `letsencrypt_staging` from true to false on a server that already has a staging certificate does nothing, because certbot is skipped when a certificate exists. Remove the staging certificate first.
- `GET /todos` has no pagination.

## Repository layout

```
.
├── main.go, config/, store/, todo/   # Go API
├── Dockerfile, .dockerignore
├── compose.dev.yml, compose.prod.yml
├── nginx/default.conf.j2             # rendered by Ansible (HTTP-only until a cert exists)
├── infra/                            # Terraform (VPC, SG, EC2, EIP, IAM/OIDC, S3)
├── ansible/                          # dynamic EC2 inventory, playbook, vault
├── .github/workflows/ci.yml
└── race.bash                         # concurrency smoke test (run against `go run -race .`)
```
