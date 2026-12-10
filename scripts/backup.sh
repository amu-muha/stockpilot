#!/usr/bin/env bash
set -euo pipefail

# Automated PostgreSQL backup script using pg_dump -Fc.
# Requires DATABASE_URL or PGHOST/PGUSER/PGPASSWORD/PGDATABASE env vars.

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
TIMESTAMP="$(date +%Y-%m-%d_%H%M%S)"
BACKUP_FILE="${BACKUP_DIR}/stockpilot_${TIMESTAMP}.dump"
LOG_FILE="${BACKUP_DIR}/backup.log"

mkdir -p "${BACKUP_DIR}"

log() {
  echo "[$(date -Iseconds)] $1" | tee -a "${LOG_FILE}"
}

if [[ -z "${DATABASE_URL:-}" ]]; then
  if [[ -f ".env" ]]; then
    set -a
    # shellcheck disable=SC1091
    source .env
    set +a
  fi
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  log "ERROR: DATABASE_URL is not set."
  exit 1
fi

log "Starting backup to ${BACKUP_FILE}..."
if pg_dump -Fc "${DATABASE_URL}" -f "${BACKUP_FILE}"; then
  SIZE=$(du -h "${BACKUP_FILE}" | cut -f1)
  log "SUCCESS: Backup created (${SIZE}) at ${BACKUP_FILE}"
else
  log "ERROR: pg_dump failed."
  rm -f "${BACKUP_FILE}"
  exit 1
fi

# Apply retention policy
DELETED=$(find "${BACKUP_DIR}" -name "stockpilot_*.dump" -type f -mtime +"${RETENTION_DAYS}" -print -delete | wc -l)
log "Retention cleanup complete (removed ${DELETED} file(s) older than ${RETENTION_DAYS} days)."

