# DB Schema (GORM models)

Users
- id UUID PK
- username (unique)
- password_hash
- email (unique)
- used_storage (int)
- quota (int, default 10MB)
- is_admin (bool)
- created_at

Files (unique content)
- id UUID PK
- hash (sha256 hex, unique)
- object_name (minio object key)
- size (int)
- mime_type
- ref_count (int)    # number of user references
- created_at

UserFiles (user->file link & metadata)
- id UUID PK
- user_id FK -> users
- file_id FK -> files
- is_owner bool
- file_name (string)
- visibility (private|public|shared)
- downloads (int)
- created_at

Share
- id UUID
- file_id FK
- user_id FK (owner)
- is_public bool
- shared_with *string (optional list or single user identifier)
- downloads int
- created_at

Folder (optional/bonus)
- id UUID
- name string
- parent_id *UUID
- owner_id UUID -> users
- created_at, updated_at

Notes:
- Files table stores deduplicated content. UserFiles stores per-user metadata and pointers.
- When a user references an existing file (same hash), create a UserFile and increment File.RefCount.
- Only when File.RefCount reaches 0 should the file be physically removed from MinIO.
