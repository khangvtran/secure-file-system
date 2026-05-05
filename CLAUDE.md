# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Teleport fullstack interview challenge: a directory browser web app with a Go backend and React/TypeScript frontend. Users authenticate and then browse the server's filesystem via a UI with filtering, sorting, breadcrumb navigation, and URL-based state.

## How to work with me

- **Always operate in plan mode**: propose an approach and wait for approval before implementing.
- **README.md is the hard requirement**: treat it as the source of truth. Actively check which checklist items are still outstanding before suggesting work.
- **RFD (`rfd/0251-file-system.md`) is the design spec**: it is mostly correct but not final. When it conflicts with the README, the README wins. Proactively flag any gaps, inconsistencies, or weak security posture you notice in the RFD.

## Outstanding features (not yet implemented)

- URL-based navigation — app state (path, filter, sort, order) must be encoded in the URL and survive page refresh.
- Breadcrumbs — clickable path segments for navigating to parent directories.

## Development Workflow

### Full build (embedded UI in Go binary)

```bash
cd web && pnpm install && pnpm build && cd ..
go build
./fs4
```

The server listens on `https://localhost:8080` (TLS only). Certificates are in `cert-key/`.

### Dev server (fast iteration)

```bash
# Terminal 1 — Go backend
go build && ./fs4

# Terminal 2 — Vite dev server (proxies /api to https://localhost:8080)
cd web && pnpm start
```

Access the app at `http://localhost:3000`. Port 8080 serves the embedded (stale) UI.

### Frontend commands (run from `web/`)

```bash
pnpm test          # Vitest (watch mode)
pnpm lint          # oxlint
pnpm format        # oxfmt on src/**/*.{ts,tsx}
pnpm type-check    # tsc --build
```

### Backend commands (run from root)

```bash
go test ./...                          # Run all Go tests
go test ./api/ -run TestResolveSafeDir # Run a single Go test
```

## Architecture

### Backend (`api/` package)

Routes: `POST /api/login`, `POST /api/logout`, `GET /api/session`, `GET /api/files/{dirpath...}`, plus static asset serving with SPA fallback to `index.html`.

Sessions are in-memory (`map[string]Session`). No database. Passwords are bcrypt-hashed at startup from hardcoded credentials.

### Frontend (`web/src/`)

React + TypeScript. Use functional components only — no class components.

Entry point: `boot.tsx` → `App.tsx`. `App` checks session on mount and renders either `<Login>` or `<FileSystem>`. The file browser fetches `/api/files/{path}` and performs client-side filtering (substring match) and sorting.

### Key design decisions

- **TLS only**: `main.go` uses `ListenAndServeTLS`; plain HTTP is disabled.
- **Path traversal prevention**: `resolveSafeDir` strips leading `/`, joins under the base dir, resolves the full path, then rejects anything that escapes `absBaseDir`.
- **Session management**: UUID session IDs stored in-memory. Expiry (120 min) is enforced server-side on every authenticated request — not just client-side via cookie `MaxAge`.
- **URL encoding**: each path segment is encoded with `encodeURIComponent` before building `/api/files/` URLs to handle special characters in directory names.
- **Embedded UI**: `go:embed web/dist` bundles the frontend into the binary.

## Code style

- **Go**: follow the error handling patterns already established in the `api/` package.
- **React/TypeScript**: functional components only.
- **Testing**: use judgment — prioritize security-critical paths (auth, path traversal) and any logic with non-obvious edge cases.
