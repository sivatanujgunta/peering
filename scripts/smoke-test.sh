#!/usr/bin/env bash
# smoke-test.sh — End-to-end smoke test for the peering media pipeline.
# Prerequisites: docker compose up -d (all services running), curl, jq
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:3000}"
TIMEOUT=120  # max seconds to wait for job completion
TESTDATA_DIR="$(cd "$(dirname "$0")/testdata" && pwd)"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

pass() { echo -e "${GREEN}PASS${NC} $1"; }
fail() { echo -e "${RED}FAIL${NC} $1"; exit 1; }
info() { echo -e "${YELLOW}----${NC} $1"; }

# --- Generate test video if missing ---
if [ ! -f "$TESTDATA_DIR/sample.mp4" ]; then
  info "Generating 5s test video..."
  ffmpeg -y -f lavfi -i "testsrc=duration=5:size=640x480:rate=30" \
    -f lavfi -i "sine=frequency=440:duration=5" \
    -c:v libx264 -preset ultrafast -crf 28 -c:a aac -b:a 64k \
    "$TESTDATA_DIR/sample.mp4" 2>/dev/null
  pass "Test video generated"
fi

# --- Health check ---
info "Health check..."
HEALTH=$(curl -sf "$BASE_URL/healthz" || true)
if echo "$HEALTH" | jq -e '.status == "ok"' >/dev/null 2>&1; then
  pass "Health check"
else
  fail "Health check failed: $HEALTH"
fi

# --- Helper: submit job and wait for completion ---
submit_and_wait() {
  local job_type="$1"
  local extra_args="${2:-}"
  local description="$3"

  info "Submitting $description..."
  local RESPONSE
  RESPONSE=$(eval "curl -sf -X POST '$BASE_URL/api/jobs' \
    -F 'job_type=$job_type' \
    -F 'video=@$TESTDATA_DIR/sample.mp4' \
    $extra_args")

  local JOB_ID
  JOB_ID=$(echo "$RESPONSE" | jq -r '.job_id')
  if [ -z "$JOB_ID" ] || [ "$JOB_ID" = "null" ]; then
    fail "$description — no job_id in response: $RESPONSE"
  fi
  pass "$description submitted: $JOB_ID"

  # Poll until terminal status
  local elapsed=0
  while [ $elapsed -lt $TIMEOUT ]; do
    local STATUS
    STATUS=$(curl -sf "$BASE_URL/api/jobs/$JOB_ID" | jq -r '.status')
    case "$STATUS" in
      completed)
        pass "$description completed"
        # Verify download
        local HTTP_CODE
        HTTP_CODE=$(curl -s -o /dev/null -w '%{http_code}' -L "$BASE_URL/api/jobs/$JOB_ID/download")
        if [ "$HTTP_CODE" = "200" ]; then
          pass "$description download works"
        else
          fail "$description download returned $HTTP_CODE"
        fi
        return 0
        ;;
      failed)
        local ERR
        ERR=$(curl -sf "$BASE_URL/api/jobs/$JOB_ID" | jq -r '.error // "unknown"')
        fail "$description failed: $ERR"
        ;;
      queued|processing)
        sleep 2
        elapsed=$((elapsed + 2))
        ;;
      *)
        fail "$description unexpected status: $STATUS"
        ;;
    esac
  done
  fail "$description timed out after ${TIMEOUT}s"
}

# --- Test 1: Transcode ---
submit_and_wait "transcode" "" "Transcode job (480p)"

# --- Test 2: Extract audio ---
submit_and_wait "extract" "-F 'options={\"format\":\"mp3\"}'" "Extract job (MP3)"

# --- Test 3: Overlay subtitles ---
submit_and_wait "overlay" "-F 'srt=@$TESTDATA_DIR/sample.srt'" "Overlay job (SRT burn)"

# --- Test 4: List jobs ---
info "Listing all jobs..."
TOTAL=$(curl -sf "$BASE_URL/api/jobs" | jq '.total')
if [ "$TOTAL" -ge 3 ]; then
  pass "Job list shows $TOTAL jobs"
else
  fail "Expected >= 3 jobs, got $TOTAL"
fi

# --- Test 5: Validation errors ---
info "Testing validation..."

# Missing video
HTTP=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" -F "job_type=transcode")
[ "$HTTP" = "400" ] && pass "Missing video → 400" || fail "Missing video → $HTTP (expected 400)"

# Overlay without SRT
HTTP=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=overlay" -F "video=@$TESTDATA_DIR/sample.mp4")
[ "$HTTP" = "400" ] && pass "Overlay without SRT → 400" || fail "Overlay without SRT → $HTTP (expected 400)"

# Invalid job type
HTTP=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/api/jobs" \
  -F "job_type=invalid" -F "video=@$TESTDATA_DIR/sample.mp4")
[ "$HTTP" = "400" ] && pass "Invalid job_type → 400" || fail "Invalid job_type → $HTTP (expected 400)"

# Non-existent job
HTTP=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/api/jobs/NONEXISTENT")
[ "$HTTP" = "404" ] && pass "Non-existent job → 404" || fail "Non-existent job → $HTTP (expected 404)"

echo ""
echo -e "${GREEN}All smoke tests passed!${NC}"
