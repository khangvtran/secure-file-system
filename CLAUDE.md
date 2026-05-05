# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Teleport fullstack interview challenge: a directory browser web app with a Go backend and React/TypeScript frontend. Users authenticate and then browse the server's filesystem via a UI with filtering, sorting, and breadcrumb navigation.

## Development Workflow

### Full build (embedded UI in Go binary)

```bash
cd web && pnpm install && pnpm build && cd ..
go build
./fs4
```

The server listens on `https://localhost:8080` (TLS only). Certificates are in `cert-key/`.

### Dev server (fast iteration)

Run both together:

```bash
# Terminal 1 — Go backend
go build && ./fs4

# Terminal 2 — Vite dev server (proxies /api to https://localhost:8080)
cd web && pnpm start
```

Access the app at `http://localhost:3000`. Accessing port 8080 directly serves the embedded (stale) UI.

### Frontend commands (run from `web/`)

```bash
pnpm test          # Run Vitest tests (watch mode)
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

- **`api.go`** — `NewServer()` wires up all routes and returns a `*Server`. Routes: `/api/login`, `/api/logout`, `/api/session`, `/api/files/{dirpath...}`, plus static asset serving with a SPA fallback to `index.html`.
- **`types.go`** — Shared types: `Server`, `Session`, `LoginRequest/Response`, `DirectoryEntry`, `DirectoryResponse`.
- **`users.go`** — Hardcoded users (`user0`/`dummypassword0`, `user1`/`dummypassword1`, `user2`/`dummypassword2`) with bcrypt hashing at startup. Passwords are stored only as bcrypt hashes in memory.
- **`login.go`** — POST `/api/login`: validates credentials with bcrypt, creates a UUID session stored in-memory, sets an `HttpOnly; Secure; SameSite=Lax` cookie with 120-minute TTL.
- **`session.go`** — GET `/api/session`: validates the session cookie and checks server-side expiry.
- **`logout.go`** — POST `/api/logout`: deletes session from memory and clears cookie.
- **`files.go`** — GET `/api/files/{dirpath...}`: session-gated, uses `resolveSafeDir` to prevent path traversal, serves `os.ReadDir` results as JSON.
- **`utils.go`** — `resolveSafeDir`: path traversal prevention by anchoring all paths under the project root (`"."`). All `..` segments are cleaned before joining.

### Frontend (`web/src/`)

- **`boot.tsx`** — Entry point, renders `<App>` into `#root`.
- **`App.tsx`** — Root component. On mount, calls `GET /api/session` to check auth state. Renders `<Login>` or `<FileSystem>` based on `isAuthenticated`. `finishedAuthentication` flag prevents flicker during the async session check.
- **`components/Login/Login.tsx`** — Login form, POSTs credentials to `/api/login`, calls `onLogin()` prop on success.
- **`components/FileSystem/FileSystem.tsx`** — Main file browser. Fetches directory contents from `/api/files/{path}` when `currentPath` changes. Filters (client-side substring match) and sorts via `sortableTable` hook. Clicking a directory entry updates `currentPath` via `setCurrentPath(prev => joinPath(prev, entry.name))`.
- **`components/SortableTable/SortableTable.tsx`** — Custom hook `sortableTable(entries)` returns sorted entries, `requestSort(key)`, and current sort config.
- **`components/FileSystem/FileSystemType.ts`** — `DirectoryEntry` type matching the Go API response.

### Key design decisions

- **TLS only**: `main.go` calls `ListenAndServeTLS` with certs from `cert-key/`. The `ListenAndServe` (plain HTTP) path is commented out.
- **Path traversal prevention**: `resolveSafeDir` treats requested paths as absolute, strips leading `/`, joins under base dir, then checks the resolved path is still under `absBaseDir`.
- **Session management**: Sessions are in-memory `map[string]Session` on the `Server` struct. No database. Sessions expire after 120 minutes; expiry is checked server-side on every authenticated request.
- **URL encoding**: Frontend encodes each path segment with `encodeURIComponent` before building the `/api/files/` URL to handle directory names with special characters.
- **Embedded UI**: `go:embed web/dist` embeds the built frontend into the binary. The SPA fallback (`/` → `index.html`) enables client-side routing.
