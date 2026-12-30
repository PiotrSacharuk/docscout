# docscout

Search engine for the documentation of DevOps tools.

## Scope (v1)
- Fetch Helm documentation (Markdown files)
- Store it and expose a `/search` endpoint

## Running with Docker Compose

Create a `.env` file with `POSTGRES_PASSWORD=<your password>`, then:

```bash
docker compose up -d --build --wait
docker compose run --rm --build scraper
curl "http://localhost:8080/search?q=rollback"
```

## Image sizes

Multi-stage build with a distroless, non-root runtime image.

| Image   | Disk usage | Content size (compressed) |
|---------|------------|---------------------------|
| api     | 30.3 MB    | 8.79 MB                   |
| scraper | 30.8 MB    | 8.99 MB                   |

## Supply chain security

- `govulncheck` checks Go code and dependencies on every run.
- Trivy blocks publishing on fixable HIGH and CRITICAL vulnerabilities.
- GitHub Actions are pinned to commit SHAs and updated by Dependabot.
- Published images carry provenance and SBOM attestations. They show up as
  `unknown/unknown` in GHCR, which is expected.
- Images are signed by digest with cosign (keyless).

Verify an image (requires cosign):

```bash
cosign verify ghcr.io/piotrsacharuk/docscout-api:<commit-sha> \
  --certificate-identity https://github.com/PiotrSacharuk/docscout/.github/workflows/ci.yml@refs/heads/master \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## CI/CD pipeline

| Job     | Pull request              | Push to `master`             |
|---------|---------------------------|------------------------------|
| `test`  | format, vet, vulns, tests | format, vet, vulns, tests    |
| `image` | build and scan            | build, scan, publish, sign   |

Changes reach `master` only through pull requests with passing checks.
Images are tagged with the commit SHA: `ghcr.io/piotrsacharuk/docscout-<api|scraper>`.

## Running on kind

Requires `kind`, `kubectl` and `openssl`. Manifests are in `deploy/k8s`.

```bash
kind create cluster --name docscout
kubectl apply -f deploy/k8s/namespace.yaml

# The password lives only in the cluster, never in Git.
DB_PASSWORD="$(openssl rand -hex 16)"
kubectl -n docscout create secret generic database \
  --from-literal=password="$DB_PASSWORD" \
  --from-literal=url="postgres://docscout:$DB_PASSWORD@postgres:5432/docscout"

kubectl apply -f deploy/k8s/
kubectl -n docscout rollout status statefulset/postgres
kubectl -n docscout rollout status deployment/api

# Load the data without waiting for the nightly schedule.
kubectl -n docscout create job scraper-manual --from=cronjob/scraper
kubectl -n docscout wait --for=condition=complete job/scraper-manual --timeout=5m

kubectl -n docscout port-forward service/api 8080:80
```

In a second terminal: `curl "http://localhost:8080/search?q=rollback"`.

This PostgreSQL setup is for demonstration only: single replica, no backups.

## Cleanup

```bash
# Deletes the kind cluster with all its workloads, secrets and data.
kind delete cluster --name docscout

# Removes the Docker Compose containers, network and database volume.
docker compose down -v
```

Images published to GHCR are not affected.