# modules/

Rules for agents working here. Project overview: [../AGENTS.md](../AGENTS.md).

- Every lab is a module: `modules/<name>/` with its own README.
- Anything two or more labs would repeat (images, scripts, config) becomes its own module. Reuse it by relative path; never copy it.
- `hosts/` is a shared building block: the Ubuntu SSH host image.
- A lab module must provide `up`, `down`, `status`, `doctor`, with pinned versions, health checks, tier requirements, idempotent up/down/reset, and exercises with break-and-fix scenarios. Existing modules do not meet this yet.
- Publish ports on `127.0.0.1` only. No telemetry.
- Never commit keys, `.env` or other secrets.
