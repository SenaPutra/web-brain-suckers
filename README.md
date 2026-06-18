# BRAIN SUCKER

> Centralized Repository Knowledge Hub

BRAIN SUCKER is an internal web portal that reads README snapshots from the centralized `brain-sucker-data` GitLab repository, indexes them in memory, and serves a searchable engineering knowledge hub. It does **not** use a database, Redis, Elasticsearch, Kafka, or browser-side GitLab calls.

```mermaid
flowchart TD
  Browser[User Browser] --> React[React 19 + Mantine]
  React --> BFF[Go Gin BFF]
  BFF --> GitLab[GitLab API]
  GitLab --> Data[brain-sucker-data repository]
```

## Architecture

The Go backend fetches the configured central repository branch head. If the commit SHA differs from the cached snapshot, it downloads the `repositories/` archive, parses `metadata.json` and `README.md` files, builds a search index, and atomically swaps the in-memory catalog. Failed refreshes preserve the previous catalog because stale knowledge is still better than no knowledge.

The frontend is a Vite React app served by the same Go process. API routes are under `/api/v1`, health checks under `/health`, and client routes fall back to `index.html`.

## Environment variables

Required:

```env
GITLAB_BASE_URL=https://gitlab.example.com
GITLAB_TOKEN=glpat-xxxxxxxx
BRAIN_SUCKER_DATA_PROJECT_ID=987
BRAIN_SUCKER_DATA_BRANCH=main
```

Optional variables are documented in `.env.example`, including refresh intervals, CORS, admin token, and README size limits. The GitLab token is only read by the backend and is never returned to the browser or logged.

## Local development

```bash
cp .env.example .env
make backend-dev
make frontend-dev
```

The Vite dev server proxies `/api` and `/health` to the Go backend.

## Docker

```bash
make docker-build
make docker-run
# or
make dev
```

The final image is a single non-root container exposing port `8080` with a `/health/live` health check.

## GitLab token requirements

Use a GitLab token that can read the `brain-sucker-data` project repository archive and branch metadata. A read-only project or group token with repository read access is recommended.

## Cache behavior

* Initial refresh runs on startup.
* If `CACHE_INITIAL_LOAD_REQUIRED=true`, startup fails when the first refresh fails.
* Background refresh checks the branch SHA every `CACHE_REFRESH_INTERVAL`.
* Archives are downloaded only after a SHA change or forced admin refresh.
* One invalid metadata file is recorded in diagnostics and does not break the whole catalog.

## API endpoints

* `GET /health/live`
* `GET /health/ready`
* `GET /api/v1/dashboard`
* `GET /api/v1/repositories?q=&team=&language=&tag=&scope=&sort=&page=&page_size=`
* `GET /api/v1/repositories/{projectId}`
* `GET /api/v1/repositories/{projectId}/readme`
* `GET /api/v1/repositories/{projectId}/branches/{branchSlug}/readme`
* `GET /api/v1/search?q=redis`
* `GET /api/v1/filters`
* `GET /api/v1/diagnostics`
* `POST /api/v1/cache/refresh` with `X-Brain-Sucker-Admin-Token` when configured

## Markdown security

README Markdown is rendered with `react-markdown` and `rehype-sanitize`. Raw HTML is not enabled. Dangerous protocols such as `javascript:` are blocked. Relative links are resolved to the original GitLab repository using the exact source commit SHA.

## Troubleshooting

* “No README has been sucked yet.” means no usable catalog has loaded.
* “The brain tried to feed, but GitLab said no.” means GitLab API access, token permissions, or archive parsing failed.
* Check `/api/v1/diagnostics` for invalid metadata, missing README files, cache SHA, and refresh errors.

## Security considerations

Keep `GITLAB_TOKEN` server-side. Do not put it in Vite variables. Prefer read-only tokens. Configure `BRAIN_SUCKER_ADMIN_TOKEN` if manual refresh should be available.

## Deployment

Deploy the Docker image with the required environment variables and expose port `8080` behind internal ingress. Configure readiness checks against `/health/ready`.

## Known limitations

* Source repository images are linked directly to GitLab and may require the user's browser session.
* No asset proxying in v1.
* Search is simple weighted in-memory text matching, not semantic search.
