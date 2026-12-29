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
