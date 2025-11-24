# Important API endpoints

Auth
- POST /auth/register
  body: {username, password, email} -> 201 {user_id}

- POST /auth/login
  body: {username, password} -> 200 {token}

Upload
- POST /upload
  Auth: Bearer token required
  multipart/form-data key: myFile (support multiple)
  Returns: JSON array of UploadResult {file_id, file_name, size, sha256, error}

Files
- GET /files
  Auth required
  Returns list of user's UserFile records with file metadata.

- DELETE /files?id={file_id}
  Auth required (owner only)
  Deletes user's reference; file only removed if ref_count == 0.

Search & Filter
- GET /search?q=...        -> search by filename substring
- GET /filter?mime=&min_size=&max_size=

Share
- POST /shares
  body: {file_id, is_public, shared_with?}
  Auth required (owner only)

- GET /shares?id={share_id} -> returns share metadata; increments download if public

Stats
- GET /stats
  Auth required
  Returns per-user stats: total_used, original_used, savings_bytes, etc.

Admin
- Prefix: /admin/*
- GET /admin/users
  Admin only — returns user list (no password hashes)
- DELETE /admin/users/delete?id={user_id}
  Admin only — deletes user and cleans up db/storage
- GET /admin/stats
  Admin only — dedup-aware system stats.

Errors: use standard HTTP codes: 401 Unauthorized, 403 Forbidden, 400 Bad Request, 429 Too Many Requests, 500 Internal Server Error.
