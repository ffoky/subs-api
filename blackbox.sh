#!/bin/bash

BASE_URL="http://localhost:8080/subscriptions"
USER_ID="60601fee-2bf1-4721-ae6f-7636e79a0cba"

echo "=== CREATE ==="
CREATE_RESP=$(curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -d "{
    \"service_name\": \"Yandex Plus\",
    \"price\": 400,
    \"user_id\": \"$USER_ID\",
    \"start_date\": \"01-2025\"
  }")
echo "$CREATE_RESP"
SUB_ID=$(echo "$CREATE_RESP" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
echo "Extracted ID: $SUB_ID"

echo ""
echo "=== CREATE 2 ==="
curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -d "{
    \"service_name\": \"Spotify\",
    \"price\": 300,
    \"user_id\": \"$USER_ID\",
    \"start_date\": \"03-2025\",
    \"expiration_date\": \"12-2025\"
  }"

echo ""
echo "=== GET ==="
curl -s "$BASE_URL/$SUB_ID"

echo ""
echo "=== LIST ==="
curl -s "$BASE_URL"

echo ""
echo "=== LIST by user_id ==="
curl -s "$BASE_URL?user_id=$USER_ID"

echo ""
echo "=== UPDATE ==="
curl -s -X PUT "$BASE_URL/$SUB_ID" \
  -H "Content-Type: application/json" \
  -d "{
    \"service_name\": \"Yandex Plus Family\",
    \"price\": 700,
    \"user_id\": \"$USER_ID\",
    \"start_date\": \"01-2025\"
  }"

echo ""
echo "=== GET after update ==="
curl -s "$BASE_URL/$SUB_ID"

echo ""
echo "=== TOTAL COST ==="
curl -s "$BASE_URL/cost?from=01-2025&to=12-2025&user_id=$USER_ID"

echo ""
echo "=== DELETE ==="
curl -s -o /dev/null -w "Status: %{http_code}" -X DELETE "$BASE_URL/$SUB_ID"

echo ""
echo "=== GET after delete (expect 404) ==="
curl -s "$BASE_URL/$SUB_ID"

echo ""
echo "=== VALIDATION: negative price (expect 400) ==="
curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -d "{
    \"service_name\": \"Test\",
    \"price\": -100,
    \"user_id\": \"$USER_ID\",
    \"start_date\": \"01-2025\"
  }"

echo ""