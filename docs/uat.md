# BalkanID Capstone – UAT Checklist

This document lists **User Acceptance Testing (UAT)** scenarios for the BalkanID Capstone project.  
It covers backend APIs, frontend flows, and admin features.  
Some tests are **automated** (Go tests, Playwright E2E, Jest unit tests) and others are **manual exploratory**.

---

## ✅ Core User Flows

### Authentication
- [ ] User can register with username, email, password
- [ ] Duplicate email/username is rejected
- [ ] User can log in with valid credentials
- [ ] Login fails with wrong password
- [ ] JWT token is returned and accepted by protected endpoints

### File Upload & Management
- [ ] User can upload a file successfully
- [ ] Upload of duplicate file is deduplicated (refcount increments)
- [ ] User cannot exceed their quota (quota middleware blocks)
- [ ] User can list their files
- [ ] User can delete their own file
- [ ] File is only deleted when refcount = 0 (dedup check)

### Sharing
- [ ] Owner can create a public share link
- [ ] Owner can create a private share link for a specific user
- [ ] Non-owner cannot share a file
- [ ] Public share link increments download counter when accessed

### Search & Filter
- [ ] User can search by filename
- [ ] User can filter by MIME type
- [ ] User can filter by file size range

---

## 🛡️ Admin Features

### User Management
- [ ] Admin can list all users
- [ ] Admin list does not expose password hashes
- [ ] Admin can delete a user → cascades cleanup of:
  - [ ] User files
  - [ ] Shares
  - [ ] Refcounts updated or file removed if no references
- [ ] Admin-only endpoints reject non-admin users

### System Stats
- [ ] Admin can view dedup-aware stats:
  - Total unique storage
  - Total original storage
  - Storage savings (bytes + %)
  - User count

---

## ⚡ Middleware

- [ ] Quota middleware blocks uploads beyond quota
- [ ] Rate limiter enforces request cap per window
- [ ] Auth middleware rejects invalid/missing JWTs
- [ ] Admin middleware rejects non-admins

---

## 🌐 Frontend Flows (Manual & Automated)

### Login
- [ ] User can register/login via UI
- [ ] Error messages shown for invalid login

### File Dashboard
- [ ] Upload file via drag-and-drop / input
- [ ] File appears in list after upload
- [ ] Delete button removes file
- [ ] Search bar filters file list

### Admin Panel
- [ ] Admin login redirects to dashboard
- [ ] Users list displayed with pagination
- [ ] Delete user button removes user + files

---

## 🔄 Automated Coverage

- **Backend**:
  - Unit & integration tests (`go test ./tests/...`)
  - Covers: auth flow, quota, rate limiting, file service, share, admin cleanup, stats

- **Frontend**:
  - Unit tests (Jest + RTL) for components: `LoginPage`, `FileUpload`, `SearchBar`
  - E2E tests (Playwright):
    - Login → Upload → Search → Delete flow
    - Admin login → Delete user

- **CI/CD**:
  - GitHub Actions runs backend + frontend tests on every push
  - Docker images built on `main` branch push

---

## 🧪 Exploratory Testing (Manual)

- Test on multiple browsers (Chrome, Firefox)
- Test large file upload (within quota vs exceeding quota)
- Test share links across different accounts
- Test admin stats after multiple uploads/deletions
