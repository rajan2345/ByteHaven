#!/usr/bin/env bash
set -euo pipefail

BASE="http://localhost:8080/api"

echo "--- register admin6 & user6---"
ADMIN_REGISTER=$(curl -s -X POST $BASE/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin6","password":"P@ssw0rd","email":"admin6@example.com"}')
echo "$ADMIN_REGISTER" | jq . || echo "$ADMIN_REGISTER"

USER_REGISTER=$(curl -s -X POST $BASE/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user6","password":"userpass","email":"user6@example.com"}')
echo "$USER_REGISTER" | jq . || echo "$USER_REGISTER"

echo "--- promote admin4 in DB ---"
docker exec -i postgres psql -U postgres -d filestore \
  -c "UPDATE users SET is_admin = true WHERE username = 'admin6';"

echo "--- login tokens ---"
ADMIN_LOGIN=$(curl -s -X POST $BASE/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin6","password":"P@ssw0rd"}')
echo "$ADMIN_LOGIN" | jq . || echo "$ADMIN_LOGIN"
ADMIN_TOKEN=$(echo "$ADMIN_LOGIN" | jq -r .token)

USER_LOGIN=$(curl -s -X POST $BASE/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user6","password":"userpass"}')
echo "$USER_LOGIN" | jq . || echo "$USER_LOGIN"
USER_TOKEN=$(echo "$USER_LOGIN" | jq -r .token)

echo "ADMIN_TOKEN: ${ADMIN_TOKEN:0:12}..."
echo "USER_TOKEN: ${USER_TOKEN:0:12}..."

echo "--- admin list users ---"
LIST_USERS=$(curl -s -X GET $BASE/admin/users \
  -H "Authorization: Bearer $ADMIN_TOKEN")
echo "$LIST_USERS" | jq . || echo "$LIST_USERS"

echo "--- admin stats ---"
ADMIN_STATS=$(curl -s -X GET $BASE/admin/stats \
  -H "Authorization: Bearer $ADMIN_TOKEN")
echo "$ADMIN_STATS" | jq . || echo "$ADMIN_STATS"

echo "--- admin upload file ---"
UPLOAD_RESP=$(curl -s -X POST $BASE/upload \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -F "myFile=@/home/rzn/Downloads/4-mb-example-file.pdf")
echo "$UPLOAD_RESP" | jq . || echo "$UPLOAD_RESP"
FILE_ID=$(echo "$UPLOAD_RESP" | jq -r '.[0].file_id')

echo "FILE_ID=$FILE_ID"

echo "--- admin create public share ---"
SHARE_RESP=$(curl -s -X POST $BASE/shares \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"file_id\":\"$FILE_ID\",\"is_public\":true}")
echo "$SHARE_RESP" | jq . || echo "$SHARE_RESP"
SHARE_ID=$(echo "$SHARE_RESP" | jq -r '.ID // .id // .Id')

echo "SHARE_ID=$SHARE_ID"

echo "--- public GET share (twice) ---"
curl -s -X GET "$BASE/shares?id=$SHARE_ID" | jq . || curl -s -X GET "$BASE/shares?id=$SHARE_ID"
curl -s -X GET "$BASE/shares?id=$SHARE_ID" | jq . || curl -s -X GET "$BASE/shares?id=$SHARE_ID"

echo "--- admin delete user4 ---"
USER4_ID=$(docker exec -i postgres psql -U postgres -d filestore -t -c \
  "SELECT id FROM users WHERE username='user6';" | tr -d '[:space:]')

DELETE_USER=$(curl -s -X DELETE "$BASE/admin/users/delete?id=$USER4_ID" \
  -H "Authorization: Bearer $ADMIN_TOKEN")
echo "$DELETE_USER" | jq . || echo "$DELETE_USER"

echo "--- verify DB cleanup ---"
docker exec -i postgres psql -U postgres -d filestore -c "SELECT id, username FROM users;"
docker exec -i postgres psql -U postgres -d filestore -c "SELECT id, hash, ref_count FROM files;"
docker exec -i postgres psql -U postgres -d filestore -c "SELECT * FROM user_files LIMIT 10;"
