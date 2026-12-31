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

The Helm chart is in `deploy/helm/docscout`, with values for `staging` and `prod`.

```bash
kind create cluster --name docscout
kubectl create namespace docscout-staging
DB_PASSWORD="$(openssl rand -hex 16)"
kubectl -n docscout-staging create secret generic database \
  --from-literal=password="$DB_PASSWORD" \
  --from-literal=url="postgres://docscout:$DB_PASSWORD@postgres:5432/docscout"

helm upgrade --install docscout deploy/helm/docscout -n docscout-staging \
  -f deploy/helm/docscout/values-staging.yaml --wait
kubectl -n docscout-staging create job scraper-manual --from=cronjob/scraper
kubectl -n docscout-staging port-forward service/api 8080:80
```

For production, use `docscout-prod` and `values-prod.yaml`.
CI lints the chart and validates the rendered manifests with kubeconform.

## Cleanup

```bash
# Deletes the kind cluster with all its workloads, secrets and data.
kind delete cluster --name docscout

# Removes the Docker Compose containers, network and database volume.
docker compose down -v
```

Images published to GHCR are not affected.

## GitOps with Argo CD

Argo CD watches `master` and deploys the chart to `staging` and `prod`.
Application definitions are in `deploy/argocd`.

```bash
kubectl apply -f deploy/argocd/
```

Each namespace needs its own `database` Secret. To release a version, change
`imageTag` in the environment's values file through a pull request: first
`values-staging.yaml`, then, after verification, `values-prod.yaml`.
Argo CD must be installed first (v3.6.7).

## End-to-end test

The `e2e` CI job creates a kind cluster, deploys the Helm chart with images
built from the commit, runs the scraper and queries `/search`.
It downloads the Helm documentation from GitHub, so an outage there can fail it.

## Post-merge verification

After `ci` succeeds on `master`, the `post-merge` workflow verifies the image
signatures, deploys the published images with Argo CD to a temporary kind
cluster and runs a smoke test. It detects problems but does not block them.
## Local environment with Terraform

Creates the kind cluster, ArgoCD, both namespaces and their database secrets.
It replaces the manual setup steps described above.

```bash
terraform -chdir=deploy/terraform init
terraform -chdir=deploy/terraform apply
kubectl apply -f deploy/argocd/
```

The state file holds the database passwords in plain text. It is ignored by Git.
Remove everything with `terraform -chdir=deploy/terraform destroy`.

Terraform also writes `deploy/terraform/docscout-config`, a kubeconfig with
admin credentials. It is ignored by Git and must never be committed.
