#!/usr/bin/env bash
set -euo pipefail

# Validates backup recoverability by restoring the latest dump into a disposable database
# and measuring restore duration (RTO) and row counts.

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RESTORE_DB_NAME="${RESTORE_DB_NAME:-stockpilot_restore_test}"
ADMIN_URL="${ADMIN_DATABASE_URL:-${DATABASE_URL:-}}"

if [[ -z "${ADMIN_URL}" && -f ".env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
  ADMIN_URL="${DATABASE_URL:-}"
fi

if [[ -z "${ADMIN_URL}" ]]; then
  echo "ERROR: DATABASE_URL or ADMIN_DATABASE_URL must be set."
  exit 1
fi

LATEST_DUMP="${1:-$(find "${BACKUP_DIR}" -name "stockpilot_*.dump" -type f | sort | tail -n 1)}"
if [[ -z "${LATEST_DUMP}" || ! -f "${LATEST_DUMP}" ]]; then
  echo "ERROR: No backup dump file found in ${BACKUP_DIR}."
  exit 1
fi

BASE_URL="${ADMIN_URL%/*}"
QUERY_PART=""
if [[ "${ADMIN_URL}" == *"?"* ]]; then
  QUERY_PART="?${ADMIN_URL#*\?}"
fi
RESTORE_URL="${BASE_URL}/${RESTORE_DB_NAME}${QUERY_PART}"

echo "Testing restore of ${LATEST_DUMP} into ${RESTORE_DB_NAME}..."
START_TS=$(date +%s)

psql "${ADMIN_URL}" -v ON_ERROR_STOP=1 -c "DROP DATABASE IF EXISTS ${RESTORE_DB_NAME};"
psql "${ADMIN_URL}" -v ON_ERROR_STOP=1 -c "CREATE DATABASE ${RESTORE_DB_NAME};"

cleanup() {
  psql "${ADMIN_URL}" -c "DROP DATABASE IF EXISTS ${RESTORE_DB_NAME};" >/dev/null 2>&1 || true
}
trap cleanup EXIT

pg_restore --no-owner --no-acl -d "${RESTORE_URL}" "${LATEST_DUMP}"
END_TS=$(date +%s)
DURATION=$((END_TS - START_TS))

echo "Restore completed in ${DURATION}s (measured RTO). Running smoke count queries..."
psql "${RESTORE_URL}" -c "
  SELECT
    (SELECT COUNT(*) FROM users) AS users,
    (SELECT COUNT(*) FROM products) AS products,
    (SELECT COUNT(*) FROM sales) AS sales,
    (SELECT COUNT(*) FROM stock_movements) AS stock_movements;
"
echo "Restore validation PASSED."

