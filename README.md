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
