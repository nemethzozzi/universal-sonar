# Universal Sonar

Zero-Configuration SonarQube Analysis for Web Projects.

Universal Sonar wraps the official `sonar-scanner` CLI with a deterministic Go detection and configuration engine packaged as a lightweight Docker image. Mount any supported repository read-only (`/app:ro`) and run an analysis without manually maintaining `sonar-project.properties`.

## Supported Technologies

- **Languages & Package Managers:** JavaScript, TypeScript (`npm`, `pnpm`, `yarn`, `bun`), Python, PHP (`composer`), Go
- **Frontend & Full-stack Frameworks:** React, Next.js, Vue / Nuxt, Angular, Svelte / SvelteKit, Astro, Remix, Solid
- **Backend Frameworks:** Django, FastAPI, Flask, Litestar, Tornado, aiohttp, Sanic, NestJS, AdonisJS, Express, Fastify, Hono, Koa, Elysia, Laravel, Symfony
- **Multi-stack Repositories:** Automatically detects root and sub-applications (up to depth 3, e.g., `frontend/` + `api/`, `services/*`, `apps/*`) into a unified SonarQube configuration
- **Coverage & Tests (read-only):** Vitest, Jest, Karma, Playwright, Cypress, Mocha, Pytest, PHPUnit, Go test; attaches existing `lcov.info`, `coverage.xml`, `clover.xml`, and `coverage.out` reports without executing untrusted project code

## Quick Start

### 1. Build Locally (or Pull from GHCR)

```bash
docker build -t universal-sonar:latest .
# Once published:
# docker pull ghcr.io/nemethzozzi/universal-sonar:latest
```

### 2. Inspect Detection Only (`detect` / `--dry-run`)

```bash
docker run --rm -v "$PWD:/app:ro" universal-sonar:latest detect /app
docker run --rm -v "$PWD:/app:ro" universal-sonar:latest detect /app --json
docker run --rm -e DRY_RUN=true -v "$PWD:/app:ro" universal-sonar:latest
```

### 3. Standalone Mode (Existing SonarQube Server)

```bash
docker run --rm --network host \
  -v "$PWD:/app:ro" \
  -e SONAR_HOST_URL="http://localhost:9007" \
  -e SONAR_TOKEN="$SONAR_TOKEN" \
  universal-sonar:latest --quality-gate
```

Or via Compose:

```bash
SONAR_HOST_URL=http://localhost:9007 SONAR_TOKEN="$SONAR_TOKEN" PROJECT_DIR="$PWD" \
  docker compose -f docker/compose/standalone.yaml run --rm universal-sonar
```

### 4. Full-Stack Mode (SonarQube + PostgreSQL + Scanner)

```bash
cp .env.example .env
# Edit .env with SONAR_DB_PASSWORD and SONAR_TOKEN
docker compose --env-file .env -f docker/compose/full-stack.yaml up -d sonarqube
docker compose --env-file .env -f docker/compose/full-stack.yaml run --rm universal-sonar
```

## CLI & Configuration Precedence

Priority order (highest to lowest):

1. Explicit CLI flags / Environment variables (`SONAR_PROJECT_KEY`, `SONAR_SOURCES`, `MODE`, `DRY_RUN`, etc.)
2. Project `.universal-sonar.yaml`
3. Existing `sonar-project.properties` (or `sonarqube/sonar-project.properties`)
4. Auto-detected structure, exclusions, and coverage paths
5. Safe defaults (`UTF-8` encoding, sanitized project key)

All generated artifacts (`detection-report.json`, `resolved-config.yaml`, `sonar-project.properties`, `.scannerwork/`) are written to `/tmp/universal-sonar` inside the container so `/app` can stay mounted `:ro`.

### Issue Export & Quality Gate

```bash
docker run --rm --network host \
  -v "$PWD:/app:ro" \
  -v "$PWD/reports:/out" \
  -e SONAR_HOST_URL="http://localhost:9007" \
  -e SONAR_TOKEN="$SONAR_TOKEN" \
  universal-sonar:latest analyze /app --quality-gate --export json --out /out/sonar-issues.json
```

Supported `--export` formats: `json`, `md`.
Supported `--mode` values: `auto` (default), `guided` (aborts on detection conflicts/unknown stacks), `manual`.

### 5. Prettier Formatting Check

Run Prettier inside the container (read-only check by default):

```bash
docker run --rm -v "$PWD:/app:ro" universal-sonar:latest format /app
# Or include Prettier check as part of analyze:
docker run --rm -e DRY_RUN=true -v "$PWD:/app:ro" universal-sonar:latest analyze --prettier /app
```

To auto-format files in place (`--write`), mount the directory read-write (`-v "$PWD:/app"`).

### 6. Pre-commit Integration

Use Universal Sonar as a `pre-commit` hook in any repository by adding `.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/nemethzozzi/universal-sonar
    rev: main
    hooks:
      - id: universal-sonar-prettier
      - id: universal-sonar-detect
```

For this repository's own development checks (`pre-commit`, `prettier`, `gofmt`, `go vet`, `go test`), run `make install-hooks` (installs `.git/hooks/pre-commit`) or use `.pre-commit-config.yaml`.

## Running Tests

```bash
make test
make prettier-check
```
