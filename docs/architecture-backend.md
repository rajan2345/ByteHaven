# Architecture (backend)

- API layer: `internal/api` — HTTP handlers, request parsing, response formatting.
- Services layer: `internal/services` — pure business logic (dedup, quota enforcement, search, stats, admin actions).
- Storage wrapper: `internal/storage` — MinIO client wrapper (Upload/Get/Delete).
- DB layer: `internal/db` — GORM models and migrations.
- Middleware: `internal/middleware` — auth, quota, rate limiting.

Flow example (upload):
1. Request -> AuthMiddleware attaches user to context.
2. QuotaMiddleware pre-checks Content-Length vs user quota.
3. Upload handler writes upload to temp file, computes sha256 and mime.
4. Handler calls FileService.ProcessUpload:
   - If file hash exists -> create UserFile link and increment ref_count, update user.used_storage.
   - Else -> upload to MinIO under object key = hash, create File row and UserFile, update user.used_storage.
5. Response with file metadata.

Key design decisions:
- Dedup based on SHA-256; object key == hash.
- DB stores deduplicated files and per-user metadata (UserFile).
- MinIO used as object store; local temp files used for streaming to MinIO.
- Rate limiter is per-user (or per-IP fallback) using token buckets.
- Quota stored per-user in DB (default 10MB) and enforced in middleware & FileService.
